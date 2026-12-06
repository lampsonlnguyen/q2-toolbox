package main

import (
 "archive/zip"
 "bufio"
 "context"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 _ "embed"
 "syscall"
 "errors"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"
)

//go:embed catalog.txt
var bundledCatalog []byte

//go:embed catalog-v2.txt
var bundledV2 []byte

const rawBase = "https://raw.githubusercontent.com/lampsonlnguyen/q2-wallpapers/main/"
const releaseBase = "https://github.com/lampsonlnguyen/q2-wallpapers/releases/download/"
const maxV1Images = 24
const maxV2Images = 40
const maxZip = 16*1024*1024
const rgbaBytes = 375*320*4
func rgbaPack(p pack)bool{return strings.HasPrefix(p.Version,"2-")}
func packImageBytes(p pack)int{if rgbaPack(p){return rgbaBytes};return imageBytes}
func packExt(p pack)string{if rgbaPack(p){return ".rgba8888"};return ".rgb565"}
const imageBytes = 375*320*2
const thumbBytes = 94*80*2
const maxCatalog = 64*1024
var tokenRE = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$")
var digestRE = regexp.MustCompile("^[a-f0-9]{64}$")
type pack struct { ID, Title, Version, Digest, Tag string; Count, Bytes int }

func token(s string) bool { return tokenRE.MatchString(s) && !strings.Contains(s,"..") }
func parseCatalog(data []byte) ([]pack,error) {
 if len(data)>maxCatalog { return nil, errors.New("Catalog too large") }
 s:=bufio.NewScanner(strings.NewReader(string(data)))
 if !s.Scan(){return nil,errors.New("Invalid catalog header")};header:=strings.TrimSuffix(s.Text(),"\r");if header!="AMBIENT-PACKS-1"&&header!="AMBIENT-PACKS-2"{return nil,errors.New("Invalid catalog header")}
 seen:=map[string]bool{}; var packs []pack
 for s.Scan() {
  line:=strings.TrimSuffix(s.Text(),"\r")
  if line=="" || strings.HasPrefix(line,"#") { continue }
  f:=strings.Split(line,"\t"); if len(f)!=7 {return nil,errors.New("Invalid catalog row")}
  n,e1:=strconv.Atoi(f[3]); z,e2:=strconv.Atoi(f[4])
  if !token(f[0]) || !token(f[2]) || !token(f[6]) || len(f[1])==0 || len(f[1])>120 || strings.ContainsAny(f[1],"\x00\r\n") || seen[strings.ToLower(f[0])] || !digestRE.MatchString(f[5]) || e1!=nil || e2!=nil || n<1 || n>maxV2Images || z<1 || z>maxZip || len(packs)>=64 { return nil,errors.New("Invalid catalog entry") }
  if header=="AMBIENT-PACKS-1"&&(strings.HasPrefix(f[2],"2-")||n>maxV1Images||z>8*1024*1024){return nil,errors.New("Unsupported legacy pack")}
  if header=="AMBIENT-PACKS-2"&&!strings.HasPrefix(f[2],"2-"){return nil,errors.New("Unsupported v2 pack")}
  seen[strings.ToLower(f[0])]=true
  packs=append(packs,pack{f[0],f[1],f[2],f[5],f[6],n,z})
 }
 return packs,s.Err()
}
func safeDir(path string) error {
 s,e:=os.Lstat(path); if os.IsNotExist(e) {return os.Mkdir(path,0755)}
 if e!=nil{return e}; if !s.IsDir() || s.Mode()&os.ModeSymlink!=0 {return errors.New("Unsafe directory")};return nil
}
func storeDirs(root string)(string,string,error){
 lock:=filepath.Join(root,"lockscreenimage")
 dir:=filepath.Join(lock,"packs")
 cache:=filepath.Join(root,".wallpapers","cache")
 for _,p:=range []string{lock,dir,filepath.Join(root,".wallpapers"),cache}{if e:=safeDir(p);e!=nil{return "","",e}}
 return dir,cache,nil
}
func client() *http.Client {
 roots,_:=x509.SystemCertPool(); if roots==nil{roots=x509.NewCertPool()}
 for _,p:=range []string{"/etc/scrobble-ca.pem","/mnt/mmc/.wallpapers/cacert.pem"}{if b,e:=os.ReadFile(p);e==nil{roots.AppendCertsFromPEM(b)}}
 return &http.Client{Timeout:3*time.Minute,Transport:&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12},ResponseHeaderTimeout:20*time.Second},CheckRedirect:func(req *http.Request,via []*http.Request)error{
  if len(via)>5||req.URL.Scheme!="https"{return errors.New("Unsafe redirect")}
  switch req.URL.Hostname(){case "github.com","raw.githubusercontent.com","release-assets.githubusercontent.com","objects.githubusercontent.com","github-releases.githubusercontent.com":return nil};return errors.New("Unexpected host")
 }}
}
func fetch(ctx context.Context,c *http.Client,url string,w io.Writer,limit int,progress func(int)) (int,error){
 req,e:=http.NewRequestWithContext(ctx,"GET",url,nil);if e!=nil{return 0,e}
 req.Header.Set("User-Agent","q2-wallpapers")
 resp,e:=c.Do(req);if e!=nil{return 0,e};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.ContentLength>int64(limit){return 0,fmt.Errorf("HTTP %d or oversized asset",resp.StatusCode)}
 buf:=make([]byte,16384);n:=0
 for {k,err:=resp.Body.Read(buf);if k>0{n+=k;if n>limit{return n,errors.New("Download too large")};if _,e=w.Write(buf[:k]);e!=nil{return n,e};if progress!=nil&&resp.ContentLength>0{progress(n*100/int(resp.ContentLength))}};if err==io.EOF{return n,nil};if err!=nil{return n,err}}
}
func atomicFile(path string,b []byte)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".tmp-");if e!=nil{return e};defer os.Remove(f.Name())
 _,e=f.Write(b);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),path)
}
func refresh(ctx context.Context,c *http.Client,cache string)([]pack,error){
 var b strings.Builder
 if _,e:=fetch(ctx,c,rawBase+"catalog-v2.txt",&b,maxCatalog,nil);e!=nil{b.Reset();if _,e=fetch(ctx,c,rawBase+"catalog.txt",&b,maxCatalog,nil);e!=nil{return nil,e}}
 data:=[]byte(b.String());p,e:=parseCatalog(data);if e!=nil{return nil,e};if e=atomicFile(filepath.Join(cache,"catalog.txt"),data);e!=nil{return nil,e};return p,nil
}
func cached(cache string)[]pack{
 f,e:=os.Open(filepath.Join(cache,"catalog.txt"));if e==nil{defer f.Close();b,err:=io.ReadAll(io.LimitReader(f,maxCatalog+1));if err==nil{if p,err:=parseCatalog(b);err==nil{return p}}}
 if p,e:=parseCatalog(bundledV2);e==nil{return p};p,_:=parseCatalog(bundledCatalog);return p
}
func thumbnail(ctx context.Context,c *http.Client,cache string,p pack)([]byte,error){
 name:=p.ID+"-"+p.Version+".rgb565";path:=filepath.Join(cache,name)
 if st,e:=os.Lstat(path);e==nil&&st.Mode().IsRegular()&&st.Size()==thumbBytes{return os.ReadFile(path)}
 var b strings.Builder
 n,e:=fetch(ctx,c,rawBase+"previews/"+name,&b,thumbBytes,nil);if e!=nil{return nil,e};if n!=thumbBytes{return nil,errors.New("Invalid thumbnail")}
 data:=[]byte(b.String());if e=atomicFile(path,data);e!=nil{return nil,e};return data,nil
}
func marker(path string)([]byte,error){
 st,e:=os.Lstat(path);if e!=nil||!st.IsDir(){return nil,errors.New("Invalid pack directory")}
 file:=filepath.Join(path,".pack");st,e=os.Lstat(file);if e!=nil||!st.Mode().IsRegular()||st.Size()<65||st.Size()>1024{return nil,errors.New("Invalid pack marker")}
 return os.ReadFile(file)
}
func packRow(p pack)string{return strings.Join([]string{p.ID,p.Title,p.Version,strconv.Itoa(p.Count),strconv.Itoa(p.Bytes),p.Digest,p.Tag},"\t")}
func installed(dir string,p pack)bool{
 b,e:=marker(filepath.Join(dir,p.ID+"-"+p.Version));return e==nil&&strings.HasPrefix(string(b),p.Digest+"\n")
}
func localPacks(dir string)[]pack{
 entries,e:=os.ReadDir(dir);if e!=nil{return nil};var out []pack
 for _,d:=range entries{if !d.IsDir()||strings.HasPrefix(d.Name(),"."){continue}
  b,e:=marker(filepath.Join(dir,d.Name()));if e!=nil{continue}
  digest,row,ok:=strings.Cut(string(b),"\n");if !ok||!digestRE.MatchString(digest)||row==""{continue}
  header:="AMBIENT-PACKS-1";fields:=strings.Split(row,"\t");if len(fields)==7&&strings.HasPrefix(fields[2],"2-"){header="AMBIENT-PACKS-2"};ps,e:=parseCatalog([]byte(header+"\n"+row));if e!=nil||len(ps)!=1{continue}
  p:=ps[0];if p.Digest==digest&&p.ID+"-"+p.Version==d.Name(){out=append(out,p)}
 };return out
}
func extractPack(ctx context.Context,z *zip.Reader,dir string,p pack)error{
 if len(z.File)!=p.Count{return errors.New("Unexpected file count")}
 seen:=map[string]bool{}
 for _,f:=range z.File{
  if e:=ctx.Err();e!=nil{return e}
  name:=f.Name;ext:=packExt(p);stem:=strings.TrimSuffix(name,ext)
  if !strings.HasSuffix(name,ext)||!strings.HasPrefix(stem,p.ID+"-")||!token(strings.TrimPrefix(stem,p.ID+"-"))||seen[strings.ToLower(name)]||!f.Mode().IsRegular()||f.UncompressedSize64!=uint64(packImageBytes(p)){return errors.New("Invalid wallpaper entry")}
  seen[strings.ToLower(name)]=true
  in,e:=f.Open();if e!=nil{return e}
  out,e:=os.OpenFile(filepath.Join(dir,name),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0644)
  if e!=nil{in.Close();return e}
  n,e:=io.Copy(out,io.LimitReader(in,int64(packImageBytes(p))+1));ce:=out.Close();in.Close()
  if e!=nil{return e};if ce!=nil{return ce};if n!=int64(packImageBytes(p)){return errors.New("Invalid image size")}
 }
 return nil
}
func install(ctx context.Context,c *http.Client,dir string,p pack,progress func(int))error{
 target:=filepath.Join(dir,p.ID+"-"+p.Version)
 if installed(dir,p){return nil}
 if _,e:=os.Lstat(target);!os.IsNotExist(e){return errors.New("Pack directory already exists")}
 var space syscall.Statfs_t
 if e:=syscall.Statfs(dir,&space);e==nil&&uint64(space.Bavail)*uint64(space.Bsize)<uint64(p.Bytes+p.Count*packImageBytes(p)+65536){return errors.New("Not enough card space")}
 stage,e:=os.MkdirTemp(dir,".stage-");if e!=nil{return e};defer os.RemoveAll(stage)
 file:=filepath.Join(stage,"download.zip");f,e:=os.OpenFile(file,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
 hash:=sha256.New()
 n,e:=fetch(ctx,c,releaseBase+p.Tag+"/"+p.ID+".zip",io.MultiWriter(f,hash),p.Bytes,progress);ce:=f.Close()
 if e!=nil{return e};if ce!=nil{return ce};if n!=p.Bytes||hex.EncodeToString(hash.Sum(nil))!=p.Digest{return errors.New("Checksum mismatch")}
 z,e:=zip.OpenReader(file);if e!=nil{return e};e=extractPack(ctx,&z.Reader,stage,p);z.Close();if e!=nil{return e}
 if e=os.Remove(file);e!=nil{return e};if e=ctx.Err();e!=nil{return e}
 if e=os.WriteFile(filepath.Join(stage,".pack"),[]byte(p.Digest+"\n"+packRow(p)+"\n"),0644);e!=nil{return e}
 if _,e=os.Lstat(target);!os.IsNotExist(e){return errors.New("Pack directory already exists")}
 return os.Rename(stage,target)
}

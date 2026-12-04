package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "image"
 "image/png"
 "io"
 "os"
 "path/filepath"
 "strings"
 "time"
)

const lockscreenLimit=5
const lockscreenMax=1000000

// Names identify the source and exact exported bytes. Never overwrite
// existing files, or remove a file unless its content matches its name.
func lockscreenPrefix(p pack,v wallImage)string{
 id:=sha256.Sum256([]byte(favoriteKey(p,v)))
 return "q2wall-"+hex.EncodeToString(id[:12])+"-"
}
func lockscreenName(p pack,v wallImage,b []byte)string{
 hash:=sha256.Sum256(b)
 return lockscreenPrefix(p,v)+hex.EncodeToString(hash[:12])+".png"
}
func lockscreenEntries(dir string)([]os.DirEntry,error){
 entries,e:=os.ReadDir(dir);if e!=nil{return nil,e}
 var out []os.DirEntry
 for _,v:=range entries{
  ext:=strings.ToLower(filepath.Ext(v.Name()))
  if !v.IsDir()&&(ext==".png"||ext==".jpg"||ext==".jpeg"){out=append(out,v)}
 }
 return out,nil
}
func lockscreenOwned(dir string,p pack,v wallImage)(string,error){
 entries,e:=lockscreenEntries(dir);if e!=nil{return "",e}
 prefix:=lockscreenPrefix(p,v)
 for _,entry:=range entries{
  name:=entry.Name()
  if !strings.HasPrefix(name,prefix)||!strings.HasSuffix(name,".png"){continue}
  st,e:=entry.Info();if e!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>=lockscreenMax{continue}
  f,e:=os.Open(filepath.Join(dir,name));if e!=nil{continue}
  b,e:=io.ReadAll(io.LimitReader(f,lockscreenMax));f.Close()
  if e==nil&&name==lockscreenName(p,v,b){return filepath.Join(dir,name),nil}
 }
 return "",nil
}
func encodeLockscreen(raw []byte)([]byte,error){
 im:=image.NewRGBA(image.Rect(0,0,375,320))
 switch len(raw){
 case rgbaBytes:drawRGBA(im,raw)
 case imageBytes:drawRaw(im,0,0,375,320,raw,375,320)
 default:return nil,errors.New("Invalid wallpaper")
 }
 var out bytes.Buffer
 if e:=png.Encode(&out,im);e!=nil{return nil,e}
 if out.Len()>=lockscreenMax{return nil,errors.New("Lock screen image too large")}
 return out.Bytes(),nil
}
func exportLockscreen(dir string,p pack,v wallImage,raw []byte)error{
 if e:=safeDir(dir);e!=nil{return e}
 old,e:=lockscreenOwned(dir,p,v);if e!=nil{return e};if old!=""{return nil}
 entries,e:=lockscreenEntries(dir);if e!=nil{return e}
 if len(entries)>=lockscreenLimit{return errors.New("Lock screen limit: 5 images")}
 b,e:=encodeLockscreen(raw);if e!=nil{return e}
 path:=filepath.Join(dir,lockscreenName(p,v,b))
 // O_EXCL protects a pre-existing user file even if the name collides.
 // The image is fully encoded before creating the final file; on any
 // write or close failure remove only the newly created file.
 f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0644);if e!=nil{return e}
 n,e:=f.Write(b);if e==nil&&n!=len(b){e=io.ErrShortWrite}
 if e==nil{e=f.Sync()};if ce:=f.Close();e==nil{e=ce}
 if e!=nil{_ = os.Remove(path)}
 return e
}
func(s *store)lockscreenDir()string{return filepath.Join(s.root,"lockscreenimage")}
func(s *store)lockscreenInfo()string{
 entries,e:=lockscreenEntries(s.lockscreenDir());if e!=nil{return tr("Can't read lock screens")}
 return fmt.Sprintf("%d / %d %s",len(entries),lockscreenLimit,tr("lock screen images"))
}
func(s *store)isLockscreen(p pack,v wallImage)bool{
 path,e:=lockscreenOwned(s.lockscreenDir(),p,v);return e==nil&&path!=""
}
func(s *store)toggleLockscreen(){
 if !s.localImage(){return}
 if s.busy!=""&&s.busy!="IMAGE"{return}
 p,v:=*s.gallery,s.images[s.imageIndex];if v.Owner!=nil{p=*v.Owner}
 dir:=s.lockscreenDir()
 path,e:=lockscreenOwned(dir,p,v)
 if e==nil&&path!=""{
  e=os.Remove(path)
  if e==nil{s.message="Removed from Lock Screen"}
 }else if e==nil{
  var raw []byte
  raw,e=regularBytes(filepath.Join(s.dir,key(p),v.File),packImageBytes(p))
  if e==nil{e=exportLockscreen(dir,p,v,raw)}
  if e==nil{s.message="Added to Lock Screen"}
 }
 if e!=nil{s.message=e.Error()}
 s.reveal=time.Now().Add(2*time.Second)
}
func drawLockMark(im *image.RGBA,x,y int,on bool){
 box(im,x-10,y-10,20,20,4,ui.ink)
 box(im,x-8,y-8,16,16,3,ui.rest)
 if on{
  for i:=0;i<5;i++{rect(im,x-6+i,y+i,2,2,ui.ink)}
  for i:=0;i<9;i++{rect(im,x-2+i,y+4-i,2,2,ui.ink)}
 }
}

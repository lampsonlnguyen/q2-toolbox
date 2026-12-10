package main

// Font and Now Playing behavior adapted from MIT-licensed q2-customizer.
// See NOTICE-customizer.txt. Only temporary bind mounts; no boot-target writes.
import (
 "bytes"
 "encoding/binary"
 "errors"
 "fmt"
 "image"
 _ "image/jpeg"
 "image/png"
 "io"
 "os"
 "path/filepath"
 "strings"
 "syscall"
)
const (
 fontTarget="/release/assets/default/raw/fonts/default.ttf"
 pageTarget="/release/assets/default/raw/ui/playing_page.bin"
 bgTarget="/release/assets/default/raw/images/xx/menu_coverflowdown.png"
 customTmp="/tmp/q2-toolbox-custom"
 assetLimit=8*1024*1024
)
type customKind string
const(customFont customKind="fonts";customBG customKind="backgrounds";customCover customKind="covers")
func customBase(root string)string{return filepath.Join(root,".toolbox")}
func customDir(root string,k customKind)string{return filepath.Join(customBase(root),string(k))}
func selectionPath(root string,k customKind)string{return filepath.Join(customBase(root),"active_"+string(k)+".txt")}
func initCustom(root string)error{
 if e:=safeDir(customBase(root));e!=nil{return e};for _,k:=range allCustomKinds{if e:=safeDir(customDir(root,k));e!=nil{return e}};return nil
}
func customName(k customKind,n string)bool{
 if n==""||len(n)>120||strings.HasPrefix(n,".")||strings.ContainsAny(n,"/\\\x00\r\n"){return false}
 if packKind(k){return n!=".."&&!strings.Contains(n,"..")};if k==customLang{return languageNameRE.MatchString(n)};ext:=strings.ToLower(filepath.Ext(n));if k==customFont||k==customCJK{return ext==".ttf"};return ext==".png"||ext==".jpg"||ext==".jpeg"
}
func customRead(path string,limit int)([]byte,error){
 st,e:=os.Lstat(path);if e!=nil{return nil,e};if !st.Mode().IsRegular()||st.Size()<1||st.Size()>int64(limit){return nil,errors.New("Invalid or oversized file")}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close();b,e:=io.ReadAll(io.LimitReader(f,int64(limit)+1));if e==nil&&len(b)>limit{e=errors.New("File too large")};return b,e
}
func selected(root string,k customKind)(string,error){
 b,e:=customRead(selectionPath(root,k),256);if os.IsNotExist(e){return "",nil};if e!=nil{return "",e}
 n:=strings.TrimRight(string(b),"\r\n");if n!=""&&!customName(k,n){return "",errors.New("Invalid saved selection")};return n,nil
}
// Copy the complete compatible legacy library once per rescan, without overwriting.
func importLegacyCustom(root string) error {
 if e:=initCustom(root);e!=nil{return e}
 legacy:=filepath.Join(root,".customizer")
 st,e:=os.Lstat(legacy);if os.IsNotExist(e){return nil};if e!=nil{return e};if !st.IsDir(){return errors.New("Invalid Customizer directory")}
 var problems []error
 for _,entry:=range []struct{k customKind; file string}{{customFont,"active_font.txt"},{customBG,"active_bg.txt"}}{
  dir:=filepath.Join(legacy,string(entry.k))
  st,e:=os.Lstat(dir);if os.IsNotExist(e){continue};if e!=nil||!st.IsDir(){problems=append(problems,fmt.Errorf("Invalid legacy %s directory",entry.k));continue}
  items,e:=os.ReadDir(dir);if e!=nil{problems=append(problems,e);continue}
  conflicts:=map[string]bool{}
  for _,item:=range items{
   n:=item.Name();if !item.Type().IsRegular()||!customName(entry.k,n){continue}
   dst:=filepath.Join(customDir(root,entry.k),n)
   b,e:=customRead(filepath.Join(dir,n),assetLimit);if e!=nil{problems=append(problems,e);conflicts[n]=true;continue}
   if entry.k==customFont{e=fontData(b)}else{_,e=backgroundImage(b)}
   if e!=nil{problems=append(problems,fmt.Errorf("%s: %w",n,e));conflicts[n]=true;continue}
   if existing,e:=customRead(dst,assetLimit);e==nil{if !bytes.Equal(existing,b){problems=append(problems,fmt.Errorf("Customizer asset conflicts: %s",n));conflicts[n]=true}}else if os.IsNotExist(e){if e=atomicFile(dst,b);e!=nil{problems=append(problems,e);conflicts[n]=true}}else{problems=append(problems,e);conflicts[n]=true}
  }
  if _,e:=os.Lstat(selectionPath(root,entry.k));e==nil{continue}else if !os.IsNotExist(e){problems=append(problems,e);continue}
  b,e:=customRead(filepath.Join(legacy,entry.file),256);if os.IsNotExist(e){continue};if e!=nil{problems=append(problems,e);continue}
  n:=strings.TrimRight(string(b),"\r\n");if n==""{continue};if !customName(entry.k,n)||conflicts[n]{problems=append(problems,fmt.Errorf("Invalid or conflicting legacy selection: %s",n));continue}
  if e=saveSelection(root,entry.k,n);e!=nil{problems=append(problems,e)}
 }
 return errors.Join(problems...)
}
func customItems(root string,k customKind)[]string{
 out:=[]string{""}; entries,e:=os.ReadDir(customDir(root,k));if e!=nil{return out}
 for _,v:=range entries{if len(out)>=129{break};if ((packKind(k)&&v.IsDir())||(!packKind(k)&&v.Type().IsRegular()))&&customName(k,v.Name()){out=append(out,v.Name())}};return out
}
func fontData(b []byte)error{
 if len(b)<12||binary.BigEndian.Uint32(b)!=0x10000{return errors.New("Expected TrueType font")}
 n:=int(binary.BigEndian.Uint16(b[4:]));if n<1||n>256||12+16*n>len(b){return errors.New("Invalid font directory")}
 required:=map[string]bool{"cmap":false,"head":false,"hhea":false,"hmtx":false,"maxp":false,"loca":false,"glyf":false}
 for i:=0;i<n;i++{p:=b[12+16*i:];off:=uint64(binary.BigEndian.Uint32(p[8:]));size:=uint64(binary.BigEndian.Uint32(p[12:]));if off+size>uint64(len(b)){return errors.New("Invalid font table")};tag:=string(p[:4]);if _,ok:=required[tag];ok&&size>0{required[tag]=true}}
 for _,ok:=range required{if !ok{return errors.New("Missing TrueType table")}};return nil
}
func backgroundImage(b []byte)(image.Image,error){
 cfg,format,e:=image.DecodeConfig(bytes.NewReader(b));if e!=nil{return nil,e}
 if (format!="png"&&format!="jpeg")||cfg.Width<1||cfg.Height<1||cfg.Width>4096||cfg.Height>4096||int64(cfg.Width)*int64(cfg.Height)>2*1024*1024{return nil,errors.New("Unsupported image dimensions")}
 im,_,e:=image.Decode(bytes.NewReader(b));return im,e
}
func backgroundScale(src image.Image,w,h int)*image.RGBA{
 out:=image.NewRGBA(image.Rect(0,0,w,h));r:=src.Bounds();sw,sh:=r.Dx(),r.Dy()
 if sw*h>sh*w{sw=sh*w/h}else{sh=sw*h/w};if sw<1{sw=1};if sh<1{sh=1}
 ox,oy:=r.Min.X+(r.Dx()-sw)/2,r.Min.Y+(r.Dy()-sh)/2
 for y:=0;y<h;y++{for x:=0;x<w;x++{out.Set(x,y,src.At(ox+x*sw/w,oy+y*sh/h))}};return out
}
func saveSelection(root string,k customKind,n string)error{
 if e:=initCustom(root);e!=nil{return e};if k!=customFont&&k!=customBG&&k!=customCover{if e:=prepareExtra(root,k,n);e!=nil{return e};return atomicFile(selectionPath(root,k),[]byte(n+"\n"))};if n!=""{
 if !customName(k,n){return errors.New("Invalid name")};b,e:=customRead(filepath.Join(customDir(root,k),n),assetLimit);if e!=nil{return e}
 if k==customFont{e=fontData(b)}else{_,e=backgroundImage(b)};if e!=nil{return e}}
 return atomicFile(selectionPath(root,k),[]byte(n+"\n"))
}
var bgKeys=[]string{"style:normal:bg_image","style:normal:bg_image_draw_type","style:disable:bg_image","style:disable:bg_image_draw_type","style:focused:bg_image","style:focused:bg_image_draw_type"}
// Preserve the header and all child widgets including translations.
func patchPlayingPage(b []byte)([]byte,error){
 if len(b)<54||len(b)>262144||!bytes.Equal(b[:4],[]byte{0x12,0x12,0x22,0x11}){return nil,errors.New("Unsupported Now Playing layout")}
 out:=append([]byte(nil),b[:52]...);i:=52
 for i<len(b)&&b[i]!=0{
 k:=bytes.IndexByte(b[i:],0);if k<0{return nil,errors.New("Truncated layout key")};vstart:=i+k+1
 v:=bytes.IndexByte(b[vstart:],0);if v<0{return nil,errors.New("Truncated layout value")};end:=vstart+v+1
 replace:=false;for _,key:=range bgKeys{if string(b[i:i+k])==key{replace=true}};if !replace{out=append(out,b[i:end]...)};i=end
 }
 if i>=len(b){return nil,errors.New("Missing layout terminator")}
 for j,k:=range bgKeys{val:="menu_coverflowdown";if j%2==1{val="scale"};out=append(out,[]byte(k+"\x00"+val+"\x00")...)}
 return append(out,b[i:]...),nil
}
func ownedMount(src,dst string)(bool,error){
 b,e:=os.ReadFile("/proc/self/mountinfo");if e!=nil{return false,e}
 for _,l:=range strings.Split(string(b),"\n"){f:=strings.Fields(l);if len(f)>5&&f[4]==dst{
 a,e:=os.Stat(src);if e!=nil{return false,fmt.Errorf("Another app owns %s",dst)};z,e:=os.Stat(dst);if e!=nil||!os.SameFile(a,z){return false,fmt.Errorf("Another app owns %s",dst)};return true,nil}}
 return false,nil
}
func detachOwned(src,dst string)error{on,e:=ownedMount(src,dst);if e!=nil{return e};if on{return syscall.Unmount(dst,0)};return nil}
func bindAsset(src,dst string,b []byte)error{if e:=atomicFile(src,b);e!=nil{return e};return syscall.Mount(src,dst,"",syscall.MS_BIND,"")}
func applyFont(root string)error{
 n,e:=selected(root,customFont);if e!=nil{return e};var b []byte
 if n!=""{b,e=customRead(filepath.Join(customDir(root,customFont),n),assetLimit);if e==nil{e=fontData(b)};if e!=nil{return e}}
 src:=filepath.Join(customTmp,"font.ttf");if e=detachOwned(src,fontTarget);e!=nil{return e};if n==""{return nil};return bindAsset(src,fontTarget,b)
}
func applyBackground(root string)error{
 n,e:=selected(root,customBG);if e!=nil{return e};var encoded bytes.Buffer
 if n!=""{b,e:=customRead(filepath.Join(customDir(root,customBG),n),assetLimit);if e!=nil{return e};im,e:=backgroundImage(b);if e!=nil{return e};if e=png.Encode(&encoded,backgroundScale(im,375,288));e!=nil{return e}}
 page,bg:=filepath.Join(customTmp,"playing_page.bin"),filepath.Join(customTmp,"np.png")
 for _,p:=range [][2]string{{page,pageTarget},{bg,bgTarget}}{if _,e:=ownedMount(p[0],p[1]);e!=nil{return e}}
 if e=detachOwned(page,pageTarget);e!=nil{return e};if e=detachOwned(bg,bgTarget);e!=nil{return e};if n==""{return nil}
 raw,e:=customRead(pageTarget,262144);if e!=nil{return e};patched,e:=patchPlayingPage(raw);if e!=nil{return e}
 if e=bindAsset(bg,bgTarget,encoded.Bytes());e!=nil{return e}
 if e=bindAsset(page,pageTarget,patched);e!=nil{_ = detachOwned(bg,bgTarget);return e};return nil
}
func applyCustomizations(root string)error{
 if e:=initCustom(root);e!=nil{return e};if e:=safeDir(customTmp);e!=nil{return e};if e:=os.Chmod(customTmp,0700);e!=nil{return e}
 return errors.Join(applyFont(root),applyBackground(root),applyCovers(root))
}

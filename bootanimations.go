package main
import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "image"
 "image/gif"
 "image/jpeg"
 "os"
 "path/filepath"
 "strings"
)
const bootBase = rawBase + "assets/boot_animations/"
const bootMax = 512*1024
type bootEntry struct { file,title,digest string }
func bootCatalog(data []byte)([]bootEntry,error){
 var out []bootEntry
 for _,line:=range strings.Split(string(data),"\n"){
 line=strings.TrimSpace(line);if line==""||strings.HasPrefix(line,"#"){continue}
 f:=strings.Split(line,"\t")
 if len(f)!=3||!token(f[0])||!strings.HasSuffix(f[0],".gif")||len(f[1])>80||f[1]==""||!digestRE.MatchString(f[2])||len(out)>=64{return nil,fmt.Errorf("invalid GIF catalog")}
 for _,p:=range out{if strings.EqualFold(p.file,f[0]){return nil,fmt.Errorf("duplicate GIF")}}
 out=append(out,bootEntry{f[0],f[1],f[2]})
 };return out,nil
}
func bootValidate(b []byte)error{
 if len(b)>bootMax||len(b)<14{return fmt.Errorf("GIF size")}
 cfg,e:=gif.DecodeConfig(bytes.NewReader(b));if e!=nil||cfg.Width!=375||cfg.Height!=320{return fmt.Errorf("GIF dimensions")}
 // Bound the number and dimensions of frames before DecodeAll allocates them.
 i:=13;if b[10]&128!=0{i+=3<<(int(b[10]&7)+1)}
 frames:=0;delay:=10;total:=0
 for i<len(b){
 switch b[i]{
 case 0x3b:if frames==0||i!=len(b)-1{return fmt.Errorf("GIF trailer")};_,e:=gif.DecodeAll(bytes.NewReader(b));return e
 case 0x21:if i+2>=len(b){return fmt.Errorf("GIF extension")};if b[i+1]==0xf9{if i+7>=len(b)||b[i+2]!=4{return fmt.Errorf("GIF delay")};delay=int(b[i+4])+256*int(b[i+5]);if delay<2{delay=10}};i+=2
 case 0x2c:if i+10>=len(b){return fmt.Errorf("GIF frame")};x:=int(b[i+1])+256*int(b[i+2]);y:=int(b[i+3])+256*int(b[i+4]);w:=int(b[i+5])+256*int(b[i+6]);h:=int(b[i+7])+256*int(b[i+8]);if w<1||h<1||x+w>375||y+h>320||delay<7{return fmt.Errorf("GIF frame bounds or speed")};frames++;total+=delay;delay=10;if frames>42||total>300{return fmt.Errorf("GIF duration")};flags:=b[i+9];i+=10;if flags&128!=0{i+=3<<(int(flags&7)+1)};i++
 default:return fmt.Errorf("GIF block")
 }
 for {if i>=len(b){return fmt.Errorf("GIF truncated")};n:=int(b[i]);i++;if n==0{break};i+=n}
 };return fmt.Errorf("GIF truncated")
}
func(s *store) changeTab(t int){s.tab=t;s.bootPending=false;s.index=0;s.clamp();if t==3{s.refreshBoot()}}
func(s *store) refreshBoot(){if s.c==nil||s.results==nil{return};s.start("BOOTCAT",func(ctx context.Context)result{var b bytes.Buffer;_,e:=fetch(ctx,s.c,bootBase+"catalog.txt",&b,maxCatalog,nil);if e!=nil{return result{err:e}};p,e:=bootCatalog(b.Bytes());return result{boots:p,err:e}})}
func(s *store) getBoot(){if s.c==nil||s.results==nil||s.bootIndex<0||s.bootIndex>=len(s.bootEntries)||s.busy!=""{return};p:=s.bootEntries[s.bootIndex];s.start("BOOTGET",func(ctx context.Context)result{var b bytes.Buffer;_,e:=fetch(ctx,s.c,bootBase+p.file,&b,bootMax,nil);if e==nil&&fmt.Sprintf("%x",sha256.Sum256(b.Bytes()))!=p.digest{e=fmt.Errorf("checksum mismatch")};if e==nil{e=bootValidate(b.Bytes())};d:=filepath.Join(s.root,".q2","bootanimations");if e==nil{e=safeDir(filepath.Join(s.root,".q2"))};if e==nil{e=safeDir(d)};if e==nil{e=saveBoot(d,p.file,b.Bytes())};return result{err:e}})}
func bootKey(p bootEntry)string{return "boot-"+p.digest}
func(s *store) requestBootThumb(){
 if s.c==nil||s.results==nil||s.busy!=""{return}
 start:=s.bootIndex/2*2
 for i:=start;i<len(s.bootEntries)&&i<start+2;i++{
  p:=s.bootEntries[i];id:=bootKey(p)
  if s.previews[id]!=nil||s.failed[id]{continue}
  s.start("BOOTPREVIEW",func(ctx context.Context)result{
   path:=filepath.Join(s.cache,id+".rgb565")
   if b,e:=regularBytes(path,thumbBytes);e==nil{return result{id:id,thumb:b}}
   var b bytes.Buffer
   n,e:=fetch(ctx,s.c,bootBase+strings.TrimSuffix(p.file,".gif")+".rgb565",&b,thumbBytes,nil)
   if e==nil&&n!=thumbBytes{e=fmt.Errorf("invalid boot preview")}
   if e==nil{_ = atomicFile(path,b.Bytes())}
   return result{id:id,thumb:b.Bytes(),err:e}
  });return
 }
}
func(s *store) drawBoot(im *image.RGBA){
 titleBar(im,"Boot Animations");sans14.text(im,viewW/2,barHeight(),320,tabsHeight(),alignCentre,"Download GIFs; apply in Display settings",ui.quiet)
 start:=s.bootIndex/2*2
 for i:=start;i<len(s.bootEntries)&&i<start+2;i++{
  p:=s.bootEntries[i];y:=rowsTop()+(i-start)*rowHeight;ink:=ui.ink
  if i==s.bootIndex{chosenRow(im,y,rowHeight);ink=ui.pickInk}
  preview(im,28,y+8,s.previews[bootKey(p)])
  nameFace().text(im,138,y+10,174,28,alignLeft,p.title,ink)
  state:="Download";if _,e:=os.Stat(filepath.Join(s.root,".q2","bootanimations",p.file));e==nil{state="Saved"}
  sans14.text(im,138,y+42,174,28,alignLeft,state,ink)
 }
 msg:=s.bootMessage;if s.busy=="BOOTCAT"{msg="Checking GitHub..."};if s.busy=="BOOTGET"{msg="Downloading..."}
 sans14.text(im,viewW/2,rowsTop()+2*rowHeight,300,42,alignCentre,msg,ui.quiet)
}
func(s *store) handleBoot(e event,w *wheelMotion)bool{if e.kind=='w'{s.bootIndex=min(max(s.bootIndex+w.eventSteps(e),0),max(0,len(s.bootEntries)-1))};if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:if s.busy=="BOOTGET"||s.busy=="BOOTCAT"{s.cancel()}else{s.backHome()};case keyPrev:s.bootIndex=max(0,s.bootIndex-1);case keyNext:s.bootIndex=min(max(0,len(s.bootEntries)-1),s.bootIndex+1);case keyCentre:if s.busy=="BOOTPREVIEW"{s.bootPending=true;s.cancel()}else{s.getBoot()};case keyPlay:s.refreshBoot()}};if e.kind=='t'&&e.act=='u'{if e.y>=rowsTop()&&e.y<rowsTop()+2*rowHeight{i:=s.bootIndex/2*2+(e.y-rowsTop())/rowHeight;if i<len(s.bootEntries){if i==s.bootIndex{if s.busy=="BOOTPREVIEW"{s.bootPending=true;s.cancel()}else{s.getBoot()}}else{s.bootIndex=i}}}};return false}

 // Generate the firmware thumbnail once at download time, not while browsing Settings.
func saveBoot(dir,name string,data []byte) error {
 animation,e:=gif.DecodeAll(bytes.NewReader(data));if e!=nil{return e};frame:=animation.Image[len(animation.Image)/2]
 thumb:=image.NewRGBA(image.Rect(0,0,100,85))
 bounds:=frame.Bounds()
 for y:=0;y<85;y++{for x:=0;x<100;x++{
 sx,sy:=x*375/100,y*320/85
 if image.Pt(sx,sy).In(bounds){thumb.Set(x,y,frame.At(sx,sy))}
 }}
 var b bytes.Buffer
 if e=jpeg.Encode(&b,thumb,&jpeg.Options{Quality:80});e!=nil{return e}
 preview:=filepath.Join(dir,strings.TrimSuffix(name,".gif")+".jpg")
 if e=atomicFile(preview,b.Bytes());e!=nil{return e}
 return atomicFile(filepath.Join(dir,name),data)
}

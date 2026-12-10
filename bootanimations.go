package main
import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "image"
 "image/gif"
 "image/draw"
 "image/color"
 "time"
 "image/jpeg"
 "os"
 "os/exec"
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
 if len(f)!=3||!token(f[0])||len(f[0])>=96||!strings.HasSuffix(f[0],".gif")||len(f[1])>80||f[1]==""||!digestRE.MatchString(f[2])||len(out)>=64{return nil,fmt.Errorf("invalid GIF catalog")}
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
 case 0x3b:if frames==0||i!=len(b)-1{return fmt.Errorf("GIF trailer")};return nil
 case 0x21:if i+2>=len(b){return fmt.Errorf("GIF extension")};if b[i+1]==0xf9{if i+7>=len(b)||b[i+2]!=4{return fmt.Errorf("GIF delay")};delay=int(b[i+4])+256*int(b[i+5]);if delay<2{delay=10}};i+=2
 case 0x2c:if i+10>=len(b){return fmt.Errorf("GIF frame")};x:=int(b[i+1])+256*int(b[i+2]);y:=int(b[i+3])+256*int(b[i+4]);w:=int(b[i+5])+256*int(b[i+6]);h:=int(b[i+7])+256*int(b[i+8]);if w<1||h<1||x+w>375||y+h>320||delay<6{return fmt.Errorf("GIF frame bounds or speed")};frames++;total+=delay;delay=10;if frames>46||total>300{return fmt.Errorf("GIF duration")};flags:=b[i+9];i+=10;if flags&128!=0{i+=3<<(int(flags&7)+1)};i++
 default:return fmt.Errorf("GIF block")
 }
 for {if i>=len(b){return fmt.Errorf("GIF truncated")};n:=int(b[i]);i++;if n==0{break};i+=n}
 };return fmt.Errorf("GIF truncated")
}
func(s *store) changeTab(t int){s.tab=t;s.bootPending=false;s.index=0;s.clamp();if t==3{s.refreshBoot()}}
func(s *store) refreshBoot(){
 s.bootEntries=nil;s.bootIndex=0;s.bootMessage=""
 files,_:=os.ReadDir(filepath.Join(s.root,"bootanimations"))
 for _,f:=range files{
  if bootName(f.Name())&&f.Type().IsRegular(){
   s.bootEntries=append(s.bootEntries,bootEntry{file:f.Name(),title:strings.TrimSuffix(f.Name(),filepath.Ext(f.Name()))})
  }
 }
 if s.c==nil||s.results==nil{return};s.start("BOOTCAT",func(ctx context.Context)result{var b bytes.Buffer;_,e:=fetch(ctx,s.c,bootBase+"catalog.txt",&b,maxCatalog,nil);if e!=nil{return result{err:e}};p,e:=bootCatalog(b.Bytes());return result{boots:p,err:e}})}
func(s *store) getBoot(){
 if s.c==nil||s.results==nil||s.bootIndex<0||s.bootIndex>=len(s.bootEntries)||s.busy!=""{return}
 p:=s.bootEntries[s.bootIndex];s.bootMessage="Loading preview..."
 s.start("BOOTGET",func(ctx context.Context)result{
  d:=filepath.Join(s.root,"bootanimations")
  data,e:=customRead(filepath.Join(d,p.file),bootMax)
  if e!=nil&&p.digest!=""{data,e=customRead(filepath.Join(s.root,".q2","bootanimations",p.file),bootMax)}
  cached:=e==nil&&fmt.Sprintf("%x",sha256.Sum256(data))==p.digest
  if !cached&&p.digest!=""{var b bytes.Buffer;_,e=fetch(ctx,s.c,bootBase+p.file,&b,bootMax,nil);data=b.Bytes()}
  if e==nil&&p.digest!=""&&fmt.Sprintf("%x",sha256.Sum256(data))!=p.digest{e=fmt.Errorf("checksum mismatch")}
  if e==nil{e=bootValidate(data)}
  var g *gif.GIF
  if e==nil{g,e=gif.DecodeAll(bytes.NewReader(data))}
  if e==nil{e=ctx.Err()}
  if e==nil&&p.digest!=""{e=safeDir(d);if e==nil{e=saveBootDecoded(d,p.file,data,g)}}
  if e==nil{e=ctx.Err()}
  return result{err:e,animation:g,id:fmt.Sprintf("%x",sha256.Sum256(data))}
 })
}
func bootKey(p bootEntry)string{if p.digest==""{return "saved-"+p.file};return "boot-"+p.digest}
func(s *store) requestBootThumb(){
 if s.bootAnimation!=nil||s.c==nil||s.results==nil||s.busy!=""{return}
 start:=s.bootIndex/2*2
 for i:=start;i<len(s.bootEntries)&&i<start+2;i++{
  p:=s.bootEntries[i];id:=bootKey(p)
  if s.previews[id]!=nil||s.failed[id]{continue}
  s.start("BOOTPREVIEW",func(ctx context.Context)result{
   if p.digest==""{
    data,e:=customRead(filepath.Join(s.root,"bootanimations",p.file),bootMax)
    if e==nil{e=bootValidate(data)}
    if e!=nil{return result{id:id,err:e}}
    frame,e:=gif.Decode(bytes.NewReader(data));if e!=nil{return result{id:id,err:e}}
    im:=image.NewRGBA(image.Rect(0,0,375,320));draw.Draw(im,frame.Bounds(),frame,frame.Bounds().Min,draw.Src)
    return result{id:id,thumb:resizeRaw(im.Pix,94,80)}
   }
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
 if s.bootAnimation!=nil{draw.Draw(im,im.Bounds(),s.bootCanvas,image.Point{},draw.Src);rect(im,0,viewH-32,viewW,32,ui.rest);sans14.text(im,viewW/2,viewH-32,viewW-32,32,alignCentre,"Centre: Set at startup    Back: Cancel",ui.ink);return}
 titleBar(im,"Boot Animations");sans14.text(im,viewW/2,barHeight(),320,tabsHeight(),alignCentre,"Choose a GIF to preview",ui.quiet)
 start:=s.bootIndex/2*2
 for i:=start;i<len(s.bootEntries)&&i<start+2;i++{
  p:=s.bootEntries[i];y:=rowsTop()+(i-start)*rowHeight;ink:=ui.ink
  if i==s.bootIndex{chosenRow(im,y,rowHeight);ink=ui.pickInk}
  preview(im,28,y+8,s.previews[bootKey(p)])
  nameFace().text(im,138,y+10,174,28,alignLeft,p.title,ink)
  state:="Download";if _,e:=os.Stat(filepath.Join(s.root,"bootanimations",p.file));e==nil{state="Saved"}
  sans14.text(im,138,y+42,174,28,alignLeft,state,ink)
 }
 msg:=s.bootMessage;if s.busy=="BOOTCAT"{msg="Checking GitHub..."};if s.busy=="BOOTGET"{msg="Loading GIF..."}
 sans14.text(im,viewW/2,rowsTop()+2*rowHeight,300,42,alignCentre,msg,ui.quiet)
}
func(s *store) handleBoot(e event,w *wheelMotion)bool{if s.bootAnimation!=nil{
  apply:=e.kind=='k'&&e.act=='u'&&e.code==keyCentre || e.kind=='t'&&e.act=='u'&&e.y>=viewH-32
  close:=e.kind=='k'&&e.act=='u'&&e.code==keyReturn || e.kind=='t'&&e.act=='u'
  if apply||close{
   s.bootAnimation=nil;s.bootCanvas=nil;s.bootRestore=nil
   if apply && s.bootIndex>=0 && s.bootIndex<len(s.bootEntries){
    path:=filepath.Join(s.root,"bootanimations",s.bootEntries[s.bootIndex].file)
    s.bootMessage="Setting startup animation..."
    if _,err:=os.Stat("/usr/bin/q2animprep");os.IsNotExist(err){
     if err:=queueStartup(s.root,s.bootEntries[s.bootIndex].file,s.bootDigest);err!=nil{s.bootMessage=err.Error()}else{s.applyRequested=true}
     return false
    }
    s.start("BOOTAPPLY",func(ctx context.Context) result {return result{err:activateBoot(ctx,path)}})
   }
  }
  return false
 };if s.busy=="BOOTAPPLY"{return false};if s.busy=="BOOTGET"{if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{s.cancel()};return false};if e.kind=='w'{s.bootIndex=min(max(s.bootIndex+w.eventSteps(e),0),max(0,len(s.bootEntries)-1))};if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:if s.busy=="BOOTGET"||s.busy=="BOOTCAT"{s.cancel()}else{s.backHome()};case keyPrev:s.bootIndex=max(0,s.bootIndex-1);case keyNext:s.bootIndex=min(max(0,len(s.bootEntries)-1),s.bootIndex+1);case keyCentre:if s.busy=="BOOTPREVIEW"||s.busy=="BOOTCAT"&&len(s.bootEntries)>0{s.bootPending=true;s.cancel()}else{s.getBoot()};case keyPlay:s.refreshBoot()}};if e.kind=='t'&&e.act=='u'{if e.y>=rowsTop()&&e.y<rowsTop()+2*rowHeight{i:=s.bootIndex/2*2+(e.y-rowsTop())/rowHeight;if i<len(s.bootEntries){s.bootIndex=i;if s.busy=="BOOTPREVIEW"||s.busy=="BOOTCAT"&&len(s.bootEntries)>0{s.bootPending=true;s.cancel()}else{s.getBoot()}}}};return false}

 // Generate the firmware thumbnail once at download time, not while browsing Settings.
func saveBoot(dir,name string,data []byte) error {
 animation,e:=gif.DecodeAll(bytes.NewReader(data));if e!=nil{return e};return saveBootDecoded(dir,name,data,animation)
}
func saveBootDecoded(dir,name string,data []byte,animation *gif.GIF) error {
 var e error;frame:=animation.Image[len(animation.Image)/2]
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

 // Composite only the current frame, with one optional restore buffer.
 func(s *store) beginBootPreview(g *gif.GIF){
  if g==nil||len(g.Image)==0{return}
  s.bootAnimation=g;s.bootCanvas=image.NewRGBA(image.Rect(0,0,viewW,viewH));s.bootRestore=nil;s.bootFrame=-1;s.bootNext=time.Time{};s.advanceBootPreview(time.Now())
 }
 func(s *store) advanceBootPreview(now time.Time)bool{
  g:=s.bootAnimation;if g==nil||now.Before(s.bootNext){return false}
  canvas:=s.bootCanvas
  if s.bootFrame<0||s.bootFrame+1==len(g.Image){
   draw.Draw(canvas,canvas.Bounds(),image.NewUniform(color.Black),image.Point{},draw.Src);s.bootFrame=0
  }else{
   prev:=s.bootFrame
   if prev<len(g.Disposal){switch g.Disposal[prev]{case gif.DisposalBackground:draw.Draw(canvas,g.Image[prev].Bounds(),image.NewUniform(color.Black),image.Point{},draw.Src);case gif.DisposalPrevious:if s.bootRestore!=nil{draw.Draw(canvas,canvas.Bounds(),s.bootRestore,image.Point{},draw.Src)}}}
   s.bootFrame++
  }
  i:=s.bootFrame
  if i<len(g.Disposal)&&g.Disposal[i]==gif.DisposalPrevious{if s.bootRestore==nil{s.bootRestore=image.NewRGBA(canvas.Bounds())};draw.Draw(s.bootRestore,canvas.Bounds(),canvas,image.Point{},draw.Src)}
  f:=g.Image[i];draw.Draw(canvas,f.Bounds(),f,f.Bounds().Min,draw.Over)
  delay:=100*time.Millisecond;if i<len(g.Delay){if g.Delay[i]>=2{delay=time.Duration(g.Delay[i])*10*time.Millisecond}}
  s.bootNext=now.Add(delay);return true
 }

func activateBoot(ctx context.Context, path string) error {
 const helper="/usr/bin/q2animprep"
 if _,err:=os.Stat(helper);os.IsNotExist(err){return fmt.Errorf("Saved. Select in Settings > Display > Appearance > Startup Screen")}
 for _,mode:=range []string{"--preview","--select"}{
  if err:=exec.CommandContext(ctx,helper,mode,path).Run();err!=nil{return fmt.Errorf("Could not set startup animation")}
 }
 return nil
}

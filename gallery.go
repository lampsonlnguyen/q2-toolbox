package main

import (
 "context"
 "encoding/binary"
 "encoding/json"
 "errors"
 "fmt"
 "image"
 "image/color"
 "io"
 "os"
 "path/filepath"
 "strings"
 "time"
)

const detailBytes=188*160*2
type wallImage struct { Owner *pack `json:"-"`; ID string `json:"id"`; Name string `json:"name"`; File string `json:"file"`; Thumbnail string `json:"thumbnail"`; Preview string `json:"preview"` }
type manifest struct { Schema int; ID,Version string; Images []wallImage }

func parseManifest(data []byte,p pack)([]wallImage,error){
 var m manifest
 if len(data)>maxCatalog||json.Unmarshal(data,&m)!=nil||m.Schema!=1||m.ID!=p.ID||m.Version!=p.Version||len(m.Images)!=p.Count{return nil,errors.New("Invalid image manifest")}
 seen:=map[string]bool{}
 for _,v:=range m.Images{
  if !token(v.ID)||seen[strings.ToLower(v.ID)]||len(v.Name)==0||len(v.Name)>120||v.File!=p.ID+"-"+v.ID+packExt(p)||v.Thumbnail!=v.ID+".rgb565"||v.Preview!=v.ID+"-detail.rgb565"{return nil,errors.New("Invalid image entry")}
  seen[strings.ToLower(v.ID)]=true
 };return m.Images,nil
}
func regularBytes(path string,n int)([]byte,error){
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()!=int64(n){return nil,errors.New("Invalid image file")}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,int64(n)+1));if e!=nil||len(b)!=n{return nil,errors.New("Invalid image length")};return b,nil
}
func localImages(dir string,p pack)[]wallImage{
 if !installed(dir,p){return nil}
 path:=filepath.Join(dir,key(p));entries,e:=os.ReadDir(path);if e!=nil{return nil};var out []wallImage
 for _,entry:=range entries{
  name:=entry.Name();ext:=packExt(p);stem:=strings.TrimSuffix(name,ext);id:=strings.TrimPrefix(stem,p.ID+"-")
  if !strings.HasSuffix(name,ext)||!strings.HasPrefix(stem,p.ID+"-")||!token(id){continue}
  st,e:=entry.Info();if e!=nil||!st.Mode().IsRegular()||st.Size()!=int64(packImageBytes(p)){continue}
  out=append(out,wallImage{ID:id,Name:strings.Title(strings.ReplaceAll(id,"-"," ")),File:name,Thumbnail:id+".rgb565",Preview:id+"-detail.rgb565"})
 };return out
}
func (s *store) getManifest(ctx context.Context,p pack)([]wallImage,error){
 path:=filepath.Join(s.cache,key(p)+"-manifest.json")
 if st,e:=os.Lstat(path);e==nil&&st.Mode().IsRegular()&&st.Size()<=maxCatalog{if b,e:=os.ReadFile(path);e==nil{if v,e:=parseManifest(b,p);e==nil{return v,nil}}}
 var b strings.Builder
 _,e:=fetch(ctx,s.c,rawBase+"previews/"+p.ID+"/"+p.Version+"/manifest.json",&b,maxCatalog,nil);if e!=nil{return nil,e}
 data:=[]byte(b.String());v,e:=parseManifest(data,p);if e!=nil{return nil,e};if e=atomicFile(path,data);e!=nil{return nil,e};return v,nil
}
func imageKey(p pack,v wallImage,large bool)string{
 if v.Owner!=nil{p=*v.Owner};suffix:="-thumb";if large{suffix="-large"};return "image/"+key(p)+"/"+v.ID+suffix
}
func resizeRaw(b []byte,w,h int)[]byte{
 out:=make([]byte,w*h*2)
 for y:=0;y<h;y++{for x:=0;x<w;x++{i:=(y*320/h)*375+x*375/w;dst:=2*(y*w+x);if len(b)==rgbaBytes{src:=4*i;binary.LittleEndian.PutUint16(out[dst:],uint16(b[src]>>3)<<11|uint16(b[src+1]>>2)<<5|uint16(b[src+2]>>3))}else if len(b)==imageBytes{copy(out[dst:dst+2],b[2*i:2*i+2])}}}
 return out
}
func (s *store) getImage(ctx context.Context,p pack,v wallImage,large bool)([]byte,error){
 if v.Owner!=nil{p=*v.Owner}
 if installed(s.dir,p){
  raw,e:=regularBytes(filepath.Join(s.dir,key(p),v.File),packImageBytes(p));if e!=nil{return nil,e};if large{return raw,nil}
  path:=filepath.Join(s.cache,key(p)+"-"+v.ID+"-local.rgb565");if b,e:=regularBytes(path,thumbBytes);e==nil{return b,nil}
  b:=resizeRaw(raw,94,80);_ = atomicFile(path,b);return b,nil
 }
 n:=thumbBytes;name:=v.Thumbnail;if large{n=detailBytes;name=v.Preview}
 path:=filepath.Join(s.cache,key(p)+"-"+name);if b,e:=regularBytes(path,n);e==nil{return b,nil}
 var b strings.Builder
 count,e:=fetch(ctx,s.c,rawBase+"previews/"+p.ID+"/"+p.Version+"/"+name,&b,n,nil);if e!=nil{return nil,e};if count!=n{return nil,errors.New("Invalid preview")}
 data:=[]byte(b.String());if e=atomicFile(path,data);e!=nil{return nil,e};return data,nil
}
func (s *store) cacheImage(id string,b []byte){
 // At most six visible thumbnails plus two recent images. Full-size images
 // are bounded separately by the same eight-entry cache.
 for i,k:=range s.cacheOrder{if k==id{s.cacheOrder=append(s.cacheOrder[:i],s.cacheOrder[i+1:]...);break}}
 s.previews[id]=b;s.cacheOrder=append(s.cacheOrder,id)
 for len(s.cacheOrder)>8{delete(s.previews,s.cacheOrder[0]);s.cacheOrder=s.cacheOrder[1:]}
}
func (s *store) openGallery(p pack){
 s.gallery=&p;s.images=nil;s.imageIndex=0;s.full=false;s.galleryError=false;s.message="";s.confirm=false;s.failed=map[string]bool{}
 if isVirtual(p){s.images=s.allImages(p.ID=="@favorites");return}
 if installed(s.dir,p){s.images=localImages(s.dir,p);return}
 s.requestGallery()
}
func (s *store) clampImage(){if s.imageIndex>=len(s.images){s.imageIndex=len(s.images)-1};if s.imageIndex<0{s.imageIndex=0}}
func (s *store) requestGallery(){
 if s.gallery==nil||s.busy!=""||s.confirm{return};p:=*s.gallery
 if len(s.images)==0{
  if !isVirtual(p)&&!s.galleryError&&!installed(s.dir,p){s.start("MANIFEST",func(ctx context.Context)result{v,e:=s.getManifest(ctx,p);return result{id:key(p),images:v,err:e}})}
  return
 }
 start,end:=s.imageIndex/6*6,s.imageIndex/6*6+6
 if s.full{start,end=s.imageIndex,s.imageIndex+1}
 for i:=start;i<end&&i<len(s.images);i++{v:=s.images[i];large:=s.full;id:=imageKey(p,v,large)
  if s.previews[id]!=nil||s.failed[id]{continue}
  s.start("IMAGE",func(ctx context.Context)result{b,e:=s.getImage(ctx,p,v,large);return result{id:id,thumb:b,err:e}});return
 }
}
func (s *store) closeGallery(){
 if s.cancel!=nil&&(s.busy=="IMAGE"||s.busy=="MANIFEST"){s.cancel()}
 s.galleryPending=false;s.gallery=nil;s.images=nil;s.full=false;s.confirm=false;s.message="";s.clamp()
}
func (s *store) moveImage(n int){
 if len(s.images)==0{return}
 if s.full{s.imageIndex=(s.imageIndex+n%len(s.images)+len(s.images))%len(s.images);s.reveal=time.Now().Add(2*time.Second)}else{s.imageIndex+=n;s.clampImage()}
}
func (s *store) galleryAction(){
 if s.gallery!=nil&&s.gallery.ID=="@lockscreen"{s.toggleLockscreen();return}
 if s.gallery!=nil&&(isVirtual(*s.gallery)||s.full&&installed(s.dir,*s.gallery)){s.toggleFavorite();return}
 if s.busy=="IMAGE"||s.busy=="MANIFEST"{s.galleryPending=true;s.cancel();return}
 if s.busy!=""{return}
 if s.galleryError&&len(s.images)==0{s.galleryError=false;s.failed=map[string]bool{};s.message=""}
 s.activate(*s.gallery)
}
func (s *store) handleGallery(e event,w *wheelMotion)bool{
 if s.confirm{
  if s.prompted(e,w){
   p:=*s.gallery
   if installed(s.dir,p){if err:=os.RemoveAll(filepath.Join(s.dir,key(p)));err!=nil{s.message="Can't be removed";return false}}
   s.local=localPacks(s.dir);s.closeGallery();s.message="Pack removed"
  };return false
 }
 if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{
  if s.busy=="DOWNLOADING"{s.cancel();return false}
  if s.full{s.full=false;s.reveal=time.Time{};return false}
  lock:=s.gallery.ID=="@lockscreen";s.closeGallery();if lock{s.backHome()};return false
 }
 if e.kind=='w'{s.moveImage(w.eventSteps(e))}
 if e.kind=='k'&&e.act=='u'{switch e.code{
 case keyPrev:s.moveImage(-1)
 case keyNext:s.moveImage(1)
 case keyCentre:if len(s.images)>0{if s.full{s.reveal=time.Now().Add(2*time.Second)}else{s.full=true;s.reveal=time.Now().Add(2*time.Second)}}else{s.galleryAction()}
 case keyPlay:s.galleryAction()
 }}
 if e.kind=='t'&&e.act=='d'{s.touchX=e.x;s.touchY=e.y;s.touchDown=true}
 if e.kind=='t'&&e.act=='u'&&s.touchDown{
  s.touchDown=false;dx:=e.x-s.touchX;dy:=e.y-s.touchY
  if s.full{if dx>45{s.moveImage(-1)}else if dx< -45{s.moveImage(1)}else if e.y>=264&&e.x>=270&&s.localImage(){if s.gallery.ID=="@lockscreen"{s.toggleLockscreen()}else{s.toggleFavorite()}}else{s.reveal=time.Now().Add(2*time.Second)};return false}
  if dy>50{s.moveImage(-6);return false};if dy< -50{s.moveImage(6);return false}
  if e.y>=actionTop(){s.galleryAction();return false}
  if e.y>=gridTop()&&e.y<gridTop()+2*tileH&&e.x>=gridX&&e.x<gridX+3*tileW{
   col:=(e.x-gridX)/tileW;row:=(e.y-gridTop())/tileH;i:=s.imageIndex/6*6+row*3+col
   if i<len(s.images){s.imageIndex=i;s.full=true;s.reveal=time.Now().Add(2*time.Second)}
  }
 };return false
}
func drawRaw(im *image.RGBA,x,y,w,h int,b []byte,sw,sh int){
 if len(b)!=sw*sh*2{return}
 for j:=0;j<h;j++{for i:=0;i<w;i++{v:=binary.LittleEndian.Uint16(b[2*((j*sh/h)*sw+i*sw/w):]);im.SetRGBA(x+i,y+j,color.RGBA{uint8(uint32(v>>11)*255/31),uint8(uint32(v>>5&63)*255/63),uint8(uint32(v&31)*255/31),255})}}
}
const(gridX=12;tileW=117;tileH=102)
func gridTop()int{return barHeight()+26}
func actionTop()int{return gridTop()+2*tileH+4}
func (s *store) drawFull(im *image.RGBA,p pack){
 v:=s.images[s.imageIndex];b:=s.previews[imageKey(p,v,true)];rect(im,0,0,viewW,viewH,color.RGBA{A:255})
 switch len(b){case rgbaBytes:drawRGBA(im,b);case imageBytes:drawRaw(im,0,0,viewW,viewH,b,viewW,viewH);case detailBytes:drawRaw(im,0,0,viewW,viewH,b,188,160);default:preview(im,140,115,s.previews[imageKey(p,v,false)])}
 switch{
 case s.busy=="DOWNLOADING":caption(im,s.downloading(),283)
 case len(b)==0&&s.failed[imageKey(p,v,true)]:caption(im,tr("Can't open this photo"),283)
 case len(b)==0:caption(im,tr("Loading…"),283)
 case !s.reveal.IsZero():
  caption(im,fmt.Sprintf("%d of %d  %s",s.imageIndex+1,len(s.images),v.Name),239)
  if s.localImage(){if p.ID=="@lockscreen"{drawLockMark(im,312,284,s.isLockscreen(p,v))}else{heart(im,312,284,10,white);if !s.isFavorite(v,p){heart(im,312,284,8,color.RGBA{A:255})}}}
 }
}
func (s *store) drawGallery(im *image.RGBA){
 p:=*s.gallery
 if s.full&&len(s.images)>0{s.drawFull(im,p);return}
 title:=p.Title;if isVirtual(p){title=tr(title)};titleBar(im,title)
 info:=s.galleryInfo(p);if p.ID=="@lockscreen"{info=s.lockscreenInfo()};if s.message!=""{info=tr(s.message)};sans14.text(im,viewW/2,barHeight(),300,26,alignCentre,info,ui.quiet)
 start:=s.imageIndex/6*6
 for i:=start;i<start+6&&i<len(s.images);i++{
  v:=s.images[i];x:=gridX+((i-start)%3)*tileW;y:=gridTop()+((i-start)/3)*tileH;ink:=ui.ink
  if i==s.imageIndex{ink=ui.pickInk;r:=0;if ui.rounded{r=6};box(im,x+2,y,tileW-4,tileH-2,r,ui.pick)}
  preview(im,x+12,y+4,s.previews[imageKey(p,v,false)]);sans14.text(im,x+tileW/2,y+83,tileW-12,18,alignCentre,v.Name,ink);if p.ID=="@lockscreen"{drawLockMark(im,x+94,y+16,s.isLockscreen(p,v))}else if s.isFavorite(v,p){box(im,x+84,y+6,20,20,10,color.RGBA{A:255});heart(im,x+94,y+17,7,white)}
 }
 if len(s.images)==0{msg:="Loading…";if s.galleryError{msg="No previews"};if installed(s.dir,p)||isVirtual(p){msg="No wallpapers yet"};rowFace().text(im,viewW/2,gridTop(),300,2*tileH,alignCentre,tr(msg),ui.quiet)}
 action:="Download Pack";if s.hasOlder(p)&&!installed(s.dir,p){action="Update Pack"};if installed(s.dir,p){action="Remove Pack"}
 if isVirtual(p){action="Add to Favourites";if len(s.images)>0&&s.isFavorite(s.images[s.imageIndex],p){action="Remove from Favourites"}}
 if p.ID=="@lockscreen"{action="Add to Lock Screen";if len(s.images)>0&&s.isLockscreen(p,s.images[s.imageIndex]){action="Remove from Lock Screen"}}
 part:=0;w:=300;action=tr(action);if s.busy=="DOWNLOADING"{part=w*int(s.progress.Load())/100;action=s.downloading()}
 if len(s.images)>0||!isVirtual(p){pill(im,(viewW-w)/2,actionTop(),w,36,part,s.busy!="DOWNLOADING",action)}
 if s.confirm{prompt(im,tr("Remove Pack?"),tr("Remove"),s.confirmRow)}
}

func drawRGBA(im *image.RGBA,b []byte){if len(b)!=rgbaBytes{return};for i:=0;i<len(b);i+=4{im.Pix[i]=b[i];im.Pix[i+1]=b[i+1];im.Pix[i+2]=b[i+2];im.Pix[i+3]=255}}

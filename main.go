package main

import (
 "context"
 "encoding/binary"
 "fmt"
 "image"
 "image/color"
 "image/draw"
 "log"
 "net/http"
 "os"
 "os/signal"
 "path/filepath"
 "strings"
 "sync/atomic"
 "syscall"
 "time"
)

var ink=color.RGBA{225,232,240,255}
var muted=color.RGBA{147,163,185,255}
var accent=color.RGBA{119,203,218,255}
var bg=color.RGBA{13,20,31,255}
var panel=color.RGBA{26,37,51,255}
var selected=color.RGBA{40,60,77,255}
var glyphs=map[rune][7]byte{
 'A':{14,17,17,31,17,17,17},'B':{30,17,17,30,17,17,30},'C':{14,17,16,16,16,17,14},'D':{30,17,17,17,17,17,30},
 'E':{31,16,16,30,16,16,31},'F':{31,16,16,30,16,16,16},'G':{14,17,16,23,17,17,15},'H':{17,17,17,31,17,17,17},
 'I':{14,4,4,4,4,4,14},'J':{7,2,2,2,18,18,12},'K':{17,18,20,24,20,18,17},'L':{16,16,16,16,16,16,31},
 'M':{17,27,21,21,17,17,17},'N':{17,25,21,19,17,17,17},'O':{14,17,17,17,17,17,14},'P':{30,17,17,30,16,16,16},
 'Q':{14,17,17,17,21,18,13},'R':{30,17,17,30,20,18,17},'S':{15,16,16,14,1,1,30},'T':{31,4,4,4,4,4,4},
 'U':{17,17,17,17,17,17,14},'V':{17,17,17,17,17,10,4},'W':{17,17,17,21,21,21,10},'X':{17,17,10,4,10,17,17},
 'Y':{17,17,10,4,4,4,4},'Z':{31,1,2,4,8,16,31},
 '0':{14,17,19,21,25,17,14},'1':{4,12,4,4,4,4,14},'2':{14,17,1,2,4,8,31},'3':{30,1,1,14,1,1,30},
 '4':{2,6,10,18,31,2,2},'5':{31,16,16,30,1,1,30},'6':{14,16,16,30,17,17,14},'7':{31,1,2,4,8,8,8},
 '8':{14,17,17,14,17,17,14},'9':{14,17,17,15,1,1,14},
 '.':{0,0,0,0,0,12,12},'-':{0,0,0,31,0,0,0},':':{0,4,4,0,4,4,0},'/':{1,2,2,4,8,8,16},
 '%':{17,2,4,8,17,0,0},'?':{14,17,1,6,4,0,4},'!':{4,4,4,4,4,0,4},
}
func rect(im *image.RGBA,x,y,w,h int,c color.RGBA){draw.Draw(im,image.Rect(x,y,x+w,y+h),&image.Uniform{C:c},image.Point{},draw.Src)}
func label(im *image.RGBA,x,y,z,limit int,s string,c color.RGBA){rawLabel(im,x,y,z,limit,tr(s),c)}
func rawLabel(im *image.RGBA,x,y,z,limit int,s string,c color.RGBA){
 if drawLocalized(im,x,y,z,limit,s,c){return}
 for _,ch:=range strings.ToUpper(s){
  if x+5*z>limit{return}
  if ch!=' '{g,ok:=glyphs[ch];if !ok{g=glyphs['?']}
   for j,b:=range g{for i:=0;i<5;i++{if b&(1<<uint(4-i))!=0{rect(im,x+i*z,y+j*z,z,z,c)}}}
  };x+=6*z
 }
}
func preview(im *image.RGBA,x,y int,b []byte){
 if len(b)!=thumbBytes {rect(im,x,y,94,80,bg);label(im,x+10,y+35,1,x+90,"NO PREVIEW",muted);return}
 for j:=0;j<80;j++{for i:=0;i<94;i++{v:=binary.LittleEndian.Uint16(b[(j*94+i)*2:]);im.SetRGBA(x+i,y+j,color.RGBA{uint8(uint32(v>>11)*255/31),uint8(uint32(v>>5&63)*255/63),uint8(uint32(v&31)*255/31),255})}}
}
type result struct { kind string; packs []pack; thumb []byte; id string; err error; images []wallImage }
type store struct {
 root,dir,cache string; c *http.Client; packs []pack
 index,tab int; message string; busy string; cancel context.CancelFunc
 local []pack; pending *pack
 progress atomic.Int32; results chan result
 previews map[string][]byte; failed map[string]bool
 confirm bool
 settings bool; settingsRow int; storage storageInfo; updateFrom *pack
 favorites map[string]bool
 gallery *pack; images []wallImage; imageIndex int; full bool; reveal time.Time; galleryError bool; galleryPending bool; touchX,touchY int; touchDown bool; cacheOrder []string
}
func key(p pack)string{return p.ID+"-"+p.Version}
func (s *store) rows()[]pack{if s.tab==0{return s.packs};if s.tab==2{return s.updates()};return append([]pack{{ID:"@all",Title:"All Wallpapers"},{ID:"@favorites",Title:"Favorites"}},s.local...)}
func (s *store) clamp(){n:=len(s.rows());if s.index>=n{s.index=n-1};if s.index<0{s.index=0}}
func (s *store) start(kind string, fn func(context.Context)result){
 if s.busy!=""{return}
 ctx,cancel:=context.WithCancel(context.Background());s.cancel=cancel;s.busy=kind;s.progress.Store(0)
 go func(){r:=fn(ctx);r.kind=kind;s.results<-r}()
}
func (s *store) refresh(){
 s.failed=map[string]bool{}
 s.start("CHECKING",func(ctx context.Context)result{p,e:=refresh(ctx,s.c,s.cache);return result{packs:p,err:e}})
}
func (s *store) requestThumb(){
 if s.busy!=""||s.confirm||s.settings{return}
 if s.gallery!=nil{s.requestGallery();return}
 rows:=s.rows();start:=s.index/2*2
 for i:=start;i<len(rows)&&i<start+2;i++{p:=rows[i];if isVirtual(p){continue};id:=key(p);if s.previews[id]!=nil||s.failed[id]{continue}
  s.start("PREVIEW",func(ctx context.Context)result{b,e:=thumbnail(ctx,s.c,s.cache,p);return result{id:id,thumb:b,err:e}});return
 }
}
func (s *store) selectPack(){
 rows:=s.rows();if s.index>=len(rows){return}
 p:=rows[s.index]
 if s.busy=="PREVIEW"{s.pending=&p;s.cancel();return}
 if s.busy!=""{return}
 s.openGallery(p)
}
func (s *store) activate(p pack){
 if installed(s.dir,p){s.confirm=true;s.message="REMOVE THIS PACK?";return}
 s.start("DOWNLOADING",func(ctx context.Context)result{e:=install(ctx,s.c,s.dir,p,func(n int){s.progress.Store(int32(n))});if e==nil{e=retireVersions(s.dir,p)};return result{err:e}})
}
func (s *store) removeSelected(){
 rows:=s.rows();if s.index>=len(rows){return};p:=rows[s.index]
 if installed(s.dir,p){if e:=os.RemoveAll(filepath.Join(s.dir,key(p)));e!=nil{s.message="REMOVE FAILED"}else{s.message="PACK REMOVED"}}
 s.confirm=false;s.local=localPacks(s.dir);s.clamp()
}
func (s *store) draw(im *image.RGBA){
 if s.settings{s.drawSettings(im);return};if s.gallery!=nil{s.drawGallery(im);return}
 rect(im,0,0,375,320,bg);header(im,"WALLPAPERS")
 label(im,290,20,1,365,"SETTINGS",accent)
 for i,name:=range []string{"BROWSE","MY WALLPAPERS","UPDATES"}{x:=12+i*118;c:=panel;if s.tab==i{c=selected};rect(im,x,45,115,24,c);label(im,x+8,53,1,x+113,name,ink);if s.tab==i{rect(im,x,67,115,2,accent)}}
 rows:=s.rows();start:=s.index/2*2
 if len(rows)==0{empty:="NO WALLPAPER PACKS";if s.tab==2{empty="ALL PACKS UP TO DATE"};label(im,23,102,1,352,empty,ink);label(im,23,121,1,352,"PLAY TO REFRESH CATALOG",muted)}
 for i:=start;i<len(rows)&&i<start+2;i++{p:=rows[i];y:=78+(i-start)*91;c:=panel;if i==s.index{c=selected};rect(im,18,y,339,86,c)
  if i==s.index{outline(im,18,y,339,86,accent)}
  if isVirtual(p){label(im,32,y+36,2,119,"ALL",accent);if p.ID=="@favorites"{rect(im,25,y+3,94,80,panel);label(im,32,y+36,2,119,"FAV",accent)}}else{preview(im,25,y+3,s.previews[key(p)])}
  if isVirtual(p){label(im,130,y+9,2,353,p.Title,ink)}else{rawLabel(im,130,y+9,2,353,p.Title,ink)}
  count:=p.Count;if isVirtual(p){count=len(s.allImages(p.ID=="@favorites"))};label(im,130,y+32,1,353,fmt.Sprintf("%d %s",count,tr("WALLPAPERS")),muted)
  action:="VIEW PACK";if installed(s.dir,p){action="INSTALLED"}else if s.hasOlder(p){action="UPDATE AVAILABLE"}
  if isVirtual(p){label(im,130,y+57,1,353,"OPEN GALLERY",accent)}else{label(im,130,y+57,1,353,fmt.Sprintf("%s  %.1f MB",tr(action),float64(p.Bytes)/1048576),accent)}
 }
 if s.confirm{rect(im,44,120,287,85,selected);label(im,58,134,1,315,"REMOVE THIS PACK?",ink);label(im,58,155,1,315,"CENTRE CONFIRM / RETURN CANCEL",muted)}
 msg:=s.message
 if s.busy=="DOWNLOADING"{msg=fmt.Sprintf("%s %d%%",tr("DOWNLOADING"),s.progress.Load());rect(im,18,267,339,3,panel);rect(im,18,267,339*int(s.progress.Load())/100,3,accent)}else if s.busy=="CHECKING"{msg="CHECKING CATALOG..."}
 label(im,18,278,1,357,msg,accent)
 label(im,18,303,1,357,"WHEEL BROWSE  CENTRE OPEN  RETURN BACK",muted)
}
func (s *store) handle(e event,w *wheelMotion)bool{
 if s.settings{return s.handleSettings(e,w)};if s.gallery!=nil{return s.handleGallery(e,w)}
 if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{
  if s.confirm{s.confirm=false;s.message="";return false};if s.busy=="PREVIEW"{s.pending=nil;s.cancel();return true};if s.busy!=""{s.cancel();s.message="CANCELLING";return false};return true
 }
 if s.confirm{if e.kind=='k'&&e.act=='u'&&e.code==keyCentre{s.removeSelected()};return false}
 if e.kind=='w'{s.index+=w.steps(e.code,time.Now());s.clamp()}
 if e.kind=='k'&&e.act=='u'{switch e.code{
 case keyCentre:s.selectPack()
 case keyPlay:if s.busy=="PREVIEW"{s.cancel()}else{s.refresh()}
 case keyPrev:s.tab=(s.tab+2)%3;s.index=0;s.clamp()
 case keyNext:s.tab=(s.tab+1)%3;s.index=0;s.clamp()
 }}
 if e.kind=='t'&&e.act=='u'{switch{
 case e.y>=45&&e.y<70:s.tab=(e.x-12)/118;if s.tab<0{s.tab=0};if s.tab>2{s.tab=2};s.index=0;s.clamp()
 case e.y<40&&e.x>=260:s.openSettings()
 case e.y>=78&&e.y<260:
  i:=s.index/2*2+(e.y-78)/91;if i<len(s.rows()){if i==s.index{s.selectPack()}else{s.index=i}}
 }}
 return false
}
func main(){
 applyTheme(os.Getenv("Q2_POPUP"))
 initLanguage("/mnt/data/config.ini")
 root:=os.Getenv("Q2_CARD");if root==""{root="/mnt/mmc"}
 dir,cache,e:=storeDirs(root);if e!=nil{log.Fatal(e)}
 scr,e:=openFramebuffer("/dev/fb0");if e!=nil{log.Fatal(e)};defer scr.close()
 in,e:=listenInput("/tmp/q2-wallpapers.input.sock");if e!=nil{log.Fatal(e)};defer in.close()
 s:=&store{root:root,dir:dir,cache:cache,c:client(),packs:cached(cache),local:localPacks(dir),results:make(chan result,1),previews:map[string][]byte{},failed:map[string]bool{}}
 sig:=make(chan os.Signal,1);signal.Notify(sig,syscall.SIGTERM,syscall.SIGINT);defer signal.Stop(sig)
 w:=wheelMotion{units:wheelUnits("/mnt/data/config.ini")}
 im:=image.NewRGBA(image.Rect(0,0,375,320))
 timer:=time.NewTicker(150*time.Millisecond);defer timer.Stop()
 s.favorites=loadFavorites(s.dir);s.refresh();dirty:=true
 for {
  if dirty{s.draw(im);if e:=scr.present(im);e!=nil{log.Print(e);return};dirty=false}
  select{
  case <-sig:if s.cancel!=nil{s.cancel();select{case <-s.results:case <-time.After(750*time.Millisecond):}};return
  case e:=<-in.errs:log.Print(e);if s.cancel!=nil{s.cancel()};return
  case e:=<-in.events:if s.handle(e,&w){return};dirty=true
  case r:=<-s.results:
   s.busy="";if s.cancel!=nil{s.cancel();s.cancel=nil}
   switch r.kind{
   case "CHECKING":if r.err!=nil{s.message="OFFLINE - PLAY TO RETRY"}else{s.packs=r.packs;s.clamp();s.message="CATALOG UPDATED"}
   case "PREVIEW","IMAGE":if r.err==nil{s.cacheImage(r.id,r.thumb)}else if r.err!=context.Canceled{s.failed[r.id]=true}
   case "MANIFEST":if s.gallery!=nil&&r.id==key(*s.gallery){if r.err==nil{s.images=r.images;s.galleryError=false;s.clampImage()}else{s.galleryError=true;s.message="PREVIEW UNAVAILABLE - PLAY TO RETRY"}}
   case "DOWNLOADING":s.local=localPacks(s.dir);if r.err!=nil{if r.err==context.Canceled{s.message="CANCELLED"}else{s.message="DOWNLOAD FAILED";log.Print(r.err)}}else{s.message="PACK INSTALLED";s.local=localPacks(s.dir);s.clamp();if s.gallery!=nil{s.images=localImages(s.dir,*s.gallery);s.clampImage();s.previews=map[string][]byte{};s.cacheOrder=nil;s.failed=map[string]bool{}}}
   };if s.galleryPending&&s.gallery!=nil{s.galleryPending=false;s.galleryAction()};if s.pending!=nil{p:=*s.pending;s.pending=nil;rows:=s.rows();if s.index<len(rows)&&key(rows[s.index])==key(p){s.openGallery(p)}};dirty=true
  case <-timer.C:if s.busy=="DOWNLOADING"{dirty=true};if s.full&&!s.reveal.IsZero()&&time.Now().After(s.reveal){s.reveal=time.Time{};dirty=true};s.requestThumb()
  }
 }
}

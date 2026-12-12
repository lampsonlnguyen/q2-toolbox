package main

import (
 "context"
 "errors"
 "fmt"
 "image"
 "image/gif"
 "log"
 "net/http"
 "os"
 "os/signal"
 "strings"
 "sync/atomic"
 "syscall"
 "time"
)

// preview draws a thumbnail; a grey tile until there is one, as Photos has it.
func preview(im *image.RGBA,x,y int,b []byte){
 if len(b)!=thumbBytes {rect(im,x,y,94,80,ui.rest);return}
 drawRaw(im,x,y,94,80,b,94,80)
}
type result struct { kind string; packs []pack; thumb []byte; id string; err error; images []wallImage; boots []bootEntry; animation *gif.GIF }
type store struct {
 applyRequested bool
 customDirty bool
 menuPage menuID; menuStack []menuFrame; menuExitPrompt, migrationChecked, settingsFromMenu bool
 homeMessage string
 home bool; homeIndex int; custom customKind; customIndex int; customItems []string; customMessage string; customPreview *image.RGBA; fontCoverage string
 fontScale bool; fontScaleIndex int; fontScaleMessage string
 bootDigest string; bootEntries []bootEntry; bootIndex int; bootMessage string; bootPending bool
 bootAnimation *gif.GIF; bootCanvas,bootRestore *image.RGBA; bootFrame int; bootNext time.Time
 root,dir,cache string; c *http.Client; packs []pack
 index,tab int; message string; busy string; cancel context.CancelFunc
 local []pack; pending *pack
 progress atomic.Int32; results chan result
 previews map[string][]byte; failed map[string]bool
 confirm bool; confirmRow,pressed int
 settings bool; settingsRow int; storage storageInfo; updateFrom *pack
 favorites map[string]bool
 gallery *pack; images []wallImage; imageIndex int; full bool; reveal time.Time; galleryError bool; galleryPending bool; touchX,touchY int; touchDown bool; cacheOrder []string
}
func key(p pack)string{return p.ID+"-"+p.Version}
func (s *store) rows()[]pack{if s.tab==0{return s.packs};if s.tab==2{return s.updates()};return append([]pack{{ID:"@all",Title:"All Wallpapers"},{ID:"@favorites",Title:"Favourites"}},s.local...)}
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
 if s.home||s.fontScale||s.custom!=""||s.busy!=""||s.confirm||s.settings{return};if s.tab==3{s.requestBootThumb();return}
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
 if installed(s.dir,p){s.ask();return}
 s.start("DOWNLOADING",func(ctx context.Context)result{e:=install(ctx,s.c,s.dir,p,func(n int){s.progress.Store(int32(n))});if e==nil{e=retireVersions(s.dir,p)};return result{err:e}})
}
func (s *store) ask(){s.confirm,s.confirmRow,s.pressed=true,0,-1}
// prompted takes an event while a prompt is up; true when the act was chosen.
func (s *store) prompted(e event,w *wheelMotion)bool{
 switch{
 case e.kind=='w':s.confirmRow=min(max(s.confirmRow+w.eventSteps(e),0),1)
 case e.kind=='k'&&e.act=='u'&&e.code==keyReturn:s.confirm=false
 case e.kind=='k'&&e.act=='u'&&e.code==keyCentre:s.confirm=false;return s.confirmRow==1
 case e.kind=='t'&&e.act=='d':s.pressed=promptRow(e.x,e.y)
 case e.kind=='t'&&e.act=='u':if row:=promptRow(e.x,e.y);row>=0&&row==s.pressed{s.confirm=false;return row==1}
 }
 return false
}
var tabNames=[...]string{"Browse","My Wallpapers","Updates"}
const(rowHeight=96;tabsX=14;tabW=115)
func tabsHeight()int{return byTheme(48,44)}
func rowsTop()int{return barHeight()+tabsHeight()}
// drawTabs is Minimal's names, the open one dotted, or the flat switch of the other themes.
func (s *store) drawTabs(im *image.RGBA){
 y:=barHeight()+(tabsHeight()-32)/2
 if ui.theme!=themeMinimal{box(im,tabsX,y,3*tabW,32,16,ui.rest)}
 for i,name:=range tabNames{
  x:=tabsX+i*tabW;name=tr(name);c:=ui.ink
  switch{
  case ui.theme==themeMinimal&&i==s.tab:box(im,x+(tabW-tabFace().width(name))/2-10,y+14,5,5,2,ui.ink)
  case ui.theme==themeMinimal:c=ui.quiet
  case i==s.tab:box(im,x,y,tabW,32,16,ui.pick);c=ui.pickInk
  }
  tabFace().text(im,x+tabW/2,y,tabW-12,32,alignCentre,name,c)
 }
}
func (s *store) draw(im *image.RGBA){
 if s.home{s.drawHome(im);return};if s.fontScale{s.drawFontScale(im);return};if s.custom!=""{s.drawCustom(im);return};if s.settings{s.drawSettings(im);return};if s.gallery!=nil{s.drawGallery(im);return};if s.tab==3{s.drawBoot(im);return}
 titleBar(im,tr("Toolbox"));moreDots(im);s.drawTabs(im)
 rows:=s.rows();start:=s.index/2*2;foot:=rowsTop()+2*rowHeight
 if len(rows)==0{empty:="No wallpapers";if s.tab==2{empty="All packs are up to date"};rowFace().text(im,viewW/2,rowsTop(),300,2*rowHeight,alignCentre,tr(empty),ui.quiet)}
 for i:=start;i<len(rows)&&i<start+2;i++{
  p:=rows[i];y:=rowsTop()+(i-start)*rowHeight;ink,quiet:=ui.ink,ui.quiet
  if i==s.index{chosenRow(im,y,rowHeight);ink,quiet=ui.pickInk,ui.pickInk}
  title,info,state:=p.Title,s.galleryInfo(p),""
  switch{
  case isVirtual(p):title,info=tr(p.Title),countText(len(s.allImages(p.ID=="@favorites")));if p.ID=="@lockscreen"{info=s.lockscreenInfo()};drawCollection(im,28,y+8,p)
  case installed(s.dir,p):state=tr("Installed")
  case s.hasOlder(p):state=tr("Update")
  }
  if !isVirtual(p){preview(im,28,y+8,s.previews[key(p)])}
  nameFace().text(im,138,y+10,174,28,alignLeft,title,ink)
  sans14.text(im,138,y+40,174,20,alignLeft,info,quiet)
  sans14.text(im,138,y+62,174,20,alignLeft,state,quiet)
  chevron(im,y+rowHeight/2,i==s.index,ink)
 }
 msg:=tr(s.message)
 if s.busy=="DOWNLOADING"{msg=s.downloading()}else if s.busy=="CHECKING"{msg=tr("Checking…")}
 sans14.text(im,viewW/2,foot,300,42,alignCentre,msg,ui.quiet)
}
func (s *store) downloading()string{return fmt.Sprintf("%s %d%%",tr("Downloading"),s.progress.Load())}
func countText(n int)string{if n==1{return "1 "+tr("wallpaper")};return fmt.Sprintf("%d %s",n,tr("wallpapers"))}
// drawCollection is the tile of My Wallpapers' own two rows: all of them, or a heart.
func drawCollection(im *image.RGBA,x,y int,p pack){
 rect(im,x,y,94,80,ui.rest)
 if p.ID=="@favorites"{heart(im,x+47,y+40,18,ui.ink);return}
 if p.ID=="@lockscreen"{box(im,x+24,y+16,46,48,6,ui.ink);box(im,x+28,y+20,38,32,2,ui.rest);rect(im,x+40,y+56,14,3,ui.rest);return}
 for i:=0;i<4;i++{rect(im,x+30+i%2*18,y+24+i/2*17,15,14,ui.ink)}
}
func (s *store) handle(e event,w *wheelMotion)bool{
 if s.home{return s.handleHome(e,w)};if s.fontScale{return s.handleFontScale(e,w)};if s.custom!=""{return s.handleCustom(e,w)};if s.settings{return s.handleSettings(e,w)};if s.gallery!=nil{return s.handleGallery(e,w)};if s.tab==3{return s.handleBoot(e,w)}
 if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{
  if s.busy!=""&&s.busy!="PREVIEW"{s.cancel();s.message="Cancelling…";return false};s.backHome();return false
 }
 if e.kind=='w'{s.index+=w.eventSteps(e);s.clamp()}
 if e.kind=='k'&&e.act=='u'{switch e.code{
 case keyCentre:s.selectPack()
 case keyPlay:if s.busy=="PREVIEW"{s.cancel()}else{s.refresh()}
 case keyPrev:s.changeTab((s.tab+2)%3)
 case keyNext:s.changeTab((s.tab+1)%3)
 }}
 if e.kind=='t'&&e.act=='u'{switch{
 case e.y<barHeight()+6&&e.x>=260:s.openSettings()
 case e.y>=barHeight()&&e.y<rowsTop():
  s.changeTab(min(max((e.x-tabsX)/tabW,0),2))
 case e.y>=rowsTop()&&e.y<rowsTop()+2*rowHeight:
  i:=s.index/2*2+(e.y-rowsTop())/rowHeight;if i<len(s.rows()){if i==s.index{s.selectPack()}else{s.index=i}}
 }}
 return false
}
func main(){os.Exit(runToolbox())}
func runToolbox() (exitCode int){
 if len(os.Args)==2&&os.Args[1]=="--apply-customizations"{return applyWithScreen("/mnt/mmc")}
 hosted:=os.Getenv("Q2_CARD")!=""
 root:=os.Getenv("Q2_CARD");if root==""{root="/mnt/mmc"}
 // Power > Boot to: Toolbox runs before Q2 Pod has ever started (no /tmp/q2-bt):
 // reapply the saved choices and go on to Q2 Pod, as Customizer does.
 if !hosted{if _,e:=os.Stat("/tmp/q2-bt");os.IsNotExist(e){return applyWithScreen(root)}}
 // A failed apply must not carry a GIF into a later one.
 if !hosted{_ = os.Remove(bootRequest)}
 inTakeover=!hosted&&os.Geteuid()==0
 ui=readLook(configFile,cardFile,os.Getenv("Q2_POPUP"),time.Now())
 initLanguage(configFile)
 dir,cache,e:=storeDirs(root);if e!=nil{log.Fatal(e)}
 if e:=retireApplyHelper(root,"/mnt/data/boot-target");e!=nil{log.Print("apply helper: ",e)}
 scr,e:=openFramebuffer("/dev/fb0");if e!=nil{log.Fatal(e)};defer scr.close()
 var in *input
 if !hosted{in,e=openEvdevInput();if e!=nil{log.Print(e)}}
 if in==nil{in,e=listenInput("/tmp/q2-toolbox.input.sock");if e!=nil{log.Fatal(e)}}
 defer in.close()
 wifi:=&takeoverWifi{started:make(chan struct{})};if inTakeover{wifi=startTakeoverWifi(configFile)};defer wifi.stop()
 s:=&store{home:true,customDirty:customPending(root),root:root,dir:dir,cache:cache,c:client(),packs:cached(cache),local:localPacks(dir),results:make(chan result,1),previews:map[string][]byte{},failed:map[string]bool{}}
 sig:=make(chan os.Signal,1);signal.Notify(sig,syscall.SIGTERM,syscall.SIGINT);defer signal.Stop(sig)
 w:=wheelMotion{units:wheelUnits(configFile)}
 im:=image.NewRGBA(image.Rect(0,0,375,320))
 timer:=time.NewTicker(150*time.Millisecond);defer timer.Stop()
 bootTimer:=time.NewTicker(25*time.Millisecond);defer bootTimer.Stop()
 s.favorites=loadFavorites(s.dir);dirty:=true
 var retDown time.Time
 for {
  if dirty{s.draw(im);if e:=scr.present(im);e!=nil{log.Print(e);return 0};dirty=false}
  select{
  case <-sig:if s.cancel!=nil{s.cancel();select{case <-s.results:case <-time.After(750*time.Millisecond):}};return 0
  case e:=<-in.errs:log.Print(e);if s.cancel!=nil{s.cancel()};return 0
  case e:=<-in.events:
   if e.kind=='k'||e.kind=='t'{w.reset()}
   // Return held 2 s leaves Toolbox from anywhere, applying nothing: Q2 Pod comes back.
   if e.kind=='k'&&e.code==keyReturn{if e.act=='d'{retDown=e.at}else{retDown=time.Time{}}}
   if e.kind=='w'{w.lastSteps=0}
   if s.handle(e,&w){return 0}
   if s.applyRequested {
    if s.cancel!=nil{s.cancel();select{case <-s.results:case <-time.After(750*time.Millisecond):}}
    // Q2 Pod is stopped and Toolbox is root: apply here, then leave for Q2 Pod.
    in.close();wifi.stop();scr.close();return applyWithScreen(root)
   }
   if e.kind!='w'||w.lastSteps!=0{dirty=true}
  case r:=<-s.results:
   s.busy="";if s.cancel!=nil{s.cancel();s.cancel=nil}
   switch r.kind{
   case "BOOTCAT":
    if r.err!=nil{s.bootMessage="Offline: saved GIFs"}else{
     seen:=map[string]bool{};for _,p:=range s.bootEntries{seen[strings.ToLower(p.file)]=true}
     for _,p:=range r.boots{if !seen[strings.ToLower(p.file)]{s.bootEntries=append(s.bootEntries,p)}}
     s.bootMessage="Centre: preview"
    }
   case "BOOTAPPLY":if r.err!=nil{s.bootMessage=r.err.Error()}else{s.bootMessage="Startup animation set."}
   case "BOOTGET":if r.err!=nil{s.bootMessage="Could not load GIF";log.Print(r.err)}else{s.bootMessage="";s.bootDigest=r.id;if !s.home&&!s.settings&&s.custom==""&&s.tab==3{s.beginBootPreview(r.animation)}}
   case "CHECKING":if r.err!=nil{s.message="Can't reach GitHub"}else{s.packs=r.packs;s.clamp();s.message="Catalog updated"}
   case "PREVIEW","IMAGE","BOOTPREVIEW":if r.err==nil{s.cacheImage(r.id,r.thumb)}else if !errors.Is(r.err,context.Canceled){s.failed[r.id]=true}
   case "MANIFEST":if s.gallery!=nil&&r.id==key(*s.gallery){if r.err==nil{s.images=r.images;s.galleryError=false;s.clampImage()}else{s.galleryError=true;s.message="Can't reach GitHub"}}
   case "DOWNLOADING":s.local=localPacks(s.dir);if r.err!=nil{if errors.Is(r.err,context.Canceled){s.message="Cancelled"}else{s.message="Download failed";log.Print(r.err)}}else{s.message="Pack installed";s.local=localPacks(s.dir);s.clamp();if s.gallery!=nil{s.images=localImages(s.dir,*s.gallery);s.clampImage();s.previews=map[string][]byte{};s.cacheOrder=nil;s.failed=map[string]bool{}}}
   };if !s.home&&s.custom==""&&s.tab==3&&s.bootPending{s.bootPending=false;s.getBoot()};if !s.home&&s.custom==""&&s.tab==3&&r.kind!="BOOTCAT"&&r.kind!="BOOTGET"&&len(s.bootEntries)==0&&s.bootMessage==""{s.refreshBoot()};if s.galleryPending&&s.gallery!=nil{s.galleryPending=false;s.galleryAction()};if !s.home&&s.custom==""&&s.pending!=nil{p:=*s.pending;s.pending=nil;rows:=s.rows();if s.index<len(rows)&&key(rows[s.index])==key(p){s.openGallery(p)}};dirty=true
  case <-bootTimer.C:if s.advanceBootPreview(time.Now()){dirty=true}
  case <-timer.C:if !retDown.IsZero()&&time.Since(retDown)>=2*time.Second{return 0};if s.busy=="DOWNLOADING"{dirty=true};if s.full&&!s.reveal.IsZero()&&time.Now().After(s.reveal){s.reveal=time.Time{};dirty=true};s.requestThumb()
  }
 }
}

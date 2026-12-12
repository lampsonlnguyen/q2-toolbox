package main

import (
 "fmt"
 "image"
 "image/draw"
 "os"
 "path/filepath"
 "strings"
)

// Menu identifiers are stable; positions are presentation only.
type menuID string
const (
 menuRoot menuID = "root"
 menuFonts menuID = "fonts"
 menuPlaying menuID = "playing"
 menuStartup menuID = "startup"
)
type menuEntry struct {
 id menuID
 label string
 child menuID
 kind customKind
 action string
 planned bool
}
type menuFrame struct { id menuID; index int }
var toolboxMenus=map[menuID][]menuEntry{
 menuRoot: {
  {id:"wallpapers",label:"Wallpapers",action:"wallpapers"},
  {id:"lockscreen",label:"Lock Screen",action:"lockscreen"},
  {id:menuFonts,label:"Fonts",child:menuFonts},
  {id:menuPlaying,label:"Now Playing",child:menuPlaying},
  {id:menuStartup,label:"Startup Screen",child:menuStartup},
 },
 menuFonts: {
  {id:"system-font",label:"System Font",kind:customFont},
  {id:"cjk-font",label:"CJK Font",kind:customCJK},
  {id:"font-size",label:"Font Size",action:"font-size"},
  {id:"theme-fonts",label:"Theme Fonts",action:"theme-fonts"},
 },
 menuPlaying: {
  {id:"background",label:"Background",kind:customBG},
  {id:"album-art",label:"Default Album Art",kind:customCover},
  {id:"dots",label:"Page Indicator Colors",kind:customDots},
 },
 menuStartup: {
  {id:"boot-logo",label:"Boot Logo",kind:customLogo},
  {id:"boot-animation",label:"Boot Animation",action:"boot"},
 },
}
func(s *store) menuRows()[]menuEntry {
 id:=s.menuPage;if id==""{id=menuRoot};return toolboxMenus[id]
}
func(s *store) menuTitle()string{
 switch s.menuPage{case menuFonts:return "Fonts";case menuPlaying:return "Now Playing";case menuStartup:return "Startup Screen"}
 return "Toolbox"
}
func(s *store) pushMenu(id menuID){
 s.menuStack=append(s.menuStack,menuFrame{s.menuPage,s.homeIndex})
 s.menuPage=id;s.homeIndex=0;s.homeMessage=""
}
func(s *store) popMenu()bool{
 n:=len(s.menuStack);if n==0{return false}
 frame:=s.menuStack[n-1];s.menuStack=s.menuStack[:n-1]
 s.menuPage,s.homeIndex=frame.id,frame.index;s.homeMessage=""
 return true
}
func(s *store) menuClamp(i int){s.homeIndex=min(max(i,0),max(0,len(s.menuRows())-1))}
const toolboxRow=38
func(s *store) drawHome(im *image.RGBA){
 st:=readCustomStatus(s.root);if s.menuExitPrompt{s.drawReview(im,st);return}
 // The pending marker decides whether anything is pending; the status says which.
 var ks []customKind;if s.customDirty||(!directApplyAvailable(s.root)&&customPending(s.root)){ks=pendingKinds(s.root,st)}
 titleBar(im,tr(s.menuTitle()))
 rows:=s.menuRows();s.menuClamp(s.homeIndex);start:=s.homeIndex/6*6
 for i:=start;i<len(rows)&&i<start+6;i++{
  row:=rows[i];y:=barHeight()+12+(i-start)*toolboxRow;ink,quiet:=ui.ink,ui.quiet
  if i==s.homeIndex{chosenRow(im,y,toolboxRow);ink,quiet=ui.pickInk,ui.pickInk}
  state,pending:=s.rowState(row,st);vw:=fitWidth(sans14,state,110);lw:=295;if state!=""{lw=312-rowX()-vw-24}
  rowFace().text(im,rowX(),y,lw,toolboxRow,alignLeft,tr(row.label),ink);sans14.text(im,312,y,110,toolboxRow,alignRight,state,quiet)
  if pending&&s.customDirty{pendingDot(im,312-vw-13,y+toolboxRow/2)}
  if !row.planned&&row.action!="apply"{chevron(im,y+toolboxRow/2,i==s.homeIndex,ink)}
 }
 scrollbar(im,barHeight()+14,6*toolboxRow-4,s.homeIndex,6,len(rows))
 n:=len(ks);msg:=s.homeMessage
 if msg==""{
  switch{case s.customDirty&&st.Phase=="failed":msg="Last apply failed · Back to retry";case n==1&&!directApplyAvailable(s.root):msg="1 change · run Apps > Apply Toolbox Changes";case n>1&&!directApplyAvailable(s.root):msg=fmt.Sprint(n," changes · run Apps > Apply Toolbox Changes");case n==1:msg="1 change to apply · Back to review";case n>1:msg=fmt.Sprint(n," changes to apply · Back to review");default:msg="Customize your Q2"}
  if len(rows)>0{row:=rows[s.homeIndex];if row.planned{msg="Not available yet"}else if row.kind!=""&&!customApplicable(row.kind){msg="Preview only; activation pending"}}
 }
 statusStrip(im,msg,n>0)
}
// entryState is a picker row's value, whether it is off stock, and whether an apply would change it.
func(s *store) entryState(r menuEntry,st customizationStatus)(v string,set,pending,ok bool){
 if r.action=="font-size"{id,e:=selectedFontScale(s.root);if e!=nil{return};return fontScaleLabel(id),id!="",id!=appliedAs(st)[fontSizeKey],true}
 if r.action=="theme-fonts"{tv,e:=themeFontsSetting(s.root);if e!=nil{return};return themeFontsLabel(tv),false,tv!=appliedAs(st)[themeFontsKey],true}
 if r.kind==""{return};n,e:=selected(s.root,r.kind);if e!=nil{return}
 return shortName(n),n!="",customApplicable(r.kind)&&n!=appliedAs(st)[r.kind],true
}
// rowState is what a row is set to, a submenu's from its rows, and whether an apply would change it.
func(s *store) rowState(r menuEntry,st customizationStatus)(string,bool){
 if r.child==""{v,_,p,_:=s.entryState(r,st);return v,p}
 any,set,v,pending:=false,0,"",false
 for _,c:=range toolboxMenus[r.child]{cv,cs,cp,ok:=s.entryState(c,st);if !ok{continue};any=true;if cp{pending=true};if cs{set,v=set+1,cv}}
 if !any{return "",false};switch set{case 0:return "Stock",pending;case 1:return v,pending};return fmt.Sprint(set," set"),pending
}
// pendingLabel is a change's title and value as the review and the apply screen list it.
func pendingLabel(root string,k customKind)(string,string){
 if k==fontSizeKey{id,_:=selectedFontScale(root);return tr("Font Size"),fontScaleLabel(id)}
 if k==themeFontsKey{v,_:=themeFontsSetting(root);return tr("Theme Fonts"),themeFontsLabel(v)}
 n,_:=selected(root,k);return tr(customTitle(k)),shortName(n)
}
// fitWidth is s's width as text draws it in w, cut short with an ellipsis.
func fitWidth(f *face,s string,w int)int{_,_,n:=f.shape(s,w);return n}
func shortName(n string)string{if n==""{return "Stock"};return strings.TrimSuffix(n,filepath.Ext(n))}
// reviewChoices is where the review page's two rows start, after its n changes.
func reviewChoices(n int)int{
 y:=barHeight()+32+min(n,3)*34;if n>3{y+=22};if n==0{y+=34};return y+14
}
// drawReview lists what an apply would change, then Keep Pending (first, as the prompt had it) and Apply.
func(s *store) drawReview(im *image.RGBA,st customizationStatus){
 titleBar(im,tr("Apply Changes"))
 sub:="Q2 Pod pauses, applies these, starts again";if !directApplyAvailable(s.root){sub="Then run Apps > Apply Toolbox Changes"}
 sans14.text(im,rowX(),barHeight()+6,viewW-rowX()-12,24,alignLeft,sub,ui.quiet)
 ks:=pendingKinds(s.root,st);y:=barHeight()+32
 if len(ks)==0{sans14.text(im,rowX(),y,300,34,alignLeft,"Same as the last apply",ui.quiet)}
 for i,k:=range ks{
  if i==3{sans14.text(im,rowX(),y,300,22,alignLeft,fmt.Sprint("and ",len(ks)-3," more"),ui.quiet);break}
  title,v:=pendingLabel(s.root,k)
  vw:=fitWidth(sans14,v,130);rowFace().text(im,rowX(),y,viewW-18-rowX()-vw-24,34,alignLeft,title,ui.ink)
  sans14.text(im,viewW-18,y,130,34,alignRight,v,ui.quiet);pendingDot(im,viewW-18-vw-13,y+17);y+=34
 }
 top:=reviewChoices(len(ks));rect(im,0,top-8,viewW,1,ui.rest)
 for i,label:=range reviewRows{
  ry,ink:=top+i*38,ui.ink;if i==s.confirmRow{chosenRow(im,ry,38);ink=ui.pickInk}
  rowFace().text(im,rowX(),ry,300,38,alignLeft,tr(label),ink)
 }
 statusStrip(im,"Don't Apply keeps your choices for later",false)
}
// reviewTouch is prompted's touch for the review page's rows.
func(s *store) reviewTouch(e event)bool{
 top:=reviewChoices(len(pendingKinds(s.root,readCustomStatus(s.root))));row:=-1;if e.y>=top&&e.y<top+76{row=(e.y-top)/38}
 if e.act=='d'{s.pressed=row;if row>=0{s.confirmRow=row}};if e.act=='u'&&row>=0&&row==s.pressed{s.confirm=false;return true};return false
}
func(s *store) openSection(){
 rows:=s.menuRows();if s.homeIndex<0||s.homeIndex>=len(rows){return}
 row:=rows[s.homeIndex];s.homeMessage=""
 if row.planned{s.homeMessage="Not available yet";return}
 if row.child!=""{s.pushMenu(row.child);return}
 s.home=false
 if row.kind!=""{s.openCustom(row.kind);return}
 switch row.action{
 case "font-size":s.openFontScale()
 case "theme-fonts":s.home=true;s.toggleThemeFonts()
 case "wallpapers":s.changeTab(0);if s.c!=nil{s.refresh()}
 case "lockscreen":s.changeTab(1);s.openGallery(pack{ID:"@lockscreen",Title:"Lock Screen Images"})
 case "boot":s.changeTab(3)
 default:s.home=true
 }
}
func(s *store) handleHome(e event,w *wheelMotion)bool{
 if s.menuExitPrompt {
  // Two choices: Apply (first) or Don't Apply, which leaves with the choices kept. Back stays.
  chosen:=false
  switch{
  case e.kind=='t':chosen=s.reviewTouch(e)
  case e.kind=='w':s.confirmRow=min(max(s.confirmRow+w.eventSteps(e),0),1)
  case e.kind=='k'&&e.act=='u'&&e.code==keyPrev:s.confirmRow=0
  case e.kind=='k'&&e.act=='u'&&e.code==keyNext:s.confirmRow=1
  case e.kind=='k'&&e.act=='u'&&e.code==keyCentre:chosen=true
  case e.kind=='k'&&e.act=='u'&&e.code==keyReturn:s.confirm,s.menuExitPrompt=false,false;return false
  }
  if !chosen{return false}
  s.confirm,s.menuExitPrompt=false,false
  if s.confirmRow==1{return true}
  return s.finishCustom()
 }
 if e.kind=='w'{s.menuClamp(s.homeIndex+w.eventSteps(e));s.homeMessage=""}
 if e.kind=='k'&&e.act=='u'{switch e.code{
 case keyReturn:if s.popMenu(){return false};if s.customDirty{s.ask();s.menuExitPrompt=true;return false};return true
 case keyPrev:s.menuClamp(s.homeIndex-1);s.homeMessage=""
 case keyNext:s.menuClamp(s.homeIndex+1);s.homeMessage=""
 case keyCentre:s.openSection()
 }}
 if e.kind=='t'&&e.act=='u'&&e.y>=barHeight()+12{
  i:=s.homeIndex/6*6+(e.y-barHeight()-12)/toolboxRow
  if e.y<barHeight()+12+6*toolboxRow&&i<len(s.menuRows()){if i==s.homeIndex{s.openSection()}else{s.homeIndex=i;s.homeMessage=""}}
 }
 return false
}
func(s *store) backHome(){
 s.home=true;s.custom="";s.fontScale=false;s.customPreview=nil;s.bootPending=false;s.pending=nil
 if s.busy!=""&&s.cancel!=nil{s.cancel()}
}
var fontScaleShort = [...]string{"XL", "L", "Default", "S", "XS"}

func(s *store) openFontScale(){
 s.fontScale=true;s.fontScaleIndex=2;s.fontScaleMessage="Centre: select   Back: menu"
 if id,e:=selectedFontScale(s.root);e==nil{for i,o:=range fontScaleOptions{if o.id==id{s.fontScaleIndex=i;break}}}
 s.loadFontScalePreview()
}
func(s *store) loadFontScalePreview(){
 s.customPreview=nil
 if s.fontScaleIndex<0||s.fontScaleIndex>=len(fontScaleOptions){return}
 path:=fontTarget;kind:=customFont;id:=fontScaleOptions[s.fontScaleIndex].id
 if n,e:=selected(s.root,customFont);e==nil&&n!=""{if p,err:=customAssetPath(s.root,customFont,n);err==nil{path=p}else{return}}
 if path==fontTarget{if p:=filepath.Join(customTmp,"original-font.ttf");func()bool{st,e:=os.Lstat(p);return e==nil&&st.Mode().IsRegular()}(){path=p}}
 mode:=fitRelative;if path!=fontTarget&&!strings.HasSuffix(path,"original-font.ttf"){mode=fitCap}
 if p,e:=makeFontFilePreview(kind,path,id,mode,stockCapRatio,ui.rest,ui.ink);e==nil{s.customPreview=p.image}
}
func(s *store) fontScaleMove(i int){i=min(max(i,0),len(fontScaleOptions)-1);if i!=s.fontScaleIndex{s.fontScaleIndex=i;s.loadFontScalePreview()}}
func(s *store) chooseFontScale(){
 if s.fontScaleIndex<0||s.fontScaleIndex>=len(fontScaleOptions){return}
 if e:=saveFontScale(s.root,fontScaleOptions[s.fontScaleIndex].id);e!=nil{s.fontScaleMessage=e.Error();return}
 s.customDirty=true;s.homeMessage="";s.fontScaleMessage="Saved. Back to apply."
 if e:=markCustomPending(s.root);e!=nil{s.fontScaleMessage="Saved; pending marker failed: "+e.Error()}
}
func drawFontPreviewCard(im *image.RGBA,y,h int,preview *image.RGBA,rightLabel string){
 box(im,14,y,347,h,10,ui.rest)
 sans14.text(im,24,y+4,120,20,alignLeft,"Preview",ui.quiet)
 sans14.text(im,351,y+4,200,20,alignRight,rightLabel,ui.quiet)
 rect(im,22,y+26,331,1,ui.line)
 if preview!=nil{
  x:=(viewW-preview.Bounds().Dx())/2;draw.Draw(im,image.Rect(x,y+29,x+preview.Bounds().Dx(),y+29+preview.Bounds().Dy()),preview,image.Point{},draw.Src)
 }else{
  sans14.text(im,viewW/2,y+44,310,36,alignCentre,"Font preview unavailable",ui.quiet)
 }
}
func(s *store) drawFontScale(im *image.RGBA){
 titleBar(im,tr("Font Size"))
 active,_:=selectedFontScale(s.root)
 cur:=fontScaleOptions[s.fontScaleIndex]
 title:=cur.label
 if active==cur.id{title="* "+title}
 nameFace().text(im,viewW/2,barHeight()+8,340,26,alignCentre,title,ui.ink)

 // Horizontal 5-option segmented pill bar (all 5 choices visible at once)
 barX,barY,barW,barH:=14,barHeight()+40,347,38
 box(im,barX,barY,barW,barH,10,ui.rest)
 segW:=barW/len(fontScaleOptions)
 for i,opt:=range fontScaleOptions{
  sx:=barX+i*segW
  sw:=segW;if i==len(fontScaleOptions)-1{sw=barX+barW-sx}
  ink:=ui.ink
  if i==s.fontScaleIndex{box(im,sx+2,barY+2,sw-4,barH-4,8,ui.pick);ink=ui.pickInk}
  lbl:=fontScaleShort[i]
  if active==opt.id&&i!=s.fontScaleIndex{box(im,sx+sw/2-2,barY+barH-6,4,4,2,ui.ink)}
  tabFace().text(im,sx+sw/2,barY,sw-4,barH,alignCentre,lbl,ink)
 }

 fontName:="Stock"
 if n,e:=selected(s.root,customFont);e==nil&&n!=""{fontName=n}
 drawFontPreviewCard(im,barY+barH+12,135,s.customPreview,fontName)
 sans14.text(im,viewW/2,254,345,28,alignCentre,s.fontScaleMessage,ui.quiet)
}
func(s *store) handleFontScale(e event,w *wheelMotion)bool{
 if e.kind=='w'{s.fontScaleMove(s.fontScaleIndex+w.eventSteps(e))}
 if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:s.backHome();case keyCentre:s.chooseFontScale();case keyPrev:s.fontScaleMove(s.fontScaleIndex-1);case keyNext:s.fontScaleMove(s.fontScaleIndex+1)}}
 barX,barY,barW,barH:=14,barHeight()+40,347,38
 if e.kind=='t'&&e.act=='u'&&e.x>=barX&&e.x<barX+barW&&e.y>=barY&&e.y<barY+barH{
  i:=(e.x-barX)/(barW/len(fontScaleOptions));if i>=len(fontScaleOptions){i=len(fontScaleOptions)-1}
  if i==s.fontScaleIndex{s.chooseFontScale()}else{s.fontScaleMove(i)}
 }
 return false
}
func(s *store) openCustom(k customKind){s.openCustomWithRescan(k,false)}
func(s *store) openCustomWithRescan(k customKind,rescan bool){
 s.custom=k;s.customIndex=0;s.customMessage="Centre: select; Back: menu"
 if !customApplicable(k){s.customMessage="Preview only; activation pending"}else if k==customLogo{s.customMessage="Apply; card mount syncs logo"}
 if rescan||!s.migrationChecked{
  s.migrationChecked=true
  if e:=migrateLegacyCustom(s.root,rescan);e!=nil{s.customMessage=e.Error()}
 }
 s.customItems=customItems(s.root,k)
 if n,e:=selected(s.root,k);e==nil{for i,v:=range s.customItems{if v==n{s.customIndex=i;break}}}
 s.loadCustomPreview()
}
func(s *store) loadCustomPreview(){
 s.customPreview=nil;s.fontCoverage="";if s.custom==customDots&&s.customIndex>=0&&s.customIndex<len(s.customItems){pack,e:=selected(s.root,customIcons);if e!=nil{s.customMessage=e.Error();return};p,e:=selectedDots(s.root,s.customItems[s.customIndex],pack);if e!=nil{s.customMessage=e.Error();return};s.customPreview=dotsPreview(p,ui.rest);if p==nil{s.customMessage="Firmware default colors"};return};if !previewKind(s.custom)||s.customIndex<1||s.customIndex>=len(s.customItems){return}
 if fontKind(s.custom){path,e:=customAssetPath(s.root,s.custom,s.customItems[s.customIndex]);if e!=nil{s.customMessage=e.Error();return};id,e:=selectedFontScale(s.root);if e!=nil{s.customMessage=e.Error();return};mode:=fitCap;if s.custom==customCJK{mode,id=fitEm,""};p,e:=makeFontFilePreview(s.custom,path,id,mode,stockCapRatio,ui.rest,ui.ink);if e!=nil{s.customMessage=e.Error();return};s.customPreview=p.image;s.fontCoverage=p.coverage;s.customMessage="Centre: select trusted font";return}
 b,e:=readCustomAsset(s.root,s.custom,s.customItems[s.customIndex]);if e!=nil{s.customMessage=e.Error();return}
 im,e:=backgroundImage(b);if e!=nil{s.customMessage=e.Error();return}
 if s.custom==customCover{s.customPreview=backgroundScale(im,98,98)}else{s.customPreview=backgroundScale(im,128,98)}
}
func(s *store) customMove(i int){i=min(max(i,0),len(s.customItems)-1);if i!=s.customIndex{s.customIndex=i;s.customMessage="Centre: select; Back: menu";if !customApplicable(s.custom){s.customMessage="Preview only; activation pending"};s.loadCustomPreview()}}
var reviewRows=[]string{"Apply","Don't Apply"}
func(s *store) toggleThemeFonts(){
 v,e:=themeFontsSetting(s.root);if e!=nil{s.homeMessage=e.Error();return}
 if e=saveThemeFonts(s.root,v=="off");e!=nil{s.homeMessage=e.Error();return}
 s.customDirty=true;s.homeMessage="Theme Fonts "+themeFontsLabel(map[bool]string{true:"",false:"off"}[v=="off"])
 if n,e:=selected(s.root,customFont);e==nil&&n!=""&&v=="off"{if b,e:=readCustomAsset(s.root,customFont,n);e==nil{if why:=themeFontsUsable(b);why!=""{s.homeMessage=why}}}
 if e:=markCustomPending(s.root);e!=nil{s.homeMessage="Saved; pending marker failed: "+e.Error()}
}
func directApplyAvailable(root string)bool{
 b,e:=os.ReadFile(addonCapsPath);if e!=nil||!supportsHandover(b){return false}
 dir:=filepath.Join(root,applyHelperDir)
 manifest,e:=os.ReadFile(filepath.Join(dir,"q2app"));if e!=nil||string(manifest)!=hiddenApplyHelperQ2app{return false}
 st,e:=os.Lstat(filepath.Join(dir,"q2-toolbox-apply"));return e==nil&&st.Mode().IsRegular()
}
func(s *store) chooseCustom(){
 if s.customIndex<0||s.customIndex>=len(s.customItems){return}
 if e:=saveSelection(s.root,s.custom,s.customItems[s.customIndex]);e!=nil{s.customMessage=e.Error();return}
 if !customApplicable(s.custom){s.customMessage="Prepared; activation pending";return}
 s.customDirty=true;s.homeMessage="";s.customMessage="Saved. Back to apply.";if s.custom==customLogo{s.customMessage="Apply, then remount card and reboot"}
 if e:=markCustomPending(s.root);e!=nil{s.customMessage="Saved; pending marker failed: "+e.Error()}
}
func(s *store) drawCustom(im *image.RGBA){
 titleBar(im,tr(customTitle(s.custom)))
 active,_:=selected(s.root,s.custom);top:=barHeight()+12;start:=s.customIndex/5*5
 for i:=start;i<len(s.customItems)&&i<start+5;i++{y:=top+(i-start)*42;ink:=ui.ink;label:=s.customItems[i];if label==""{label="Stock"};if active==s.customItems[i]{label="* "+label};if i==s.customIndex{chosenRow(im,y,42);ink=ui.pickInk};width:=310;if previewKind(s.custom){width=180};rowFace().text(im,rowX(),y,width,42,alignLeft,label,ink)}
 scrollbar(im,top+2,5*42-4,s.customIndex,5,len(s.customItems))
 if previewKind(s.custom){rect(im,230,top+15,128,98,ui.rest);if s.customPreview!=nil{draw.Draw(im,image.Rect(230,top+15,230+s.customPreview.Bounds().Dx(),top+15+s.customPreview.Bounds().Dy()),s.customPreview,image.Point{},draw.Src)};sans14.text(im,294,top+116,138,24,alignCentre,"Live preview",ui.quiet);if fontKind(s.custom)&&s.fontCoverage!=""{sans14.text(im,294,top+142,144,24,alignCentre,s.fontCoverage,ui.quiet)};if s.custom==customBG{sans14.text(im,294,top+142,138,24,alignCentre,"All themes",ui.quiet)}}
 sans14.text(im,viewW/2,top+212,345,34,alignCentre,s.customMessage,ui.quiet);sans14.text(im,viewW/2,top+246,345,22,alignCentre,"Play: rescan   Back: menu",ui.quiet)
}
func(s *store) handleCustom(e event,w *wheelMotion)bool{
 if e.kind=='w'{s.customMove(s.customIndex+w.eventSteps(e))}
 if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:s.backHome();case keyCentre:s.chooseCustom();case keyPrev:s.customMove(s.customIndex-1);case keyNext:s.customMove(s.customIndex+1);case keyPlay:s.openCustomWithRescan(s.custom,true)}}
 if e.kind=='t'&&e.act=='u'&&e.y>=barHeight()+12&&e.y<barHeight()+222&&(!previewKind(s.custom)||e.x<220){i:=s.customIndex/5*5+(e.y-barHeight()-12)/42;if i<len(s.customItems){if i==s.customIndex{s.chooseCustom()}else{s.customMove(i)}}};return false
}
// finishCustom applies from Toolbox: true when Toolbox should leave for the helper.
func(s *store) finishCustom()bool{
 if !s.customDirty{return true}
 if directApplyAvailable(s.root){
  if e:=requestHandover();e!=nil{s.homeMessage="Couldn't start apply: "+e.Error();return false}
  s.applyRequested=true;return true
 }
 // No handover: the choices are saved and pending; exit cleanly so the user can run the helper row.
 s.customDirty=false;s.homeMessage=applyUpdateMessage;return true
}

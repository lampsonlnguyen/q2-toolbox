package main

import (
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
 menuAppearance menuID = "appearance"
 menuStartup menuID = "startup"
 menuSettings menuID = "settings"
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
  {id:menuAppearance,label:"Appearance",child:menuAppearance},
  {id:menuStartup,label:"Startup Screen",child:menuStartup},
  {id:"languages",label:"Languages",kind:customLang},
  {id:"charging",label:"Charging Animation",kind:customCharging},
  {id:menuSettings,label:"Settings",child:menuSettings},
 },
 menuFonts: {
  {id:"system-font",label:"System Font",kind:customFont},
  {id:"cjk-font",label:"CJK Font",kind:customCJK},
 },
 menuPlaying: {
  {id:"background",label:"Background",kind:customBG},
  {id:"album-art",label:"Default Album Art",kind:customCover},
  {id:"dots",label:"Page Indicator Colors",kind:customDots},
 },
 menuAppearance: {
  {id:"list-background",label:"List Background",kind:customBackdrop},
  {id:"icon-packs",label:"Icon Packs",kind:customIcons},
 },
 menuStartup: {
  {id:"boot-logo",label:"Boot Logo",kind:customLogo},
  {id:"boot-animation",label:"Boot Animation",action:"boot"},
 },
 menuSettings: {
  {id:"auto-apply",label:"Auto-Apply on Boot",planned:true},
  {id:"apply",label:"Apply Changes",action:"apply"},
  {id:"restart",label:"Restart Q2 Pod",planned:true},
  {id:"reset",label:"Reset All to Stock",planned:true},
  {id:"storage",label:"Storage Management",action:"storage"},
 },
}
func(s *store) menuRows()[]menuEntry {
 id:=s.menuPage;if id==""{id=menuRoot}
 rows:=toolboxMenus[id]
 if id!=menuSettings||s.customDirty{return rows}
 out:=make([]menuEntry,0,len(rows))
 for _,r:=range rows{if r.action!="apply"{out=append(out,r)}}
 return out
}
func(s *store) menuTitle()string{
 switch s.menuPage{case menuFonts:return "Fonts";case menuPlaying:return "Now Playing";case menuAppearance:return "Appearance";case menuStartup:return "Startup Screen";case menuSettings:return "Settings"}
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
 titleBar(im,tr(s.menuTitle()))
 rows:=s.menuRows();s.menuClamp(s.homeIndex);start:=s.homeIndex/6*6
 for i:=start;i<len(rows)&&i<start+6;i++{
  row:=rows[i];y:=barHeight()+12+(i-start)*toolboxRow;ink:=ui.ink
  if i==s.homeIndex{chosenRow(im,y,toolboxRow);ink=ui.pickInk}
  rowFace().text(im,rowX(),y,295,toolboxRow,alignLeft,tr(row.label),ink)
  if !row.planned&&row.action!="apply"{chevron(im,y+toolboxRow/2,i==s.homeIndex,ink)}
 }
 msg:=s.homeMessage
 if msg==""{
  msg="Customize your Q2";if s.customDirty{msg="Pending changes in Settings";if readCustomStatus(s.root).Phase=="failed"{msg="Apply failed; retry in Settings"}}
  if len(rows)>0{row:=rows[s.homeIndex];if row.planned{msg="Not available yet"}else if row.kind!=""{
   if !customApplicable(row.kind){msg="Preview only; activation pending"}else if n,e:=selected(s.root,row.kind);e==nil{if n==""{n="Stock"};msg="Selected: "+n}
  }}
 }
 sans14.text(im,viewW/2,barHeight()+246,340,30,alignCentre,msg,ui.quiet)
 if s.menuExitPrompt{promptChoices(im,"Apply pending changes?","Keep pending","Apply",s.confirmRow)}
}
func(s *store) openSection(){
 rows:=s.menuRows();if s.homeIndex<0||s.homeIndex>=len(rows){return}
 row:=rows[s.homeIndex];s.homeMessage=""
 if row.planned{s.homeMessage="Not available yet";return}
 if row.child!=""{s.pushMenu(row.child);return}
 if row.action=="apply"{s.finishCustom();return}
 if row.action=="storage"{s.openSettings();if s.settings{s.home=false;s.settingsFromMenu=true};return}
 s.home=false
 if row.kind!=""{s.openCustom(row.kind);return}
 switch row.action{
 case "wallpapers":s.changeTab(0);if s.c!=nil{s.refresh()}
 case "lockscreen":s.changeTab(1);s.openGallery(pack{ID:"@lockscreen",Title:"Lock Screen Images"})
 case "boot":s.changeTab(3)
 default:s.home=true
 }
}
func(s *store) handleHome(e event,w *wheelMotion)bool{
 if s.menuExitPrompt {
  if s.prompted(e,w){s.menuExitPrompt=false;s.finishCustom();return false}
  if !s.confirm{s.menuExitPrompt=false;if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{return false};return true}
  return false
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
 s.home=true;s.custom="";s.customPreview=nil;s.bootPending=false;s.pending=nil
 if s.busy!=""&&s.cancel!=nil{s.cancel()}
}
func(s *store) openCustom(k customKind){s.openCustomWithRescan(k,false)}
func(s *store) openCustomWithRescan(k customKind,rescan bool){
 s.custom=k;s.customIndex=0;s.customMessage="Centre: select; Back: menu"
 if !customApplicable(k){s.customMessage="Preview only; activation pending"}else if k==customIcons{s.customMessage="Minimal may render icons monochrome"}else if k==customLogo{s.customMessage="Apply; card mount syncs logo"}else if k==customBackdrop{s.customMessage="Requires an installed native theme"}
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
 b,e:=readCustomAsset(s.root,s.custom,s.customItems[s.customIndex]);if e!=nil{s.customMessage=e.Error();return}
 if fontKind(s.custom){p,e:=makeFontPreview(s.custom,b,ui.rest,ui.ink);if e!=nil{s.customMessage=e.Error();return};s.customPreview=p.image;s.fontCoverage=p.coverage;s.customMessage="Centre: select trusted font";return}
 im,e:=backgroundImage(b);if e!=nil{s.customMessage=e.Error();return}
 if s.custom==customCover{s.customPreview=backgroundScale(im,98,98)}else{s.customPreview=backgroundScale(im,128,98)}
}
func(s *store) customMove(i int){i=min(max(i,0),len(s.customItems)-1);if i!=s.customIndex{s.customIndex=i;s.customMessage="Centre: select; Back: menu";if !customApplicable(s.custom){s.customMessage="Preview only; activation pending"};s.loadCustomPreview()}}
func directApplyAvailable(root string)bool{
 b,e:=os.ReadFile("/tmp/q2-addon.caps");if e!=nil{return false};for _,word:=range strings.Fields(string(b)){if word=="toolboxapply"{helper:=filepath.Join(root,".toolbox-apply","q2-toolbox-apply");st,e:=os.Stat(helper);return e==nil&&st.Mode().IsRegular()}};return false
}
func(s *store) chooseCustom(){
 if s.customIndex<0||s.customIndex>=len(s.customItems){return}
 if e:=saveSelection(s.root,s.custom,s.customItems[s.customIndex]);e!=nil{s.customMessage=e.Error();return}
 if !customApplicable(s.custom){s.customMessage="Prepared; activation pending";return}
 s.customDirty=true;s.homeMessage="";s.customMessage="Saved. Apply in Settings.";if s.custom==customLogo{s.customMessage="Apply, then remount card and reboot"}else if s.custom==customBackdrop{s.customMessage="Apply with installed theme selected"}
 if e:=markCustomPending(s.root);e!=nil{s.customMessage="Saved; pending marker failed: "+e.Error()}
}
func(s *store) drawCustom(im *image.RGBA){
 titleBar(im,tr(customTitle(s.custom)))
 active,_:=selected(s.root,s.custom);top:=barHeight()+12;start:=s.customIndex/5*5
 for i:=start;i<len(s.customItems)&&i<start+5;i++{y:=top+(i-start)*42;ink:=ui.ink;label:=s.customItems[i];if label==""{label="Stock"};if active==s.customItems[i]{label="* "+label};if i==s.customIndex{chosenRow(im,y,42);ink=ui.pickInk};width:=310;if previewKind(s.custom){width=180};rowFace().text(im,rowX(),y,width,42,alignLeft,label,ink)}
 if previewKind(s.custom){rect(im,230,top+15,128,98,ui.rest);if s.customPreview!=nil{draw.Draw(im,image.Rect(230,top+15,230+s.customPreview.Bounds().Dx(),top+15+s.customPreview.Bounds().Dy()),s.customPreview,image.Point{},draw.Src)};sans14.text(im,294,top+116,138,24,alignCentre,"Live preview",ui.quiet);if fontKind(s.custom)&&s.fontCoverage!=""{sans14.text(im,294,top+142,144,24,alignCentre,s.fontCoverage,ui.quiet)};if s.custom==customBG{sans14.text(im,294,top+142,138,24,alignCentre,"Minimal / Modern",ui.quiet)}}
 sans14.text(im,viewW/2,top+212,345,34,alignCentre,s.customMessage,ui.quiet);sans14.text(im,viewW/2,top+246,345,22,alignCentre,"Play: rescan   Back: menu",ui.quiet)
}
func(s *store) handleCustom(e event,w *wheelMotion)bool{
 if e.kind=='w'{s.customMove(s.customIndex+w.eventSteps(e))}
 if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:s.backHome();case keyCentre:s.chooseCustom();case keyPrev:s.customMove(s.customIndex-1);case keyNext:s.customMove(s.customIndex+1);case keyPlay:s.openCustomWithRescan(s.custom,true)}}
 if e.kind=='t'&&e.act=='u'&&e.y>=barHeight()+12&&e.y<barHeight()+222&&(!previewKind(s.custom)||e.x<220){i:=s.customIndex/5*5+(e.y-barHeight()-12)/42;if i<len(s.customItems){if i==s.customIndex{s.chooseCustom()}else{s.customMove(i)}}};return false
}
func(s *store) finishCustom(){
 if !s.customDirty{return}
 if directApplyAvailable(s.root){s.applyRequested=true;return}
 s.homeMessage="Boot to Toolbox Apply, then restart."
}

package main
import("image";"image/draw";"path/filepath";"os";"strings")
var toolboxSections=[]string{"Wallpapers","Lock Screen","Fonts","Now Playing Backgrounds","Boot Animations","Default Album Art","Save & Return","CJK Fonts","Static Boot Logo","List Background","Languages","Icon Packs","Charging Animation"}
const toolboxRow=38
func(s *store) drawHome(im *image.RGBA){
 titleBar(im,"Toolbox")
 start:=s.homeIndex/6*6
 for i:=start;i<len(toolboxSections)&&i<start+6;i++{label:=toolboxSections[i];y:=barHeight()+12+(i-start)*toolboxRow;ink:=ui.ink;if i==s.homeIndex{chosenRow(im,y,toolboxRow);ink=ui.pickInk};rowFace().text(im,rowX(),y,295,toolboxRow,alignLeft,tr(label),ink);chevron(im,y+toolboxRow/2,i==s.homeIndex,ink)}
 msg:=s.homeMessage;if msg==""{msg="Customize your Q2";if s.customDirty{msg="Changes saved; choose Save & Return"}};switch s.homeIndex{case 2,3,5:k:=customFont;if s.homeIndex==3{k=customBG};if s.homeIndex==5{k=customCover};if n,e:=selected(s.root,k);e==nil{if n==""{n="Stock"};msg="Selected: "+n}};sans14.text(im,viewW/2,barHeight()+246,320,30,alignCentre,msg,ui.quiet)
}
func(s *store) openSection(){if s.homeIndex==6{s.finishCustom();return};s.home=false;switch s.homeIndex{case 0:s.changeTab(0);if s.c!=nil{s.refresh()};case 1:s.changeTab(1);s.openGallery(pack{ID:"@lockscreen",Title:"Lock Screen Images"});case 2:s.openCustom(customFont);case 3:s.openCustom(customBG);case 4:s.changeTab(3);case 5:s.openCustom(customCover);case 7:s.openCustom(customCJK);case 8:s.openCustom(customLogo);case 9:s.openCustom(customBackdrop);case 10:s.openCustom(customLang);case 11:s.openCustom(customIcons);case 12:s.openCustom(customCharging)}}
func(s *store) handleHome(e event,w *wheelMotion)bool{
 if e.kind=='w'{s.homeIndex=min(max(s.homeIndex+w.eventSteps(e),0),len(toolboxSections)-1)}
 if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:if s.customDirty{s.finishCustom();return false};return true;case keyPrev:s.homeIndex=max(0,s.homeIndex-1);case keyNext:s.homeIndex=min(len(toolboxSections)-1,s.homeIndex+1);case keyCentre:s.openSection()}}
 if e.kind=='t'&&e.act=='u'&&e.y>=barHeight()+12{i:=s.homeIndex/6*6+(e.y-barHeight()-12)/toolboxRow;if e.y<barHeight()+12+6*toolboxRow&&i<len(toolboxSections){if i==s.homeIndex{s.openSection()}else{s.homeIndex=i}}};return false
}
func(s *store) backHome(){s.home=true;s.custom="";s.customPreview=nil;s.bootPending=false;s.pending=nil;if s.busy!=""&&s.cancel!=nil{s.cancel()}}
func(s *store) openCustom(k customKind){
 s.custom=k;s.customIndex=0;s.customMessage="Centre: select; apply on next boot";if directApplyAvailable(s.root){s.customMessage="Centre: select; Back: menu"}
 if e:=importLegacyCustom(s.root);e!=nil{s.customMessage=e.Error()};s.customItems=customItems(s.root,k)
 if n,e:=selected(s.root,k);e==nil{for i,v:=range s.customItems{if v==n{s.customIndex=i;break}}};s.loadCustomPreview()
}
func(s *store) loadCustomPreview(){
 s.customPreview=nil;if !imageKind(s.custom)||s.customIndex<1||s.customIndex>=len(s.customItems){return}
 b,e:=customRead(filepath.Join(customDir(s.root,s.custom),s.customItems[s.customIndex]),assetLimit);if e!=nil{s.customMessage=e.Error();return}
 im,e:=backgroundImage(b);if e!=nil{s.customMessage=e.Error();return};if s.custom==customCover{s.customPreview=backgroundScale(im,98,98)}else{s.customPreview=backgroundScale(im,128,98)}
}
func(s *store) customMove(i int){i=min(max(i,0),len(s.customItems)-1);if i!=s.customIndex{s.customIndex=i;s.loadCustomPreview()}}
func directApplyAvailable(root string)bool{
 b,e:=os.ReadFile("/tmp/q2-addon.caps");if e!=nil{return false};for _,word:=range strings.Fields(string(b)){if word=="toolboxapply"{helper:=filepath.Join(root,".toolbox-apply","q2-toolbox-apply");st,e:=os.Stat(helper);return e==nil&&st.Mode().IsRegular()}};return false
}
func(s *store) chooseCustom(){if s.customIndex<0||s.customIndex>=len(s.customItems){return};if e:=saveSelection(s.root,s.custom,s.customItems[s.customIndex]);e!=nil{s.customMessage=e.Error();return};s.customDirty=true;s.homeMessage="";s.customMessage="Saved. Back to menu.";if s.custom!=customFont&&s.custom!=customBG&&s.custom!=customCover{s.customMessage="Prepared; activation pending."}}
func(s *store) drawCustom(im *image.RGBA){
 titleBar(im,customTitle(s.custom))
 active,_:=selected(s.root,s.custom);top:=barHeight()+12;start:=s.customIndex/5*5
 for i:=start;i<len(s.customItems)&&i<start+5;i++{y:=top+(i-start)*42;ink:=ui.ink;label:=s.customItems[i];if label==""{label="Stock"};if active==s.customItems[i]{label="* "+label};if i==s.customIndex{chosenRow(im,y,42);ink=ui.pickInk};width:=310;if imageKind(s.custom){width=180};rowFace().text(im,rowX(),y,width,42,alignLeft,label,ink)}
 if s.custom==customBG||s.custom==customCover{rect(im,230,top+15,128,98,ui.rest);if s.customPreview!=nil{draw.Draw(im,image.Rect(230,top+15,230+s.customPreview.Bounds().Dx(),top+113),s.customPreview,image.Point{},draw.Src)};sans14.text(im,294,top+116,138,24,alignCentre,"Live preview",ui.quiet);if s.custom==customBG{sans14.text(im,294,top+142,138,24,alignCentre,"Minimal / Modern",ui.quiet)}}
 sans14.text(im,viewW/2,top+212,345,34,alignCentre,s.customMessage,ui.quiet);sans14.text(im,viewW/2,top+246,345,22,alignCentre,"Play: rescan   Back: Toolbox",ui.quiet)
}
func(s *store) handleCustom(e event,w *wheelMotion)bool{
 if e.kind=='w'{s.customMove(s.customIndex+w.eventSteps(e))}
 if e.kind=='k'&&e.act=='u'{switch e.code{case keyReturn:s.backHome();case keyCentre:s.chooseCustom();case keyPrev:s.customMove(s.customIndex-1);case keyNext:s.customMove(s.customIndex+1);case keyPlay:s.openCustom(s.custom)}}
 if e.kind=='t'&&e.act=='u'&&e.y>=barHeight()+12&&e.y<barHeight()+222&&((s.custom!=customBG&&s.custom!=customCover)||e.x<220){i:=s.customIndex/5*5+(e.y-barHeight()-12)/42;if i<len(s.customItems){if i==s.customIndex{s.chooseCustom()}else{s.customMove(i)}}};return false
}

func(s *store) finishCustom(){
 if directApplyAvailable(s.root){s.applyRequested=true;return}
 s.customDirty=false;s.homeMessage="Boot to Toolbox Apply, then restart."
}

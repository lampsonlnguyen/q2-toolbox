package main

import (
 "bytes"
 "fmt"
 "image"
 "image/png"
 "os"
 "path/filepath"
 "testing"

 "golang.org/x/image/font/gofont/goregular"
)

func selectMenuID(t *testing.T,s *store,id menuID){
 t.Helper()
 for i,r:=range s.menuRows(){if r.id==id{s.homeIndex=i;s.press(keyCentre);return}}
 t.Fatalf("missing menu entry %s",id)
}
func TestGroupedMenus(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true
 if len(s.menuRows())!=5{t.Fatal("root count",len(s.menuRows()))}
 selectMenuID(t,s,menuFonts);selectMenuID(t,s,"system-font")
 if s.custom!=customFont||s.home{t.Fatal("font")}
 s.press(keyReturn);if s.menuPage!=menuFonts||!s.home{t.Fatal("parent")}
 s.press(keyReturn);if s.menuPage!=""||s.homeIndex!=2{t.Fatal("root selection")}
 for _,row:=range s.menuRows(){if row.id=="appearance"||row.id=="settings"||row.id=="languages"||row.id=="charging"{t.Fatal("retired menu visible",row.id)}}
 s.customDirty=true;s.press(keyReturn)
 if !s.menuExitPrompt{t.Fatal("pending prompt")}
 s.press(keyReturn);if s.menuExitPrompt||!s.home{t.Fatal("back cancels exit prompt")}
}
func TestSharedCustomLibraries(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,20,10)));e!=nil{t.Fatal(e)}
 name:="shared.png"
 if e:=os.WriteFile(filepath.Join(customDir(root,customBG),name),b.Bytes(),0600);e!=nil{t.Fatal(e)}
 if len(customItems(root,customBackdrop))!=2{t.Fatal("shared list")}
 if e:=saveSelection(root,customBackdrop,name);e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customBG);n!=""||e!=nil{t.Fatal("independent selection",n,e)}
 if _,e:=os.Stat(filepath.Join(customDir(root,customBackdrop),name));!os.IsNotExist(e){t.Fatal("duplicated source")}
 if e:=saveSelection(root,customKind("../escape"),"");e==nil{t.Fatal("unknown category accepted")}
 if e:=saveSelection(root,customBackdrop,"../bad.png");e==nil{t.Fatal("traversal accepted")}
}
func TestMigrationMarkerAndPending(t *testing.T){
 root:=t.TempDir();if e:=migrateLegacyCustom(root,false);e!=nil{t.Fatal(e)}
 dir:=filepath.Join(root,".customizer","backgrounds");if e:=os.MkdirAll(dir,0755);e!=nil{t.Fatal(e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,10,10)));e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"new.png"),b.Bytes(),0600);e!=nil{t.Fatal(e)}
 if e:=migrateLegacyCustom(root,false);e!=nil{t.Fatal(e)}
 if len(customItems(root,customBG))!=1{t.Fatal("repeated import")}
 if e:=migrateLegacyCustom(root,true);e!=nil{t.Fatal(e)}
 if len(customItems(root,customBG))!=2{t.Fatal("rescan")}
 if e:=markCustomPending(root);e!=nil||!customPending(root){t.Fatal(e)}
 if e:=clearCustomPending(root);e!=nil||customPending(root){t.Fatal(e)}
}
func TestV2AssetMigration(t *testing.T){
 root:=t.TempDir();legacy:=filepath.Join(root,".customizer")
 for _,d:=range []string{"covers","boot-logos","lang","icons/colors","charging/frames"}{if e:=os.MkdirAll(filepath.Join(legacy,d),0755);e!=nil{t.Fatal(e)}}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,190,190)));e!=nil{t.Fatal(e)}
 for _,p:=range []string{"covers/c.png","boot-logos/logo.png"}{if e:=os.WriteFile(filepath.Join(legacy,p),b.Bytes(),0600);e!=nil{t.Fatal(e)}}
 if e:=os.WriteFile(filepath.Join(legacy,"lang","vi.tsv"),[]byte("Hello\tHello\tXin chao\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(legacy,"icons/colors/dots.txt"),[]byte("#ffffff\n#555555\n"),0600);e!=nil{t.Fatal(e)}
 for i:=1;i<=12;i++{if e:=os.WriteFile(filepath.Join(legacy,"charging/frames",fmt.Sprintf("big_charge%d.png",i)),b.Bytes(),0600);e!=nil{t.Fatal(e)}}
 if e:=migrateLegacyCustom(root,false);e!=nil{t.Fatal(e)}
 for _,k:=range []customKind{customCover,customLogo,customIcons}{if len(customItems(root,k))!=2{t.Fatal("missing",k)};if n,e:=selected(root,k);n!=""||e!=nil{t.Fatal("guessed selection",k,n,e)}}
 for _,k:=range []customKind{customLang,customCharging}{if len(customItems(root,k))!=1{t.Fatal("retired assets imported",k)}}
 if e:=migrateLegacyCustom(root,true);e!=nil{t.Fatal("idempotence",e)}
 if e:=os.WriteFile(filepath.Join(legacy,"icons/colors/dots.txt"),[]byte("#000000\n#555555\n"),0600);e!=nil{t.Fatal(e)}
 if e:=migrateLegacyCustom(root,true);e==nil{t.Fatal("conflict not reported")}
 got,e:=os.ReadFile(filepath.Join(customDir(root,customIcons),"colors/dots.txt"));if e!=nil||string(got)!="#ffffff\n#555555\n"{t.Fatal("overwritten pack",e)}
}

func TestGroupedMenuWheelAndTouch(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true
 s.turn(7);if s.homeIndex!=4{t.Fatal("wheel clamp",s.homeIndex)}
 s.turn(-100);if s.homeIndex!=0{t.Fatal("wheel clamp",s.homeIndex)}
 s.tap(100,barHeight()+12+4*toolboxRow+1);s.press(keyCentre)
 if s.menuPage!=menuStartup{t.Fatal("startup submenu")}
 s.tap(100,barHeight()+12+toolboxRow+1);s.press(keyCentre)
 if s.home||s.tab!=3{t.Fatal("boot animation browser")}
}
func TestSharedAssetCollisionPreservesLocalSelection(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 for i,k:=range []customKind{customBG,customBackdrop}{
  im:=image.NewRGBA(image.Rect(0,0,8+i,8));var b bytes.Buffer
  if e:=png.Encode(&b,im);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(filepath.Join(customDir(root,k),"same.png"),b.Bytes(),0600);e!=nil{t.Fatal(e)}
 }
 for _,k:=range []customKind{customBG,customBackdrop}{
  path,e:=customAssetPath(root,k,"same.png");if e!=nil||path!=filepath.Join(customDir(root,k),"same.png"){t.Fatal("existing selection changed",k,path,e)}
 }
}
func TestHomeStatesAndReview(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(customDir(root,customFont),"Inter.ttf"),goregular.TTF,0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customFont,"Inter.ttf");e!=nil{t.Fatal(e)}
 s:=&store{home:true,root:root,customDirty:true};fonts:=toolboxMenus[menuRoot][2];st:=readCustomStatus(root)
 if v,p:=s.rowState(fonts,st);v!="Inter"||!p{t.Fatal("unapplied font",v,p)}
 if v,p:=s.rowState(toolboxMenus[menuRoot][4],st);v!="Stock"||p{t.Fatal("stock startup",v,p)}
 if len(pendingKinds(root,st))!=1{t.Fatal("one change")}
 st.LastApplied=map[customKind]string{customFont:"Inter.ttf"};if _,p:=s.rowState(fonts,st);p||len(pendingKinds(root,st))!=0{t.Fatal("applied font still pending")}
 if e:=saveFontScale(root,"large");e!=nil{t.Fatal(e)}
 if v,p:=s.rowState(fonts,st);v!="2 set"||!p{t.Fatal("font and size",v,p)}
 if ks:=pendingKinds(root,st);len(ks)!=1||ks[0]!=fontSizeKey{t.Fatal("size pending",ks)}
 if title,v:=pendingLabel(root,fontSizeKey);title!="Font Size"||v!="Large"{t.Fatal("size label",title,v)}
 st.LastApplied[fontSizeKey]="large";if _,p:=s.rowState(fonts,st);p{t.Fatal("applied size still pending")}
 // Back opens the review on Apply; a touch on it, without firmware handover, says to update and stays.
 s.press(keyReturn);if !s.menuExitPrompt||s.confirmRow!=0{t.Fatal("review opens on Apply")}
 y:=reviewChoices(len(pendingKinds(root,readCustomStatus(root))))+5;s.handle(event{kind:'t',act:'d',x:100,y:y},&wheelMotion{})
 if s.handle(event{kind:'t',act:'u',x:100,y:y},&wheelMotion{})||s.menuExitPrompt||s.homeMessage!=applyUpdateMessage{t.Fatal("touch Apply",s.menuExitPrompt,s.homeMessage)}
 if w:=sans14.width(applyUpdateMessage);w>viewW-36-15-12{t.Fatal("update message too wide for the strip",w)}
 // Don't Apply leaves Toolbox with the choices kept.
 if !s.handle(event{kind:'k',act:'u',code:keyReturn},&wheelMotion{units:1}){t.Fatal("after Apply, Back leaves")}
 s.customDirty=true;s.press(keyReturn);s.press(keyNext);if n,_:=selected(root,customFont);!s.handle(event{kind:'k',act:'u',code:keyCentre},&wheelMotion{units:1})||n!="Inter.ttf"||s.applyRequested{t.Fatal("Don't Apply")}
 // An apply that ended applied set all it was asked for, a Stock logo too, which LastApplied skips.
 done:=customizationStatus{Phase:"applied",Desired:map[customKind]string{customFont:"Inter.ttf",fontSizeKey:"large"},LastApplied:map[customKind]string{customLogo:"old.png"}}
 if ks:=pendingKinds(root,done);len(ks)!=0{t.Fatal("pending after an apply",ks)}
 // Without the pending marker no row has a dot.
 orange:=func(dirty bool)(n int){s.customDirty,s.menuExitPrompt=dirty,false;im:=image.NewRGBA(image.Rect(0,0,viewW,viewH));s.drawHome(im);for i:=0;i<len(im.Pix);i+=4{if im.Pix[i]==tool.R&&im.Pix[i+1]==tool.G&&im.Pix[i+2]==tool.B{n++}};return n}
 if orange(true)==0||orange(false)!=0{t.Fatal("dots follow the pending marker")}
}

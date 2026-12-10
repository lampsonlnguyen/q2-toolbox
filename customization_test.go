package main
import("bytes";"image";"image/png";"os";"path/filepath";"testing")
func TestPatchPlayingPage(t *testing.T){
 hdr:=make([]byte,52);copy(hdr,[]byte{0x12,0x12,0x22,0x11});tail:=[]byte("\x00child\x00tr_text\x00Hello\x00\x00")
 raw:=append(append(hdr,[]byte("name\x00playing\x00style:normal:bg_image\x00old\x00")...),tail...)
 got,e:=patchPlayingPage(raw);if e!=nil{t.Fatal(e)};if !bytes.HasSuffix(got,tail)||!bytes.Contains(got,[]byte("name\x00playing\x00"))||bytes.Contains(got,[]byte("\x00old\x00")){t.Fatal("layout corruption")}
 again,e:=patchPlayingPage(got);if e!=nil||!bytes.Equal(got,again){t.Fatal("not idempotent",e)}
 if _,e=patchPlayingPage(append(hdr,[]byte("bad")...));e==nil{t.Fatal("accepted truncated layout")}
}
func TestCustomSelection(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customFont,"../bad.ttf");e==nil{t.Fatal("accepted traversal")}
 if e:=os.WriteFile(filepath.Join(customDir(root,customFont),"bad.ttf"),[]byte("not a font"),0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customFont,"bad.ttf");e==nil{t.Fatal("accepted invalid font")}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,20,10)));e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(customDir(root,customBG),"Test.png"),b.Bytes(),0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customBG,"Test.png");e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customBG);n!="Test.png"||e!=nil{t.Fatal(n,e)}
 if e:=saveSelection(root,customBG,"");e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customBG);n!=""||e!=nil{t.Fatal(n,e)}
}
func TestToolboxNavigation(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true;s.homeIndex=2;s.press(keyCentre);s.press(keyCentre)
 if s.custom!=customFont||s.home{t.Fatal("font screen")};s.press(keyReturn);if !s.home||s.menuPage!=menuFonts{t.Fatal("return to fonts")};s.press(keyReturn)
 s.homeIndex=3;s.press(keyCentre);s.press(keyCentre);if s.custom!=customBG{t.Fatal("background screen")}
 s.press(keyReturn);s.press(keyReturn);s.homeIndex=0;s.press(keyCentre);if s.home||s.tab!=0{t.Fatal("wallpapers")}
}

func TestLockScreenSection(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();if e:=os.Mkdir(s.lockscreenDir(),0755);e!=nil{t.Fatal(e)};s.home=true;s.homeIndex=1;s.press(keyCentre)
 if s.home||s.gallery==nil||s.gallery.ID!="@lockscreen"||len(s.images)!=8{t.Fatal("lock screen gallery")}
 s.press(keyPlay);if s.lockscreenInfo()!="1 / 5 lock screen images"{t.Fatal(s.lockscreenInfo())}
 s.press(keyPlay);if s.lockscreenInfo()!="0 / 5 lock screen images"{t.Fatal(s.lockscreenInfo())}
 s.press(keyReturn);if !s.home||s.gallery!=nil{t.Fatal("return to Toolbox")}
}

func TestLegacyCustomizerImport(t *testing.T){
 root:=t.TempDir();legacy:=filepath.Join(root,".customizer")
 if e:=os.MkdirAll(filepath.Join(legacy,"backgrounds"),0755);e!=nil{t.Fatal(e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,20,10)));e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(legacy,"backgrounds","old.png"),b.Bytes(),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(legacy,"active_bg.txt"),[]byte("old.png\r\n"),0600);e!=nil{t.Fatal(e)}
 if e:=importLegacyCustom(root);e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customBG);n!="old.png"||e!=nil{t.Fatal(n,e)}
 if e:=saveSelection(root,customBG,"");e!=nil{t.Fatal(e)}
 if e:=importLegacyCustom(root);e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customBG);n!=""||e!=nil{t.Fatal("Stock must not be overwritten",n,e)}
 if _,e:=os.Stat(filepath.Join(legacy,"backgrounds","old.png"));e!=nil{t.Fatal(e)}
}

func TestLegacyLibraryImportAndBatch(t *testing.T){
 root:=t.TempDir();legacy:=filepath.Join(root,".customizer","backgrounds")
 if e:=os.MkdirAll(legacy,0755);e!=nil{t.Fatal(e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,20,10)));e!=nil{t.Fatal(e)}
 for _,n:=range []string{"one.png","two.png"}{if e:=os.WriteFile(filepath.Join(legacy,n),b.Bytes(),0600);e!=nil{t.Fatal(e)}}
 if e:=importLegacyCustom(root);e!=nil{t.Fatal(e)}
 if len(customItems(root,customBG))!=3{t.Fatal("missing unselected assets")}
 s,_,_:=flow(t);s.root=root;s.home=true;s.homeIndex=3;s.press(keyCentre);s.press(keyCentre);s.customIndex=1;s.press(keyCentre);s.press(keyReturn)
 if !s.home||!s.customDirty||s.applyRequested{t.Fatal("selection must not apply prematurely")}
 s.press(keyReturn);s.homeIndex=2;s.press(keyCentre);s.press(keyCentre);s.press(keyCentre);s.press(keyReturn)
 if !s.home||!s.customDirty||s.applyRequested{t.Fatal("batch selection")}
}

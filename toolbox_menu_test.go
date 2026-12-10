package main

import (
 "bytes"
 "image"
 "image/png"
 "os"
 "path/filepath"
 "testing"
)

func selectMenuID(t *testing.T,s *store,id menuID){
 t.Helper()
 for i,r:=range s.menuRows(){if r.id==id{s.homeIndex=i;s.press(keyCentre);return}}
 t.Fatalf("missing menu entry %s",id)
}
func TestGroupedMenus(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true
 if len(s.menuRows())!=9{t.Fatal("root count",len(s.menuRows()))}
 selectMenuID(t,s,menuFonts);selectMenuID(t,s,"system-font")
 if s.custom!=customFont||s.home{t.Fatal("font")}
 s.press(keyReturn);if s.menuPage!=menuFonts||!s.home{t.Fatal("parent")}
 s.press(keyReturn);if s.menuPage!=""||s.homeIndex!=2{t.Fatal("root selection")}
 selectMenuID(t,s,menuSettings)
 for _,r:=range s.menuRows(){if r.id=="apply"{t.Fatal("apply visible with no changes")}}
 s.customDirty=true;found:=false
 for _,r:=range s.menuRows(){if r.id=="apply"{found=true}}
 if !found{t.Fatal("missing apply")}
 selectMenuID(t,s,"storage");if !s.settings||s.home{t.Fatal("storage")}
 s.press(keyReturn);if !s.home||s.menuPage!=menuSettings{t.Fatal("storage return")}
 s.press(keyReturn);s.press(keyReturn)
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
func TestPreparedOnlyDoesNotRequestApply(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true
 selectMenuID(t,s,menuStartup);selectMenuID(t,s,"boot-logo")
 s.press(keyCentre)
 if s.customDirty||s.applyRequested||customPending(s.root){t.Fatal("prepared-only selection requested apply")}
}

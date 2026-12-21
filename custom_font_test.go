package main

import (
 "bytes"
 "image/color"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "golang.org/x/image/font/gofont/goregular"
)
func TestLiveFontPreview(t *testing.T){
 for _,k:=range []customKind{customFont,customCJK}{
  bg:=color.RGBA{10,20,30,255};ink:=color.RGBA{240,240,240,255}
  p,e:=makeFontPreview(k,goregular.TTF,bg,ink)
  if e!=nil||p.image==nil||p.image.Bounds().Dx()!=128||p.image.Bounds().Dy()!=98||!strings.HasPrefix(p.coverage,"Sample glyphs "){t.Fatal(k,p.coverage,e)}
  drawn:=false;for i:=0;i<len(p.image.Pix);i+=4{if p.image.Pix[i]!=bg.R{drawn=true;break}}
  if !drawn{t.Fatal("no rendered glyphs")}
 }
 bad:=bytes.Clone(goregular.TTF);copy(bad,[]byte("OTTO"))
 if e:=validateFontBytes(customCJK,bad);e==nil{t.Fatal("accepted CFF")}
 if e:=validateFontBytes(customCJK,goregular.TTF[:20]);e==nil{t.Fatal("accepted truncated TTF")}
}
func TestCJKSelectionApplyAndRestore(t *testing.T){
 root,data:=t.TempDir(),t.TempDir()
 if e:=initCustom(root);e!=nil{t.Fatal(e)}
 p,e:=prepareCJK(root,data);if e!=nil||p.selected{t.Fatal("unmanaged font",p,e)}
 old:=filepath.Join(data,cjkPersistentName)
 if e=os.WriteFile(old,[]byte("previous stock font"),0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(filepath.Join(customDir(root,customFont),"sample.ttf"),goregular.TTF,0600);e!=nil{t.Fatal(e)}
 if e=saveSelection(root,customCJK,"sample.ttf");e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customFont);e!=nil||n!=""{t.Fatal("system selection changed",n,e)}
 want,_:=cjkFontBytes(bytes.Clone(goregular.TTF))
 p,e=prepareCJK(root,data);if e!=nil||!p.selected||!bytes.Equal(p.data,want){t.Fatal("prepare",e)}
 if e=applyCJK(data,p);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(old);if e!=nil||!bytes.Equal(b,want){t.Fatal("copy",e)}
 if e=saveSelection(root,customCJK,"");e!=nil{t.Fatal(e)}
 p,e=prepareCJK(root,data);if e!=nil{t.Fatal(e)}
 if e=applyCJK(data,p);e!=nil{t.Fatal(e)}
 b,e=os.ReadFile(old);if e!=nil||string(b)!="previous stock font"{t.Fatal("restore",e)}
}
func TestCJKLanguagePackConflict(t *testing.T){
 root:=t.TempDir();dir:=filepath.Join(root,".language")
 if e:=os.MkdirAll(filepath.Join(dir,"lang"),0755);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"q2app"),[]byte("name=Language\nlang=1\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"lang","cjk.ttf"),[]byte("other"),0600);e!=nil{t.Fatal(e)}
 if e:=checkCJKLanguagePacks(root,goregular.TTF);e==nil{t.Fatal("conflict accepted")}
 if e:=checkCJKLanguagePacks(root,[]byte("other"));e!=nil{t.Fatal("same copy",e)}
}
func TestLanguagePackFoundWhenRelocated(t *testing.T){
 root:=t.TempDir();dir:=filepath.Join(root,".q2","apps","langs")
 if e:=os.MkdirAll(filepath.Join(dir,"lang"),0755);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"q2app"),[]byte("name=Languages\nlang=1\nrelocatable=1\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"lang","cjk.ttf"),[]byte("pack"),0600);e!=nil{t.Fatal(e)}
 if b,ok:=findLangPackCJK(root);!ok||string(b)!="pack"{t.Fatal("pack in .q2/apps not found")}
 if e:=checkCJKLanguagePacks(root,goregular.TTF);e==nil{t.Fatal("conflict in .q2/apps accepted")}
}
func TestCJKApplyWithLanguagePackPresent(t *testing.T){
 root,data:=t.TempDir(),t.TempDir()
 if e:=initCustom(root);e!=nil{t.Fatal(e)}
 langDir:=filepath.Join(root,".langs","lang")
 if e:=os.MkdirAll(langDir,0755);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(root,".langs","q2app"),[]byte("name=Langs\nlang=1\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(langDir,"cjk.ttf"),[]byte("langpack-cjk"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(customDir(root,customCJK),"sample.ttf"),goregular.TTF,0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customCJK,"sample.ttf");e!=nil{t.Fatal(e)}
 p,e:=prepareCJK(root,data);if e!=nil||!p.selected{t.Fatal("prepare blocked by .langs",e)}
 if e=applyCJK(data,p);e!=nil{t.Fatal("apply",e)}
 // Simulate firmware language_sync overwriting q2-cjk.ttf with .langs/lang/cjk.ttf
 if e=os.WriteFile(filepath.Join(data,cjkPersistentName),[]byte("langpack-cjk"),0644);e!=nil{t.Fatal(e)}
 p,e=prepareCJK(root,data);if e!=nil||!p.selected||!p.skipBackup{t.Fatal("re-prepare after language_sync",e)}
 if e=applyCJK(data,p);e!=nil{t.Fatal("re-apply after language_sync",e)}
 // Resetting to Stock removes custom q2-cjk.ttf with zero space needed (firmware language_sync restores if needed)
 if e=saveSelection(root,customCJK,"");e!=nil{t.Fatal(e)}
 p,e=prepareCJK(root,data);if e!=nil||!p.selected||!p.skipBackup||p.data!=nil{t.Fatal("restore prepare",e)}
 if e=applyCJK(data,p);e!=nil{t.Fatal("restore apply",e)}
 if _,e:=os.Stat(filepath.Join(data,cjkPersistentName));!os.IsNotExist(e){t.Fatal("did not remove custom q2-cjk.ttf",e)}
 // .langs/lang/cjk.ttf must remain untouched
 if b,e:=os.ReadFile(filepath.Join(langDir,"cjk.ttf"));e!=nil||string(b)!="langpack-cjk"{t.Fatal("lang pack modified",e)}
}
func TestCJKPreviewSelectionPending(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true
 if e:=initCustom(s.root);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(customDir(s.root,customCJK),"sample.ttf"),goregular.TTF,0600);e!=nil{t.Fatal(e)}
 selectMenuID(t,s,menuFonts);selectMenuID(t,s,"cjk-font");s.press(keyNext)
 if s.customPreview==nil||s.fontCoverage==""{t.Fatal("preview missing")}
 s.press(keyCentre);if !s.customDirty||!customPending(s.root){t.Fatal("not pending")}
}

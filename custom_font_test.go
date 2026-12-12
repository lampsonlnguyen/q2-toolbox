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
func TestCJKPreviewSelectionPending(t *testing.T){
 s,_,_:=flow(t);s.root=t.TempDir();s.home=true
 if e:=initCustom(s.root);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(customDir(s.root,customCJK),"sample.ttf"),goregular.TTF,0600);e!=nil{t.Fatal(e)}
 selectMenuID(t,s,menuFonts);selectMenuID(t,s,"cjk-font");s.press(keyNext)
 if s.customPreview==nil||s.fontCoverage==""{t.Fatal("preview missing")}
 s.press(keyCentre);if !s.customDirty||!customPending(s.root){t.Fatal("not pending")}
}

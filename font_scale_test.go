package main

import (
 "bytes"
 "image/color"
 "os"
 "path/filepath"
 "testing"
 "golang.org/x/image/font/gofont/goregular"
)

func TestLargeFontStreaming(t *testing.T){
 path:=filepath.Join(t.TempDir(),"large.ttf")
 if e:=os.WriteFile(path,goregular.TTF,0600);e!=nil{t.Fatal(e)}
 if e:=os.Truncate(path,10<<20);e!=nil{t.Fatal(e)}
 if n,e:=validateFontFile(path,fontAssetLimit);e!=nil||n!=10<<20{t.Fatal(n,e)}
 if _,e:=validateFontFile(path,8<<20);e==nil{t.Fatal("size limit ignored")}
 dst:=filepath.Join(t.TempDir(),"copy.ttf");if e:=copyFileAtomic(path,dst,fontAssetLimit);e!=nil{t.Fatal(e)}
 if ok,e:=filesEqual(path,dst,fontAssetLimit);e!=nil||!ok{t.Fatal(ok,e)}
 if _,e:=makeFontFilePreview(customFont,path,"large",fitCap,stockCapRatio,color.RGBA{10,10,10,255},color.RGBA{240,240,240,255});e!=nil{t.Fatal(e)}
}
func TestFontMetricScalingAndChecksum(t *testing.T){
 for _,o:=range fontScaleOptions{
  got,e:=scaleFontBytes(customFont,bytes.Clone(goregular.TTF),o.id);if e!=nil{t.Fatal(o.id,e)}
  if sumFontBytes(got)!=0xB1B0AFBA{t.Fatal("bad checksum",o.id)}
  _,m,e:=checkFontBytes(customFont,got);if e!=nil{t.Fatal(e)}
  _,orig,_:=checkFontBytes(customFont,goregular.TTF)
  a,d,e:=fitLine(orig,o.id,fitCap,stockCapRatio);if e!=nil{t.Fatal(e)}
  if m.asc-m.desc!=int(a)-int(d){t.Fatal("span",o.id,m)}
  // Default puts the capitals at stock's share of the line; the sizes scale from it.
  want:=stockCapRatio*float64(o.pct)/100;got2:=float64(m.cap)/float64(m.asc-m.desc)
  if got2<want*0.99||got2>want*1.01{t.Fatal("cap share",o.id,got2,want)}
 }
}
func TestScaledCJKRestoresOwnedOriginal(t *testing.T){
 root,data:=t.TempDir(),t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 path:=filepath.Join(data,cjkPersistentName);orig:=[]byte("original external fallback")
 if e:=os.WriteFile(path,orig,0600);e!=nil{t.Fatal(e)}
 if e:=saveFontScale(root,"large");e!=nil{t.Fatal(e)}
 p,e:=prepareCJK(root,data);if e!=nil||p.selected{t.Fatal("unmanaged CJK touched",e)}
 if e:=os.WriteFile(filepath.Join(customDir(root,customCJK),"test.ttf"),goregular.TTF,0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customCJK,"test.ttf");e!=nil{t.Fatal(e)}
 p,e=prepareCJK(root,data);if e!=nil{t.Fatal(e)};if e=applyCJK(root,data,p);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(path);if e!=nil||sumFontBytes(b)!=0xB1B0AFBA||bytes.Equal(b,goregular.TTF){t.Fatal("scaled copy",e)}
 if e=saveSelection(root,customCJK,"");e!=nil{t.Fatal(e)}
 p,e=prepareCJK(root,data);if e!=nil{t.Fatal(e)};if e=applyCJK(root,data,p);e!=nil{t.Fatal(e)}
 b,e=os.ReadFile(path);if e!=nil||!bytes.Equal(b,orig){t.Fatal("original not restored",e)}
}
func TestStockFontScalingAndRestore(t *testing.T){
 root:=t.TempDir();tmp,m:=overlayFixture(t);m.stock[fontTarget]=bytes.Clone(goregular.TTF)
 if e:=saveFontScale(root,"large");e!=nil{t.Fatal(e)}
 p,e:=buildOverlayPlan(root,tmp,m);if e!=nil{t.Fatal(e)};if e=executeOverlay(tmp,p,m);e!=nil{t.Fatal(e)}
 if e=saveFontScale(root,"small");e!=nil{t.Fatal(e)}
 p,e=buildOverlayPlan(root,tmp,m);if e!=nil{t.Fatal(e)};if e=executeOverlay(tmp,p,m);e!=nil{t.Fatal(e)}
 expected,e:=stockFontBytes(bytes.Clone(goregular.TTF),"small");if e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(filepath.Join(tmp,"font.ttf"));if e!=nil||!bytes.Equal(b,expected){t.Fatal("wrong baseline",e)}
 if e=saveFontScale(root,"");e!=nil{t.Fatal(e)}
 p,e=buildOverlayPlan(root,tmp,m);if e!=nil{t.Fatal(e)};if e=executeOverlay(tmp,p,m);e!=nil||len(m.mounted)!=0{t.Fatal("stock not restored",e)}
}
func TestFontSizeMenuFlow(t *testing.T) {
	s, _, _ := flow(t)
	s.root = t.TempDir()
	s.home = true
	selectMenuID(t, s, menuFonts)
	selectMenuID(t, s, "font-size")
	if !s.fontScale || s.home {
		t.Fatal("font-size screen did not open")
	}
	// Default is index 2; pressing Prev moves to Large (index 1)
	s.press(keyPrev)
	s.press(keyCentre)
	id, e := selectedFontScale(s.root)
	if e != nil || id != "large" {
		t.Fatalf("saved font scale=%q err=%v, want large", id, e)
	}
	if !s.customDirty || !customPending(s.root) {
		t.Fatal("font scale selection did not mark pending")
	}
	s.press(keyReturn)
	if !s.home || s.fontScale || s.menuPage != menuFonts {
		t.Fatal("return did not go back to Fonts menu")
	}
}


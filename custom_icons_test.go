package main

import (
 "bytes"
 "image"
 "image/color"
 "image/gif"
 "image/png"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func uiNode(kind string,props []string,children ...[]byte)[]byte{
 b:=make([]byte,48);copy(b,kind)
 for _,v:=range props{b=append(b,[]byte(v)...);b=append(b,0)}
 b=append(b,0);for _,v:=range children{b=append(b,v...)};return append(b,0)
}
func indicatorLayout(rgba bool)[]byte{
 a,b:="#eeeeee","#555555";if rgba{a,b="#FFFFFF","#FFFFFF4D"}
 dots:=uiNode("slide_indicator",[]string{"name","slide_indicator1","style:normal:selected_fg_color",a,"style:normal:fg_color",b})
 other:=uiNode("label",[]string{"name","unrelated","style:normal:fg_color","#555555","tr_text","Hello"})
 return append([]byte{0x12,0x12,0x22,0x11},uiNode("window",[]string{"name","playing_page"},uiNode("view",[]string{"name","slide_view_view"},dots),other)...)
}
func TestPageDotsScopedPatch(t *testing.T){
 colors:=dotPair{"#123456","#abcdef"}
 for _,rgba:=range []bool{false,true}{
  raw:=indicatorLayout(rgba);got,e:=patchPageDots(raw,colors);if e!=nil{t.Fatal(e)}
  if len(got)!=len(raw)||!bytes.Contains(got,[]byte("#123456"))||!bytes.Contains(got,[]byte("#abcdef"))||!bytes.Contains(got,[]byte("style:normal:fg_color\x00#555555\x00tr_text\x00Hello")){t.Fatal("wrong widget or size")}
  if rgba&&!bytes.Contains(got,[]byte("#abcdef4D")){t.Fatal("alpha lost")}
  if _,e=patchPageDots(raw[:len(raw)-1],colors);e==nil{t.Fatal("truncated layout accepted")}
  changed:=bytes.Replace(raw,[]byte("slide_indicator1"),[]byte("slide_indicator2"),1);if _,e=patchPageDots(changed,colors);e==nil{t.Fatal("unknown layout accepted")}
 }
}
func TestCombinedLayoutSwitchAndRestore(t *testing.T){
 tmp,m:=overlayFixture(t)
 for _,v:=range extraPageTargets(){m.stock[v.dst]=indicatorLayout(v.key=="playing_page_stock.bin")}
 raw:=indicatorLayout(false);m.stock[pageTarget]=raw
 colors:=dotPair{"#123456","#abcdef"}
 p:=overlayPlan{};if e:=addPageOverlays(&p,tmp,m,true,&colors);e!=nil{t.Fatal(e)}
 if e:=executeOverlay(tmp,p,m);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(filepath.Join(tmp,"playing_page.bin"));if e!=nil||!bytes.Contains(b,[]byte("menu_coverflowdown"))||!bytes.Contains(b,[]byte("#123456")){t.Fatal("combined layout",e)}
 if b,e:=os.ReadFile(filepath.Join(tmp,"classic-light_playing_page.bin"));e!=nil||!bytes.Contains(b,[]byte("menu_coverflowdown")){t.Fatal("missing background on classic-light_playing_page.bin",e)}
 p=overlayPlan{};if e=addPageOverlays(&p,tmp,m,false,&colors);e!=nil{t.Fatal(e)}
 if e=executeOverlay(tmp,p,m);e!=nil{t.Fatal(e)}
 b,e=os.ReadFile(filepath.Join(tmp,"playing_page.bin"));if e!=nil||bytes.Contains(b,[]byte("menu_coverflowdown"))||!bytes.Contains(b,[]byte("#123456")){t.Fatal("background not independently restored",e)}
 p=overlayPlan{};if e=addPageOverlays(&p,tmp,m,false,nil);e!=nil{t.Fatal(e)}
 if e=executeOverlay(tmp,p,m);e!=nil||len(m.mounted)!=0{t.Fatal("stock restore",e,m.mounted)}
}
func iconPNG(t *testing.T,w,h int,c color.RGBA)[]byte{
 t.Helper();im:=image.NewRGBA(image.Rect(0,0,w,h));for y:=0;y<h;y++{for x:=0;x<w;x++{im.SetRGBA(x,y,c)}}
 var b bytes.Buffer;if e:=png.Encode(&b,im);e!=nil{t.Fatal(e)};return b.Bytes()
}
func TestRetiredIconPackCleanup(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 tmp,m:=overlayFixture(t)
 // Mock stock files and both pack libraries.
 white:=iconPNG(t,16,16,color.RGBA{255,255,255,255});red:=iconPNG(t,16,16,color.RGBA{255,0,0,255})
 for _,n:=range []string{"one.png","two.png"}{m.stock[filepath.Join(coverTargetDir,n)]=white}
 for _,v:=range []struct{pack,name string;data []byte}{{"first","one.png",red},{"second","two.png",red}}{
  dir:=filepath.Join(customDir(root,customIcons),v.pack);if e:=os.Mkdir(dir,0755);e!=nil{t.Fatal(e)};if e:=os.WriteFile(filepath.Join(dir,v.name),v.data,0600);e!=nil{t.Fatal(e)}
 }
 // Simulate a previously applied pack, then ensure the new planner
 // detaches it without activating any of the retired saved selections.
 old:=overlayPlan{};if e:=old.add("pack-one.png",red);e!=nil{t.Fatal(e)}
 if e:=executeOverlay(tmp,old,m);e!=nil{t.Fatal(e)}
 for _,n:=range []string{"first","second",""}{
  if e:=saveSelection(root,customIcons,n);e!=nil{t.Fatal(e)}
  p,e:=buildOverlayPlan(root,tmp,m);if e!=nil{t.Fatal(e)}
  if e=executeOverlay(tmp,p,m);e!=nil{t.Fatal(e)}
  if len(m.mounted)!=0{t.Fatal("retired icon mount",m.mounted)}
  if _,e=os.Stat(filepath.Join(tmp,"pack-one.png"));!os.IsNotExist(e){t.Fatal("stale source",e)}
 }
 dst:=filepath.Join(coverTargetDir,"flat_drop_highgain.png");m.stock[dst]=white
 if e:=validateIconTarget(packAsset{"flat_drop_highgain.png",red},m);e==nil{t.Fatal("colored active tile accepted")}
 if e:=validateIconTarget(packAsset{"flat_drop_highgain.png",white},m);e!=nil{t.Fatal(e)}
 if e:=validateIconTarget(packAsset{"one.png",iconPNG(t,10,10,color.RGBA{255,255,255,255})},m);e==nil{t.Fatal("mismatched dimensions accepted")}
}
func TestFullPackGIFValidation(t *testing.T){
 im:=image.NewPaletted(image.Rect(0,0,4,4),color.Palette{color.Black,color.White})
 var b bytes.Buffer
 if e:=gif.EncodeAll(&b,&gif.GIF{Image:[]*image.Paletted{im,im},Delay:[]int{10,10}});e!=nil{t.Fatal(e)}
 if e:=validatePackGIF(b.Bytes());e!=nil{t.Fatal(e)}
 if e:=validatePackGIF(b.Bytes()[:b.Len()-2]);e==nil{t.Fatal("truncated second frame accepted")}
 g:=&gif.GIF{};for i:=0;i<65;i++{g.Image=append(g.Image,im);g.Delay=append(g.Delay,10)}
 b.Reset();if e:=gif.EncodeAll(&b,g);e!=nil{t.Fatal(e)};if e:=validatePackGIF(b.Bytes());e==nil{t.Fatal("frame cap ignored")}
}
func TestIndependentDotsSelection(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 dir:=filepath.Join(customDir(root,customIcons),"colors");if e:=os.Mkdir(dir,0755);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"dots.txt"),[]byte("#123456\n#abcdef\n"),0600);e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customDots);e!=nil||n!=""{t.Fatal(n,e)}
 if e:=saveSelection(root,customIcons,"colors");e!=nil{t.Fatal(e)}
 p,e:=selectedDots(root,dotsFollow,"colors");if e!=nil||p.active!="#123456"{t.Fatal(p,e)}
 if e=saveSelection(root,customDots,"Cobalt");e!=nil{t.Fatal(e)}
 if e=saveSelection(root,customDots,"Pack: colors");e!=nil{t.Fatal(e)}
 if e=saveSelection(root,customDots,"");e!=nil{t.Fatal(e)}
 n,e:=selected(root,customDots);if e!=nil||n!=""{t.Fatal("stock override",n,e)}
 if p,e=selectedDots(root,n,"colors");e!=nil||p!=nil{t.Fatal("pack overrode explicit stock",p,e)}
 if !strings.Contains(strings.Join(dotItems(root),","),"Pack: colors"){t.Fatal("pack missing")}
}

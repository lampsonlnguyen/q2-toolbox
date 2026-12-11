package main

import (
 "bytes"
 "image"
 "image/color"
 "image/jpeg"
 "image/png"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func putPicture(t *testing.T,path string,b []byte){
 t.Helper();if e:=os.MkdirAll(filepath.Dir(path),0755);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(path,b,0644);e!=nil{t.Fatal(e)}
}
func pictureFixture(t *testing.T,root string,k customKind)string{
 t.Helper();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 im:=image.NewRGBA(image.Rect(0,0,40,30))
 for y:=0;y<30;y++{for x:=0;x<40;x++{im.SetRGBA(x,y,color.RGBA{uint8(x*4),uint8(y*5),90,255})}}
 var b bytes.Buffer;if e:=png.Encode(&b,im);e!=nil{t.Fatal(e)}
 name:="sample.png";putPicture(t,filepath.Join(customDir(root,k),name),b.Bytes())
 if e:=saveSelection(root,k,name);e!=nil{t.Fatal(e)};return name
}
func TestNativeLogoApplyRestore(t *testing.T){
 root,data:=t.TempDir(),t.TempDir()
 pictureFixture(t,root,customLogo)
 target:=filepath.Join(root,"Q2Pod","boot","boot-logo.jpg")
 original:=[]byte("original logo");putPicture(t,target,original)
 flash:=filepath.Join(data,"boot-logo.jpg");putPicture(t,flash,[]byte("firmware copy"))
 p,e:=prepareNativePictures(root,data);if e!=nil||p.logo==nil{t.Fatal("prepare",e)}
 if e=applyCardPicture(*p.logo);e!=nil{t.Fatal(e)}
 got,e:=os.ReadFile(target);if e!=nil{t.Fatal(e)}
 cfg,e:=jpeg.DecodeConfig(bytes.NewReader(got));if e!=nil||cfg.Width!=320||cfg.Height!=375{t.Fatal(cfg,e)}
 if got,e=os.ReadFile(flash);e!=nil||string(got)!="firmware copy"{t.Fatal("firmware owns logo sync",e)}
 if e=saveSelection(root,customLogo,"");e!=nil{t.Fatal(e)}
 p,e=prepareNativePictures(root,data);if e!=nil||p.logo==nil{t.Fatal(e)}
 if e=applyCardPicture(*p.logo);e!=nil{t.Fatal(e)}
 if got,e=os.ReadFile(target);e!=nil||!bytes.Equal(got,original){t.Fatal("restore",e)}
}
func TestNativeLogoAbsentAndExternalConflict(t *testing.T){
 root,data:=t.TempDir(),t.TempDir();pictureFixture(t,root,customLogo)
 p,e:=prepareNativePictures(root,data);if e!=nil{t.Fatal(e)}
 if e=applyCardPicture(*p.logo);e!=nil{t.Fatal(e)}
 if e=saveSelection(root,customLogo,"");e!=nil{t.Fatal(e)}
 p,e=prepareNativePictures(root,data);if e!=nil{t.Fatal(e)}
 if e=applyCardPicture(*p.logo);e!=nil{t.Fatal(e)}
 if _,e=os.Stat(p.logo.target);!os.IsNotExist(e){t.Fatal("prior absence",e)}
 pictureFixture(t,root,customLogo);p,e=prepareNativePictures(root,data);if e!=nil{t.Fatal(e)}
 if e=applyCardPicture(*p.logo);e!=nil{t.Fatal(e)}
 putPicture(t,p.logo.target,[]byte("external"))
 if _,e=prepareNativePictures(root,data);e==nil{t.Fatal("external change accepted")}
}
func nativeThemeFixture(t *testing.T,root,data,id,base,index string)string{
 t.Helper();dir:=filepath.Join(root,"Q2Pod","themes",id)
 theme:=[]byte("q2theme 1\nname Test Theme\nbase "+base+"\nend\n")
 putPicture(t,filepath.Join(dir,"theme.txt"),theme)
 putPicture(t,filepath.Join(data,"q2pod-theme.pick"),theme)
 putPicture(t,filepath.Join(data,"config.ini"),[]byte("[IPOD]\nTHEME="+index+"\nTHEME_ID="+id+"\n"))
 return dir
}
func TestNativeBackdropApplyRestore(t *testing.T){
 for _,base:=range []struct{name,index string}{{"Minimal","0"},{"Modern","2"},{"Compact","4"}}{t.Run(base.name,func(t *testing.T){
  root,data:=t.TempDir(),t.TempDir();pictureFixture(t,root,customBackdrop)
  dir:=nativeThemeFixture(t,root,data,"testtheme",base.name,base.index)
  card,flash:=filepath.Join(dir,"backdrop.png"),filepath.Join(data,backdropNativeName)
  orig:=[]byte("previous backdrop");putPicture(t,card,orig);putPicture(t,flash,orig)
  putPicture(t,filepath.Join(dir,"bar.png"),[]byte("unrelated"))
  config,_:=os.ReadFile(filepath.Join(data,"config.ini"))
  p,e:=prepareNativePictures(root,data);if e!=nil||p.backdrop==nil{t.Fatal("prepare",e)}
  if e=applyNativeBackdrop(root,data,p);e!=nil{t.Fatal(e)}
  a,e:=os.ReadFile(card);if e!=nil{t.Fatal(e)};b,e:=os.ReadFile(flash);if e!=nil||!bytes.Equal(a,b){t.Fatal("native copies differ",e)}
  cfg,e:=png.DecodeConfig(bytes.NewReader(a));if e!=nil||cfg.Width!=375||cfg.Height!=320||len(a)>131072||a[24]!=8||a[25]!=2||a[28]!=0{t.Fatal("invalid firmware PNG",cfg,e)}
  if e=saveSelection(root,customBackdrop,"");e!=nil{t.Fatal(e)}
  p,e=prepareNativePictures(root,data);if e!=nil{t.Fatal(e)}
  if e=applyNativeBackdrop(root,data,p);e!=nil{t.Fatal(e)}
  for _,path:=range []string{card,flash}{if b,e=os.ReadFile(path);e!=nil||!bytes.Equal(b,orig){t.Fatal("restore",path,e)}}
  if b,e=os.ReadFile(filepath.Join(data,"config.ini"));e!=nil||!bytes.Equal(b,config){t.Fatal("config changed",e)}
  if b,e=os.ReadFile(filepath.Join(dir,"bar.png"));e!=nil||string(b)!="unrelated"{t.Fatal("unrelated asset changed",e)}
 })}
}
func TestNativeBackdropThemeConflict(t *testing.T){
 root,data:=t.TempDir(),t.TempDir();pictureFixture(t,root,customBackdrop)
 if _,e:=prepareNativePictures(root,data);e==nil{t.Fatal("missing theme accepted")}
 dir:=nativeThemeFixture(t,root,data,"first","Modern","2")
 p,e:=prepareNativePictures(root,data);if e!=nil{t.Fatal(e)}
 if e=applyNativeBackdrop(root,data,p);e!=nil{t.Fatal(e)}
 nativeThemeFixture(t,root,data,"second","Modern","2")
 if _,e=prepareNativePictures(root,data);e==nil||!strings.Contains(e.Error(),"first"){t.Fatal("theme scope",e)}
 if _,e=os.Stat(filepath.Join(dir,"backdrop.png"));e!=nil{t.Fatal("original theme modified unexpectedly",e)}
}
func TestCardPictureInterruptedReceipt(t *testing.T){
 dir:=t.TempDir();p:=cardPicturePlan{filepath.Join(dir,"picture"),filepath.Join(dir,"receipt.json"),128,[]byte("next")}
 putPicture(t,p.target,[]byte("original"))
 if e:=applyCardPicture(p);e!=nil{t.Fatal(e)}
 r,exists,e:=loadCardPictureReceipt(p.receipt,p.limit);if e!=nil||!exists{t.Fatal(e)}
 hash:=pictureHash([]byte("interrupted"));r.Pending=&hash
 if e=writeCardPictureReceipt(p.receipt,r);e!=nil{t.Fatal(e)}
 putPicture(t,p.target,[]byte("interrupted"))
 p.data=nil;if e=applyCardPicture(p);e!=nil{t.Fatal(e)}
 if b,e:=os.ReadFile(p.target);e!=nil||string(b)!="original"{t.Fatal("interrupted restore",e)}
}

func TestRetiredBackdropIgnoredByProductionPlan(t *testing.T){
 root,data:=t.TempDir(),t.TempDir();pictureFixture(t,root,customBackdrop)
 // A retired backdrop must not block applying other features when no
 // native theme is selected or its previous asset is no longer available.
 p,e:=prepareNativePicturesScoped(root,data,false)
 if e!=nil||p.backdrop!=nil{t.Fatal("retired backdrop planned",e)}
}

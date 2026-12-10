package main

import (
 "bytes"
 "errors"
 "fmt"
 "image"
 "image/gif"
 "image/jpeg"
 "image/png"
 "os"
 "path/filepath"
 "regexp"
 "strings"
)

const (
 customCJK customKind = "cjk-fonts"
 customLogo customKind = "boot-logos"
 customBackdrop customKind = "backdrops"
 customIcons customKind = "icons"
 customCharging customKind = "charging"
 customLang customKind = "lang"
)
var allCustomKinds = []customKind{customFont,customBG,customCover,customCJK,customLogo,customBackdrop,customIcons,customCharging,customLang}
var assetNameRE=regexp.MustCompile(`^[A-Za-z0-9_-]+\.(png|gif)$`)
var languageNameRE=regexp.MustCompile(`^[a-z][a-z0-9_-]{0,30}\.tsv$`)
var dotColorRE=regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func packKind(k customKind)bool{return k==customIcons||k==customCharging}
func imageKind(k customKind)bool{return k==customBG||k==customCover||k==customLogo||k==customBackdrop}
func customTitle(k customKind)string{
 switch k{case customFont:return "Fonts";case customBG:return "Now Playing Backgrounds";case customCover:return "Default Album Art";case customCJK:return "CJK Fonts";case customLogo:return "Static Boot Logo";case customBackdrop:return "List Background";case customIcons:return "Icon Packs";case customCharging:return "Charging Animation";case customLang:return "Languages"};return string(k)
}
func pngRGB(im image.Image,w,h int)([]byte,error){
 // An opaque RGBA image is encoded by Go as RGB PNG.
 scaled:=backgroundScale(im,w,h)
 for i:=3;i<len(scaled.Pix);i+=4{scaled.Pix[i]=255}
 var b bytes.Buffer
 if e:=png.Encode(&b,scaled);e!=nil{return nil,e}
 if b.Len()>131072{return nil,errors.New("PNG exceeds 128 KB; simplify the image")}
 return b.Bytes(),nil
}
func logoJPEG(im image.Image)([]byte,error){
 // Landscape artwork is rotated clockwise for the physical portrait panel.
 var scaled *image.RGBA
 if im.Bounds().Dx()>im.Bounds().Dy(){
  src:=backgroundScale(im,375,320);scaled=image.NewRGBA(image.Rect(0,0,320,375))
  for y:=0;y<320;y++{for x:=0;x<375;x++{scaled.Set(319-y,x,src.At(x,y))}}
 }else{scaled=backgroundScale(im,320,375)}
 var b bytes.Buffer
 if e:=jpeg.Encode(&b,scaled,&jpeg.Options{Quality:90});e!=nil{return nil,e}
 if b.Len()>512*1024{return nil,errors.New("Boot logo exceeds 512 KB")}
 return b.Bytes(),nil
}
func readDots(path string)([]string,error){
 b,e:=customRead(path,64);if e!=nil{return nil,e}
 lines:=strings.Fields(string(b));if len(lines)!=2||!dotColorRE.MatchString(lines[0])||!dotColorRE.MatchString(lines[1]){return nil,errors.New("dots.txt needs two #RRGGBB colors")}
 return lines,nil
}
type packAsset struct{name string; data []byte}
func packAssets(root string,k customKind,n string)([]packAsset,error){
 if !customName(k,n){return nil,errors.New("Invalid pack name")}
 dir:=filepath.Join(customDir(root,k),n);st,e:=os.Lstat(dir);if e!=nil{return nil,e};if !st.IsDir(){return nil,errors.New("Invalid pack directory")}
 entries,e:=os.ReadDir(dir);if e!=nil{return nil,e};if len(entries)>513{return nil,errors.New("Pack exceeds 512 assets")}
 out:=[]packAsset{};total:=0
 for _,entry:=range entries{
  name:=entry.Name();if k==customIcons&&name=="dots.txt"{if _,e:=readDots(filepath.Join(dir,name));e!=nil{return nil,e};continue}
  if !assetNameRE.MatchString(name)||!entry.Type().IsRegular(){return nil,fmt.Errorf("Invalid pack asset: %s",name)}
  if k==customCharging{valid:=false;for i:=1;i<=12;i++{if name==fmt.Sprintf("big_charge%d.png",i){valid=true}};if !valid{return nil,errors.New("Unexpected charging frame")}}
  b,e:=customRead(filepath.Join(dir,name),1024*1024);if e!=nil{return nil,e}
  cfg,format,e:=image.DecodeConfig(bytes.NewReader(b));if e!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>1024||cfg.Height>1024||format!=strings.TrimPrefix(filepath.Ext(name),"."){return nil,fmt.Errorf("Invalid image: %s",name)}
  if k==customCharging&&(cfg.Width!=190||cfg.Height!=190){return nil,errors.New("Charging frames must be 190x190")}
  // Fully decode PNG or the first GIF frame, with bounded dimensions.
  if format=="gif"{_,e=gif.Decode(bytes.NewReader(b))}else{_,e=png.Decode(bytes.NewReader(b))};if e!=nil{return nil,e}
  total+=len(b);if total>16*1024*1024{return nil,errors.New("Pack exceeds 16 MiB")}
  out=append(out,packAsset{name,b})
 }
 if k==customCharging&&len(out)!=12{return nil,errors.New("Charging pack needs all 12 frames")}
 if len(out)==0{if k!=customIcons{return nil,errors.New("Empty pack")};if _,e:=readDots(filepath.Join(dir,"dots.txt"));e!=nil{return nil,errors.New("Empty icon pack")}}
 return out,nil
}
func validateExtra(root string,k customKind,n string)error{
 if packKind(k){_,e:=packAssets(root,k,n);return e}
 b,e:=customRead(filepath.Join(customDir(root,k),n),assetLimit);if e!=nil{return e}
 switch k{
 case customCJK:return fontData(b)
 case customLang:
  if len(b)>1024*1024||!languageNameRE.MatchString(n)||!bytes.Contains(b,[]byte("\t"))||bytes.Contains(b,[]byte{0}){return errors.New("Invalid language TSV")};return nil
 case customLogo,customBackdrop:
  im,e:=backgroundImage(b);if e!=nil{return e};if k==customLogo{_,e=logoJPEG(im)}else{_,e=pngRGB(im,375,320)};return e
 }
 return errors.New("Unsupported customization")
}
// Export normalized assets to the app directory for later firmware integration.
// This does not claim to activate firmware assets or overwrite system settings.
func prepareExtra(root string,k customKind,n string)error{
 if n==""{return nil}
 if e:=validateExtra(root,k,n);e!=nil{return e}
 if k!=customLogo&&k!=customBackdrop{return nil}
 b,e:=customRead(filepath.Join(customDir(root,k),n),assetLimit);if e!=nil{return e}
 im,e:=backgroundImage(b);if e!=nil{return e}
 var out []byte;name:="backdrop.png"
 if k==customLogo{out,e=logoJPEG(im);name="boot-logo.jpg"}else{out,e=pngRGB(im,375,320)};if e!=nil{return e}
 dir:=filepath.Join(customBase(root),"prepared");if e=safeDir(dir);e!=nil{return e}
 return atomicFile(filepath.Join(dir,name),out)
}

package main

import (
 "bytes"
 "errors"
 "fmt"
 "image"
 "image/color"
 "image/gif"
 "image/png"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "unicode/utf8"
)

const customDots customKind="page-indicators"
const dotsFollow="Follow Icon Pack"
type dotPair struct{ active,inactive string }
var dotPresets=[]struct{name string; colors dotPair}{
 {"White",dotPair{"#eeeeee","#555555"}},
 {"Cobalt",dotPair{"#4488ff","#31466a"}},
 {"Crimson",dotPair{"#ff3860","#663340"}},
 {"Amber",dotPair{"#ffbc45","#66512d"}},
 {"Green",dotPair{"#72d66a","#335e35"}},
}
func dotName(n string)bool{
 if n==dotsFollow{return true}
 for _,v:=range dotPresets{if n==v.name{return true}}
 if p,ok:=strings.CutPrefix(n,"Pack: ");ok{return customName(customIcons,p)}
 return false
}
func dotItems(root string)[]string{
 out:=[]string{"",dotsFollow}
 for _,p:=range dotPresets{out=append(out,p.name)}
 for _,p:=range listCustomAssets(root,customIcons){if p==""{continue};if _,e:=packDots(root,p);e==nil{out=append(out,"Pack: "+p)}}
 return out
}
func packDots(root,n string)(*dotPair,error){
 dir,e:=customAssetPath(root,customIcons,n);if e!=nil{return nil,e}
 v,e:=readDots(filepath.Join(dir,"dots.txt"));if e!=nil{return nil,e}
 return &dotPair{v[0],v[1]},nil
}
func selectedDots(root,n,pack string)(*dotPair,error){
 if n==""{return nil,nil}
 if n==dotsFollow{if pack==""{return nil,nil};p,e:=packDots(root,pack);if os.IsNotExist(e){return nil,nil};return p,e}
 for _,v:=range dotPresets{if n==v.name{p:=v.colors;return &p,nil}}
 if p,ok:=strings.CutPrefix(n,"Pack: ");ok{return packDots(root,p)}
 return nil,errors.New("Unknown page indicator preset")
}
func dotsPreview(p *dotPair,bg color.RGBA)*image.RGBA{
 im:=image.NewRGBA(image.Rect(0,0,128,98))
 for y:=0;y<98;y++{for x:=0;x<128;x++{im.SetRGBA(x,y,bg)}}
 if p==nil{return im}
 parse:=func(s string)color.RGBA{v,_:=strconv.ParseUint(s[1:],16,24);return rgb(uint32(v))}
 for i,x:=range []int{40,64,88}{c:=parse(p.inactive);if i==1{c=parse(p.active)};for y:=43;y<=55;y++{for a:=x-6;a<=x+6;a++{if (a-x)*(a-x)+(y-49)*(y-49)<=36{im.SetRGBA(a,y,c)}}}}
 return im
}

// Walk AWTK's real serialized widget tree (tools/ipod.py decode).
// Mutate only exact color property values inside the named indicator.
func patchPageDots(raw []byte,p dotPair)([]byte,error){
 if !dotColorRE.MatchString(p.active)||!dotColorRE.MatchString(p.inactive){return nil,errors.New("Invalid dot colors")}
 if len(raw)<54||len(raw)>262144||!bytes.Equal(raw[:4],[]byte{0x12,0x12,0x22,0x11}){return nil,errors.New("Unsupported AWTK layout")}
 out:=bytes.Clone(raw);i,nodes,found,active,inactive:=4,0,0,0,0
 read:=func()(string,int,error){if i>=len(raw){return "",0,errors.New("Truncated property")};j:=bytes.IndexByte(raw[i:],0);if j<0||j>8192{return "",0,errors.New("Invalid property string")};start:=i;i+=j+1;if !utf8.Valid(raw[start:i-1]){return "",0,errors.New("Invalid property UTF-8")};return string(raw[start:i-1]),start,nil}
 type property struct{k,v string; offset int}
 var walk func(int)error
 walk=func(depth int)error{
  nodes++;if depth>48||nodes>2048||i+48>len(raw){return errors.New("Invalid widget tree bounds")}
  kind:=raw[i:i+32];end:=bytes.IndexByte(kind,0);if end<1{return errors.New("Invalid widget type")}
  for _,c:=range kind[:end]{if c<32||c>126{return errors.New("Invalid widget type")}}
  i+=48;name:="";props:=[]property{};seen:=map[string]bool{}
  for i<len(raw)&&raw[i]!=0{
   k,_,e:=read();if e!=nil{return e};v,at,e:=read();if e!=nil{return e}
   if seen[k]||len(props)>512{return errors.New("Invalid widget properties")};seen[k]=true
   if k=="name"{name=v};props=append(props,property{k,v,at})
  }
  if i>=len(raw){return errors.New("Missing property terminator")};i++
  if name=="slide_indicator1"{
   found++;if string(kind[:end])!="slide_indicator"{return errors.New("Unexpected page indicator type")}
   for _,v:=range props{
    value:="";if strings.HasPrefix(v.k,"style:")&&strings.HasSuffix(v.k,":selected_fg_color"){value=p.active;active++}else if strings.HasPrefix(v.k,"style:")&&strings.HasSuffix(v.k,":fg_color"){value=p.inactive;inactive++}
    if value!=""{
     // Both firmware layouts use RGB or RGBA. Preserve the existing alpha.
     if len(v.v)!=7&&len(v.v)!=9{return errors.New("Unexpected page indicator color length")}
     if !dotColorRE.MatchString(v.v[:7]){return errors.New("Unexpected page indicator color")}
     if len(v.v)==9{if _,e:=strconv.ParseUint(v.v[7:],16,8);e!=nil{return errors.New("Invalid indicator alpha")}}
     copy(out[v.offset:v.offset+7],value)
    }
   }
  }
  for i<len(raw)&&raw[i]!=0{if e:=walk(depth+1);e!=nil{return e}}
  if i>=len(raw){return errors.New("Missing child terminator")};i++;return nil
 }
 if e:=walk(0);e!=nil{return nil,e}
 if i!=len(raw)||found!=1||active==0||inactive==0{return nil,errors.New("Page indicator layout not recognized")}
 return out,nil
}

// Bound all GIF image descriptors before DecodeAll can allocate frames.
func validatePackGIF(b []byte)error{
 cfg,e:=gif.DecodeConfig(bytes.NewReader(b));if e!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>1024||cfg.Height>1024||len(b)<14{return errors.New("Invalid GIF")}
 i:=13;if b[10]&128!=0{i+=3<<(int(b[10]&7)+1)}
 frames,pixels:=0,0
 for i<len(b){
  switch b[i]{
  case 0x3b:
   if frames<1||i!=len(b)-1{return errors.New("Invalid GIF trailer")}
   _,e=gif.DecodeAll(bytes.NewReader(b));return e
  case 0x21:if i+2>=len(b){return errors.New("Truncated GIF extension")};i+=2
  case 0x2c:
   if i+10>=len(b){return errors.New("Truncated GIF frame")}
   x,y:=int(b[i+1])+256*int(b[i+2]),int(b[i+3])+256*int(b[i+4]);w,h:=int(b[i+5])+256*int(b[i+6]),int(b[i+7])+256*int(b[i+8])
   if w<1||h<1||x+w>cfg.Width||y+h>cfg.Height{return errors.New("GIF frame outside canvas")}
   frames++;pixels+=w*h;if frames>64||pixels>4*1024*1024{return errors.New("GIF frame memory limit")}
   flags:=b[i+9];i+=10;if flags&128!=0{i+=3<<(int(flags&7)+1)};i++
  default:return errors.New("Invalid GIF block")
  }
  for{if i>=len(b){return errors.New("Truncated GIF data")};n:=int(b[i]);i++;if n==0{break};i+=n}
 }
 return errors.New("Missing GIF trailer")
}
func validateIconTarget(a packAsset,ops overlayOps)error{
 dst:=filepath.Join(coverTargetDir,a.name)
 if e:=ops.check(dst);e!=nil{return fmt.Errorf("Icon %s has no compatible stock target: %w",a.name,e)}
 old,e:=ops.read(dst,1024*1024);if e!=nil{return e}
 cfg,format,e:=image.DecodeConfig(bytes.NewReader(a.data));if e!=nil{return e}
 stock,sformat,e:=image.DecodeConfig(bytes.NewReader(old));if e!=nil||format!=sformat||cfg.Width!=stock.Width||cfg.Height!=stock.Height{return fmt.Errorf("Icon %s must match stock dimensions and format",a.name)}
 if a.name=="bar.png"&&(cfg.Width!=375||cfg.Height!=30){return errors.New("bar.png must be 375x30")}
 // Active quick-settings tiles are white for contrast on the accent circle.
 if strings.HasPrefix(a.name,"flat_drop_")&&(strings.Contains(a.name,"open")||a.name=="flat_drop_highgain.png"||a.name=="flat_drop_usbaudio.png"){
  if format!="png"{return errors.New("Active quick-settings icon must be PNG")}
  im,e:=png.Decode(bytes.NewReader(a.data));if e!=nil{return e}
  for y:=im.Bounds().Min.Y;y<im.Bounds().Max.Y;y++{for x:=im.Bounds().Min.X;x<im.Bounds().Max.X;x++{c:=color.NRGBAModel.Convert(im.At(x,y)).(color.NRGBA);if c.A>0&&(c.R!=255||c.G!=255||c.B!=255){return fmt.Errorf("Active quick-settings icon %s must be white",a.name)}}}
 }
 return nil
}

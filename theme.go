package main
import("image";"image/color";"strconv";"strings")
var themeStyle="modern"
var titleRamp [32]color.RGBA
func applyTheme(value string){
 f:=strings.Fields(value);if len(f)<7{return}
 if f[0]!="modern"&&f[0]!="minimal"&&f[0]!="classic"{return}
 n:=7;if f[0]=="classic"{n=71};if len(f)<n{return}
 c:=make([]color.RGBA,n-1)
 for i:=1;i<n;i++{v,e:=strconv.ParseUint(f[i],16,24);if e!=nil||len(f[i])!=6{return};c[i-1]=color.RGBA{uint8(v>>16),uint8(v>>8),uint8(v),255}}
 themeStyle=f[0];bg=c[0];panel=mixColor(c[0],c[1],1,3);ink=c[2];muted=c[3];accent=c[4];selected=mixColor(c[0],c[4],1,5)
 if themeStyle=="minimal"{panel=bg;selected=bg}
 if themeStyle=="classic"{copy(titleRamp[:],c[6:38])}
}
func mixColor(a,b color.RGBA,n,d int)color.RGBA{return color.RGBA{uint8((int(a.R)*(d-n)+int(b.R)*n)/d),uint8((int(a.G)*(d-n)+int(b.G)*n)/d),uint8((int(a.B)*(d-n)+int(b.B)*n)/d),255}}
func header(im *image.RGBA,title string){headerRaw(im,tr(title))}
func headerRaw(im *image.RGBA,title string){
 if themeStyle=="classic"{for y:=0;y<36;y++{rect(im,0,y,375,1,titleRamp[y*32/36])}}
 x:=60;if title==tr("WALLPAPERS"){x=18};rawLabel(im,x,15,2,365,title,ink)
 rect(im,12,36,351,1,accent)
}

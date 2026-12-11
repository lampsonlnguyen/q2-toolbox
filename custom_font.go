package main

import (
 "encoding/binary"
 "errors"
 "fmt"
 "image"
 "image/color"
 "strings"
 "golang.org/x/image/font"
 "golang.org/x/image/font/opentype"
 "golang.org/x/image/font/sfnt"
 "golang.org/x/image/math/fixed"
)
const cjkFontLimit=16*1024*1024
func customAssetLimit(k customKind)int{if k==customCJK{return cjkFontLimit};return assetLimit}
func fontKind(k customKind)bool{return assetSpecs[k].class==classFont}
func previewKind(k customKind)bool{return imageKind(k)||fontKind(k)||k==customDots}
// Validate firmware's TrueType contract before using the Go parser.
// Trusted fonts only: this is not proof that every glyph is safe for stb.
func validatedFont(k customKind,b []byte)(*sfnt.Font,error){
 bad:=func(s string)(*sfnt.Font,error){return nil,errors.New(s)}
 if len(b)<12||len(b)>customAssetLimit(k){return bad("Invalid font size")}
 v:=binary.BigEndian.Uint32(b);if v!=0x10000&&v!=0x74727565{return bad("Use TrueType TTF, not CFF/OTF/TTC")}
 n:=int(binary.BigEndian.Uint16(b[4:]));limit:=256;if k==customCJK{limit=64}
 if n<1||n>limit||12+16*n>len(b){return bad("Invalid font directory")}
 tables:=map[string][]byte{}
 for i:=0;i<n;i++{
  r:=b[12+16*i:];tag:=string(r[:4]);off,size:=uint64(binary.BigEndian.Uint32(r[8:])),uint64(binary.BigEndian.Uint32(r[12:]))
  if off+size>uint64(len(b))||off<uint64(12+16*n){return bad("Invalid font table bounds")}
  if _,ok:=tables[tag];ok{return bad("Duplicate font table")}
  tables[tag]=b[int(off):int(off+size)]
 }
 for tag,min:=range map[string]int{"head":54,"hhea":36,"maxp":6,"cmap":4,"hmtx":4,"loca":2,"glyf":1}{if len(tables[tag])<min{return bad("Missing or truncated "+tag)}}
 if _,ok:=tables["CFF "];ok{return bad("CFF fonts unsupported")};if _,ok:=tables["CFF2"];ok{return bad("CFF fonts unsupported")}
 hhea,head,maxp,cmap:=tables["hhea"],tables["head"],tables["maxp"],tables["cmap"]
 line:=int(int16(binary.BigEndian.Uint16(hhea[4:])))-int(int16(binary.BigEndian.Uint16(hhea[6:])))
 if line<256{return bad("Invalid font line metrics")}
 units:=binary.BigEndian.Uint16(head[18:]);if units<16||units>16384{return bad("Invalid units per em")}
 glyphs,metrics:=int(binary.BigEndian.Uint16(maxp[4:])),int(binary.BigEndian.Uint16(hhea[34:]))
 if glyphs<1||metrics<1||metrics>glyphs||len(tables["hmtx"])<metrics*4+(glyphs-metrics)*2{return bad("Invalid glyph metrics")}
 count:=int(binary.BigEndian.Uint16(cmap[2:]));if count<1||4+8*count>len(cmap){return bad("Invalid character map")}
 for i:=0;i<count;i++{o:=uint64(binary.BigEndian.Uint32(cmap[4+8*i+4:]));if o+2>uint64(len(cmap)){return bad("Invalid character map offset")}}
 loca:=tables["loca"];format:=binary.BigEndian.Uint16(head[50:]);step:=2;if format==1{step=4}else if format!=0{return bad("Invalid glyph offset format")}
 if len(loca)<(glyphs+1)*step{return bad("Truncated glyph offsets")}
 var prev uint64
 for i:=0;i<=glyphs;i++{var off uint64;if step==2{off=uint64(binary.BigEndian.Uint16(loca[i*step:]))*2}else{off=uint64(binary.BigEndian.Uint32(loca[i*step:]))};if off<prev||off>uint64(len(tables["glyf"])){return bad("Invalid glyph offsets")};prev=off}
 f,e:=sfnt.Parse(b);if e!=nil{return nil,fmt.Errorf("TrueType parser: %w",e)};return f,nil
}
func fontData(b []byte)error{_,e:=validatedFont(customFont,b);return e}
func validateFontBytes(k customKind,b []byte)error{_,e:=validatedFont(k,b);return e}
type fontPreviewResult struct{ image *image.RGBA; coverage string }
func makeFontPreview(k customKind,b []byte,bg,ink color.RGBA)(out fontPreviewResult,err error){
 defer func(){if recover()!=nil{out=fontPreviewResult{};err=errors.New("Could not render font preview")}}()
 f,e:=validatedFont(k,b);if e!=nil{return out,e}
 face,e:=opentype.NewFace(f,&opentype.FaceOptions{Size:17,DPI:72,Hinting:font.HintingNone});if e!=nil{return out,e};defer face.Close()
 lines:=[]string{"Aa 123 Việt","中文 日本語","한글 漢字"}
 if k==customCJK{lines=[]string{"中文 日本語","한글 漢字","Aa 123 Việt"}}
 im:=image.NewRGBA(image.Rect(0,0,128,98))
 for y:=0;y<98;y++{for x:=0;x<128;x++{im.SetRGBA(x,y,bg)}}
 drawer:=font.Drawer{Dst:im,Src:image.NewUniform(ink),Face:face}
 var buf sfnt.Buffer;total,found:=0,0
 for i,line:=range lines{
  var display strings.Builder
  for _,r:=range line{if r==' '{display.WriteRune(r);continue};total++;id,e:=f.GlyphIndex(&buf,r);if e!=nil{return out,e};if id!=0{found++;display.WriteRune(r)}else{display.WriteRune('□')}}
  txt:=display.String();w:=drawer.MeasureString(txt).Ceil();x:=(128-w)/2;if x<2{x=2}
  drawer.Dot=fixed.P(x,24+i*28);drawer.DrawString(txt)
 }
 out.image=im;out.coverage=fmt.Sprintf("Sample glyphs %d/%d",found,total);return out,nil
}

package main

import (
 "bytes"
 "encoding/binary"
 "io"
 "os"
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
func customAssetLimit(k customKind)int{if fontKind(k){return fontAssetLimit};return assetLimit}
func fontKind(k customKind)bool{return assetSpecs[k].class==classFont}
func previewKind(k customKind)bool{return imageKind(k)||fontKind(k)||k==customDots}
// Validate firmware's TrueType contract before using the Go parser.
// Trusted fonts only: this is not proof that every glyph is safe for stb.
func openFontSource(path string,limit int64)(*os.File,int64,error){
 st,e:=os.Lstat(path);if e!=nil{return nil,0,e};if !st.Mode().IsRegular()||st.Size()<12||st.Size()>limit{return nil,0,errors.New("Invalid font file size")}
 f,e:=os.Open(path);if e!=nil{return nil,0,e};actual,e:=f.Stat();if e!=nil||!os.SameFile(st,actual)||actual.Size()!=st.Size(){f.Close();return nil,0,errors.New("Font source changed")}
 return f,st.Size(),nil
}
// checkFontBytes checks b as checkFontReader does; the parsed face is nil when only
// the Go parser (previews) can't read it.
func checkFontBytes(k customKind,b []byte)(*sfnt.Font,fontMetrics,error){
 f,m,e:=validatedFontReader(k,bytes.NewReader(b),int64(len(b)));if e==nil&&m.cap==0{m.cap=capHeight(b)};return f,m,e
}
func validatedFont(k customKind,b []byte)(*sfnt.Font,error){
 f,_,e:=checkFontBytes(k,b);return f,e
}
// validatedFontReader checks what the firmware's stb_truetype reads (q2-pod
// sfnt_whole) and more. The Go parser is only for previews: a font it can't
// read (some GPOS tables) is still a valid font, returned with a nil face.
func validatedFontReader(k customKind,r io.ReaderAt,size int64)(*sfnt.Font,fontMetrics,error){
 var metrics fontMetrics
 bad:=func(s string)(*sfnt.Font,fontMetrics,error){return nil,metrics,errors.New(s)}
 if size<12||size>int64(customAssetLimit(k)){return bad("Invalid font size")}
 read:=func(off,n int64)([]byte,error){
  if off<0||n<0||off>size||n>size-off||n>524288{return nil,errors.New("Invalid font read bounds")}
  b:=make([]byte,int(n));_,e:=r.ReadAt(b,off);return b,e
 }
 hdr,e:=read(0,12);if e!=nil{return bad("Truncated font")}
 v:=binary.BigEndian.Uint32(hdr);if v!=0x10000&&v!=0x74727565{return bad("Use TrueType TTF, not CFF/OTF/TTC")}
 n:=int(binary.BigEndian.Uint16(hdr[4:]));limit:=256;if k==customCJK{limit=64}
 if n<1||n>limit||int64(12+16*n)>size{return bad("Invalid font directory")}
 dir,e:=read(12,int64(16*n));if e!=nil{return bad("Truncated font directory")}
 type table struct{off,size int64}
 tabs:=map[string]table{}
 for i:=0;i<n;i++{
  d:=dir[16*i:];tag:=string(d[:4]);off,sz:=int64(binary.BigEndian.Uint32(d[8:])),int64(binary.BigEndian.Uint32(d[12:]))
  if off<int64(12+16*n)||off>size||sz>size-off{return bad("Invalid font table bounds")}
  if _,ok:=tabs[tag];ok{return bad("Duplicate font table")}
  tabs[tag]=table{off,sz}
 }
 for tag,min:=range map[string]int64{"head":54,"hhea":36,"maxp":6,"cmap":4,"hmtx":4,"loca":2,"glyf":1}{if tabs[tag].size<min{return bad("Missing or truncated "+tag)}}
 if _,ok:=tabs["CFF "];ok{return bad("CFF fonts unsupported")};if _,ok:=tabs["CFF2"];ok{return bad("CFF fonts unsupported")}
 head,e:=read(tabs["head"].off,54);if e!=nil{return bad("Invalid head table")}
 hhea,e:=read(tabs["hhea"].off,36);if e!=nil{return bad("Invalid hhea table")}
 maxp,e:=read(tabs["maxp"].off,6);if e!=nil{return bad("Invalid maxp table")}
 metrics=fontMetrics{units:int(binary.BigEndian.Uint16(head[18:])),asc:int(int16(binary.BigEndian.Uint16(hhea[4:]))),desc:int(int16(binary.BigEndian.Uint16(hhea[6:])))}
 if metrics.asc-metrics.desc<firmwareMinLine||metrics.units<16||metrics.units>16384{return bad("Invalid font metrics")}
 if t,ok:=tabs["OS/2"];ok&&t.size>=90{if os2,e:=read(t.off,90);e==nil&&binary.BigEndian.Uint16(os2)>=2{if c:=int(int16(binary.BigEndian.Uint16(os2[88:])));c>0{metrics.cap=c}}}
 glyphs,m:=int(binary.BigEndian.Uint16(maxp[4:])),int(binary.BigEndian.Uint16(hhea[34:]))
 if glyphs<1||m<1||m>glyphs||tabs["hmtx"].size<int64(m*4+(glyphs-m)*2){return bad("Invalid glyph metrics")}
 cmap,e:=read(tabs["cmap"].off,4);if e!=nil{return bad("Invalid cmap")}
 count:=int(binary.BigEndian.Uint16(cmap[2:]));if count<1||int64(4+8*count)>tabs["cmap"].size||count>4096{return bad("Invalid character map")}
 records,e:=read(tabs["cmap"].off+4,int64(8*count));if e!=nil{return bad("Invalid cmap records")}
 for i:=0;i<count;i++{o:=int64(binary.BigEndian.Uint32(records[8*i+4:]));if o+2>tabs["cmap"].size{return bad("Invalid character map offset")}}
 format:=binary.BigEndian.Uint16(head[50:]);step:=2;if format==1{step=4}else if format!=0{return bad("Invalid glyph offset format")}
 if tabs["loca"].size<int64((glyphs+1)*step){return bad("Truncated glyph offsets")}
 loca,e:=read(tabs["loca"].off,int64((glyphs+1)*step));if e!=nil{return bad("Invalid glyph offsets")}
 var prev uint64
 for i:=0;i<=glyphs;i++{var off uint64;if step==2{off=uint64(binary.BigEndian.Uint16(loca[i*step:]))*2}else{off=uint64(binary.BigEndian.Uint32(loca[i*step:]))};if off<prev||off>uint64(tabs["glyf"].size){return bad("Invalid glyph offsets")};prev=off}
 f,e:=sfnt.ParseReaderAt(r);if e!=nil{f=nil}
 if metrics.cap==0&&f!=nil{var buf sfnt.Buffer;if g,e:=f.GlyphIndex(&buf,'H');e==nil&&g!=0{if bb,_,e:=f.GlyphBounds(&buf,g,fixed.I(metrics.units),font.HintingNone);e==nil&&bb.Min.Y<0{metrics.cap=-bb.Min.Y.Round()}}}
 return f,metrics,nil
}
func validateFontPath(k customKind,path string)error{
 f,n,e:=openFontSource(path,int64(customAssetLimit(k)));if e!=nil{return e};defer f.Close();_,_,e=validatedFontReader(k,f,n);return e
}
func fontData(b []byte)error{_,e:=validatedFont(customFont,b);return e}
func validateFontBytes(k customKind,b []byte)error{_,e:=validatedFont(k,b);return e}
type fontPreviewResult struct{ image *image.RGBA; coverage string }
func makeFontPreview(k customKind,b []byte,bg,ink color.RGBA)(out fontPreviewResult,err error){
 f,m,e:=checkFontBytes(k,b);if e!=nil{return out,e}
 return renderValidatedFont(k,f,m,"",fitEm,0,bg,ink)
}
// errNoPreview: a valid font the preview renderer can't read. It still applies.
var errNoPreview=errors.New("No preview for this font; Centre still selects it")
// makeFontFilePreview draws path as the firmware will once sized: mode and ref as fitLine.
func makeFontFilePreview(k customKind,path,id string,mode fitMode,ref float64,bg,ink color.RGBA)(out fontPreviewResult,err error){
 defer func(){if recover()!=nil{out=fontPreviewResult{};err=errors.New("Could not render font preview")}}()
 f,n,e:=openFontSource(path,int64(customAssetLimit(k)));if e!=nil{return out,e};defer f.Close()
 parsed,m,e:=validatedFontReader(k,f,n);if e!=nil{return out,e}
 return renderValidatedFont(k,parsed,m,id,mode,ref,bg,ink)
}
func renderValidatedFont(k customKind,f *sfnt.Font,m fontMetrics,id string,mode fitMode,ref float64,bg,ink color.RGBA)(out fontPreviewResult,err error){
 defer func(){if recover()!=nil{out=fontPreviewResult{};err=errors.New("Could not render font preview")}}()
 if f==nil{return out,errNoPreview}
 if a,d,e:=fitLine(m,id,mode,ref);e!=nil{return out,e}else{m.asc,m.desc=int(a),int(d)}
 span:=m.asc-m.desc;if span<firmwareMinLine{return out,errors.New("Invalid preview metrics")}
 // Match the firmware's pixel-height scale using the staged hhea metrics.
 pointSize:=19*float64(m.units)/float64(span);if pointSize>32{pointSize=32}
 face,e:=opentype.NewFace(f,&opentype.FaceOptions{Size:pointSize,DPI:72,Hinting:font.HintingNone});if e!=nil{return out,e};defer face.Close()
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

package main

import (
 "bufio"
 "encoding/binary"
 "image"
 "image/color"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "unicode"
)

var languageLabels=map[string]string{}
var languageGlyphs []byte
const glyphStride=56
var langCode=regexp.MustCompile("^[A-Za-z_]{2,11}$")

func systemLanguage(config string)string{
 f,e:=os.Open(config);if e!=nil{return ""};defer f.Close()
 scan:=bufio.NewScanner(f);section:=false
 for scan.Scan(){
  line:=strings.TrimSpace(scan.Text())
  if strings.HasPrefix(line,"["){section=line=="[Q2POD]";continue}
  if !section{continue}
  k,v,ok:=strings.Cut(line,"=");if ok&&strings.TrimSpace(k)=="LANG"{v=strings.TrimSpace(v);if langCode.MatchString(v){return v};return ""}
 };return ""
}
func parseLabels(path string)map[string]string{
 out:=map[string]string{}
 st,e:=os.Stat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()>2*1024*1024{return out}
 f,e:=os.Open(path);if e!=nil{return out};defer f.Close()
 scan:=bufio.NewScanner(f);scan.Buffer(make([]byte,4096),64*1024)
 for scan.Scan(){
  fields:=strings.Split(scan.Text(),"\t");if len(fields)!=3||fields[0]!=fields[1]||len(fields[1])>255||len(fields[2])>255||strings.ContainsAny(fields[1]+fields[2],"%\\")||fields[2]==""{continue}
  good:=true;for _,ch:=range fields[2]{if unicode.IsControl(ch){good=false;break}};if !good{continue}
  key:=strings.ToUpper(fields[1]);if _,ok:=out[key];!ok{out[key]=fields[2]}
 };return out
}
func loadGlyphs(path string)[]byte{
 st,e:=os.Stat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()<8||st.Size()>4*1024*1024{return nil}
 b,e:=os.ReadFile(path);if e!=nil||len(b)<8||string(b[:4])!="Q2G1"||len(b[8:])%glyphStride!=0||int(binary.LittleEndian.Uint32(b[4:8]))!=len(b[8:])/glyphStride{return nil}
 data:=b[8:];last:=-1
 for i:=0;i<len(data);i+=glyphStride{cp:=int(binary.LittleEndian.Uint16(data[i:]));if cp<=last||data[i+2]==0||data[i+2]>16||data[i+23]==0||data[i+23]>16{return nil};last=cp}
 return data
}
func glyphFor(ch rune)[]byte{
 lo,hi:=0,len(languageGlyphs)/glyphStride
 for lo<hi{mid:=(lo+hi)/2;off:=mid*glyphStride;cp:=rune(binary.LittleEndian.Uint16(languageGlyphs[off:]));if cp<ch{lo=mid+1}else{hi=mid}}
 off:=lo*glyphStride;if off<len(languageGlyphs)&&rune(binary.LittleEndian.Uint16(languageGlyphs[off:]))==ch{return languageGlyphs[off:off+glyphStride]};return nil
}
func initLanguage(config string){
 languageLabels=map[string]string{}
 if exe,e:=os.Executable();e==nil{languageGlyphs=loadGlyphs(filepath.Join(filepath.Dir(exe),"ui-glyphs.bin"))}
 code:=systemLanguage(config);if code==""||strings.EqualFold(code,"en"){return}
 languageLabels=parseLabels(filepath.Join(filepath.Dir(config),"q2-lang-"+code+".tsv"))
}
func tr(s string)string{
 if t,ok:=languageLabels[strings.ToUpper(s)];ok{
  for _,ch:=range t{if ch<32||ch>126&&glyphFor(ch)==nil{return s}}
  return t
 };return s
}
func drawLocalized(im *image.RGBA,x,y,z,limit int,s string,c color.RGBA)bool{
 if len(languageGlyphs)==0{return false}
 for _,ch:=range s{if glyphFor(ch)==nil{return false}}
 height,adv,row:=10,2,3;if z>1{height,adv,row=16,23,24}
 for _,ch:=range s{
  g:=glyphFor(ch);w:=int(g[adv]);if x+w>limit{break}
  for yy:=0;yy<height;yy++{bits:=binary.LittleEndian.Uint16(g[row+yy*2:]);for xx:=0;xx<w;xx++{if bits&(1<<uint(xx))!=0{im.SetRGBA(x+xx,y+yy,c)}}}
  x+=w
 };return true
}

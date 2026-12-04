package main

import (
 "bufio"
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "encoding/binary"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "unicode"
 "unicode/utf8"
)

var languageLabels=map[string]string{}
var languageGlyphs []byte
const uiBase = "https://raw.githubusercontent.com/lampsonlnguyen/q2-books-fonts/main/ui/"
func uiDir(root string)string{return filepath.Join(root,"q2-resources","ui")}
func mediaRoot()string{if p:=os.Getenv("Q2_CARD");p!=""{return p};return "/mnt/mmc"}
const glyphRows=21 // of 16 pixels, two bits each
const glyphStride=3+4*glyphRows
var langCode=regexp.MustCompile("^[A-Za-z_]{2,11}$")

func systemLanguage(config string)string{
 v:=iniSection(config,"Q2POD")["LANG"];if langCode.MatchString(v){return v};return ""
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
 b,e:=os.ReadFile(path);if e!=nil||len(b)<8||string(b[:4])!="Q2G2"||len(b[8:])%glyphStride!=0||int(binary.LittleEndian.Uint32(b[4:8]))!=len(b[8:])/glyphStride{return nil}
 data:=b[8:];last:=-1
 for i:=0;i<len(data);i+=glyphStride{cp:=int(binary.LittleEndian.Uint16(data[i:]));if cp<=last||data[i+2]==0||data[i+2]>16{return nil};last=cp}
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
 for k,v:=range parseLabels(filepath.Join(uiDir(mediaRoot()),code+".tsv")){languageLabels[k]=v}
 if g:=loadGlyphs(filepath.Join(uiDir(mediaRoot()),"ui-glyphs.bin"));g!=nil{languageGlyphs=g}
}
func tr(s string)string{
 if t,ok:=languageLabels[strings.ToUpper(s)];ok{
  for _,ch:=range t{if faceIndex(ch)<0&&glyphFor(ch)==nil{return s}}
  // the firmware has some of these words in capitals alone, as a button's
  if t==strings.ToUpper(t)&&s!=strings.ToUpper(s){_,n:=utf8.DecodeRuneInString(t);t=t[:n]+strings.ToLower(t[n:])}
  return t
 };return s
}
// scriptGlyph adds a character of the set to gs, if it's there.
func scriptGlyph(gs []glyph,ch rune)[]glyph{
 b:=glyphFor(ch);if b==nil{return gs}
 g:=glyph{w:16,advance:int(b[2]),alpha:make([]byte,16*glyphRows)}
 for i:=range g.alpha{g.alpha[i]=b[3+i/4]>>(2*(i%4))&3*85}
 return append(gs,g)
}

/* The language pack is text only; the source catalog supplies a digest.
 * Cache replacement happens only after every downloaded byte is checked. */
type uiLanguageEntry struct{Code string `json:"code"`;Path string `json:"path"`;SHA256 string `json:"sha256"`}
type uiLanguageCatalog struct{Schema int `json:"schema"`;Languages []uiLanguageEntry `json:"languages"`}
func updateLanguage(ctx context.Context,c *http.Client,root,code string)error{
 if !langCode.MatchString(code)||strings.EqualFold(code,"en"){return errors.New("No additional language needed")}
 var b bytes.Buffer
 if _,e:=fetch(ctx,c,uiBase+"catalog.json",&b,65536,nil);e!=nil{return e}
 var cat uiLanguageCatalog
 if e:=json.Unmarshal(b.Bytes(),&cat);e!=nil||cat.Schema!=1{return errors.New("Invalid UI catalog")}
 for _,p:=range cat.Languages{
  if p.Code!=code{continue}
  if p.Path!="translations/"+code+".tsv"{return errors.New("Invalid language path")}
  b.Reset()
  if _,e:=fetch(ctx,c,uiBase+p.Path,&b,256*1024,nil);e!=nil{return e}
  digest:=sha256.Sum256(b.Bytes())
  if len(p.SHA256)!=64||hex.EncodeToString(digest[:])!=p.SHA256{return errors.New("Language checksum mismatch")}
  d:=uiDir(root);if e:=os.MkdirAll(d,0755);e!=nil{return e}
  f,e:=os.CreateTemp(d,".language-");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
  _,e=f.Write(b.Bytes());ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}
  if len(parseLabels(name))==0{return errors.New("Empty or invalid translations")}
  return os.Rename(name,filepath.Join(d,code+".tsv"))
 }
 return fmt.Errorf("Language resources unavailable: %s",code)
}

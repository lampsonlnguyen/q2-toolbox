package main
import("testing";"os";"path/filepath";"encoding/binary")
func TestSharedLanguage(t *testing.T){
 d:=t.TempDir();p:=filepath.Join(d,"config.ini");os.WriteFile(p,[]byte("[OTHER]\nLANG=ja\n[Q2POD]\nLANG=vi\n"),0644)
 if systemLanguage(p)!="vi"{t.Fatal("language")}
 f:=filepath.Join(d,"q2-lang-vi.tsv");os.WriteFile(f,[]byte("Browse\tBrowse\tDuyet\nstock\tSettings\tWrong\n"),0644)
 old:=languageLabels;defer func(){languageLabels=old}();languageLabels=parseLabels(f)
 if tr("BROWSE")!="Duyet"||tr("SETTINGS")!="SETTINGS"{t.Fatal("shared lookup")}
 for in,want:=range map[string]string{"Duyệt":"Browse","Öffnen…":"Öffnen…","\x7f":"Browse","PARCOURIR":"Parcourir","ÖFFNEN":"Öffnen"}{ // with no ui-glyphs.bin
  if languageLabels["BROWSE"]=in;tr("Browse")!=want{t.Error(in,tr("Browse"))}
 }
 if languageLabels["BROWSE"]="PARCOURIR";tr("BROWSE")!="PARCOURIR"{t.Error("capitals asked for")}
}
func TestGlyphTable(t *testing.T){
 p:=filepath.Join(t.TempDir(),"ui-glyphs.bin");b:=make([]byte,8+glyphStride);copy(b,"Q2G2");binary.LittleEndian.PutUint32(b[4:],1);binary.LittleEndian.PutUint16(b[8:],0x1ec7);b[10]=8
 os.WriteFile(p,b,0644);old:=languageGlyphs;defer func(){languageGlyphs=old}();languageGlyphs=loadGlyphs(p);if glyphFor('ệ')==nil||glyphFor('x')!=nil{t.Fatal("glyph lookup")}
 for name,bad:=range map[string]func([]byte)[]byte{
  "too wide a glyph":func(b []byte)[]byte{b[10]=17;return b},
  "a glyph of no width":func(b []byte)[]byte{b[10]=0;return b},
  "an older set":func(b []byte)[]byte{b[3]='1';return b},
  "another count":func(b []byte)[]byte{b[4]=2;return b},
  "cut short":func(b []byte)[]byte{return b[:len(b)-1]},
  "no header":func(b []byte)[]byte{return b[:7]},
  "a glyph twice":func(b []byte)[]byte{b[4]=2;return append(b,b[8:]...)},
 }{
  if e:=os.WriteFile(p,bad(append([]byte(nil),b...)),0644);e!=nil{t.Fatal(e)};if loadGlyphs(p)!=nil{t.Error(name)}
 }
}

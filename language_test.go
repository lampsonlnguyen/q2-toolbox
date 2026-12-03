package main
import("testing";"os";"path/filepath";"encoding/binary")
func TestSharedLanguage(t *testing.T){
 d:=t.TempDir();p:=filepath.Join(d,"config.ini");os.WriteFile(p,[]byte("[OTHER]\nLANG=ja\n[Q2POD]\nLANG=vi\n"),0644)
 if systemLanguage(p)!="vi"{t.Fatal("language")}
 f:=filepath.Join(d,"q2-lang-vi.tsv");os.WriteFile(f,[]byte("Browse\tBrowse\tDuyet\nstock\tSettings\tWrong\n"),0644)
 old:=languageLabels;defer func(){languageLabels=old}();languageLabels=parseLabels(f)
 if tr("BROWSE")!="Duyet"||tr("SETTINGS")!="SETTINGS"{t.Fatal("shared lookup")}
 languageLabels["BROWSE"]="Duyệt";if glyphFor('ệ')==nil&&tr("BROWSE")!="BROWSE"{t.Fatal("unsupported glyph fallback")}
}
func TestGlyphTable(t *testing.T){
 p:=filepath.Join(t.TempDir(),"ui-glyphs.bin");b:=make([]byte,8+glyphStride);copy(b,"Q2G2");binary.LittleEndian.PutUint32(b[4:],1);binary.LittleEndian.PutUint16(b[8:],0x1ec7);b[10]=8
 os.WriteFile(p,b,0644);old:=languageGlyphs;defer func(){languageGlyphs=old}();languageGlyphs=loadGlyphs(p);if glyphFor('ệ')==nil||glyphFor('x')!=nil{t.Fatal("glyph lookup")}
 b[10]=17;os.WriteFile(p,b,0644);if loadGlyphs(p)!=nil{t.Fatal("too wide a glyph")}
}

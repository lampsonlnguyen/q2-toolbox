package main
import("archive/zip";"bytes";"context";"strings";"testing";"os";"path/filepath")
func TestCatalog(t *testing.T){
 good:="AMBIENT-PACKS-1\nspace\tSpace\t1.0\t1\t10\t"+strings.Repeat("a",64)+"\tv1\n"
 p,e:=parseCatalog([]byte(good));if e!=nil||len(p)!=1{t.Fatal(p,e)}
 for _,s:=range []string{strings.Replace(good,"space\t","../space\t",1),good+strings.Split(good,"\n")[1]+"\n",strings.Replace(good,"\t1\t10","\t25\t10",1)}{if _,e:=parseCatalog([]byte(s));e==nil{t.Fatal("accepted invalid catalog")}}
}
func TestCatalogV2CountLimit(t *testing.T) {
 row := "AMBIENT-PACKS-2\nanime-girls\tAnime Girls\t2-test\t40\t10\t" + strings.Repeat("a", 64) + "\tv2\n"
 packs, err := parseCatalog([]byte(row))
 if err != nil || len(packs) != 1 || packs[0].Count != 40 {
  t.Fatalf("expected a 40-image v2 pack, got %v (%v)", packs, err)
 }
 if _, err := parseCatalog([]byte(strings.Replace(row, "\t40\t", "\t41\t", 1))); err == nil {
  t.Fatal("accepted a 41-image v2 pack")
 }
}
func TestExtract(t *testing.T){
 for _,name:=range []string{"space-moon.rgb565","../space-moon.rgb565","space-../bad.rgb565","space-moon.png"}{
  var b bytes.Buffer;z:=zip.NewWriter(&b);f,e:=z.Create(name);if e!=nil{t.Fatal(e)};f.Write(make([]byte,imageBytes));z.Close()
  zr,e:=zip.NewReader(bytes.NewReader(b.Bytes()),int64(b.Len()));if e!=nil{t.Fatal(e)}
  dir:=t.TempDir();e=extractPack(context.Background(),zr,dir,pack{ID:"space",Count:1})
  if name=="space-moon.rgb565"{if e!=nil{t.Fatal(e)};st,e:=os.Stat(filepath.Join(dir,name));if e!=nil||st.Size()!=imageBytes{t.Fatal(st,e)}}else if e==nil{t.Fatal("accepted",name)}
 }
}

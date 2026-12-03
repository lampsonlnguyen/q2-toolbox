package main
import("testing";"os";"path/filepath";"strings")
func TestRetireOnlyAfterInstall(t *testing.T){
 dir:=t.TempDir();old:=pack{ID:"space",Title:"Space",Version:"old",Digest:strings.Repeat("a",64),Tag:"pack-space-old",Count:1,Bytes:100};next:=old;next.Version="new"
 put:=func(p pack){d:=filepath.Join(dir,key(p));if e:=os.Mkdir(d,0755);e!=nil{t.Fatal(e)};os.WriteFile(filepath.Join(d,".pack"),[]byte(p.Digest+"\n"+packRow(p)+"\n"),0644);os.WriteFile(filepath.Join(d,"space-moon.rgb565"),make([]byte,imageBytes),0644)}
 put(old);if retireVersions(dir,next)==nil||!installed(dir,old){t.Fatal("old removed before install")}
 s:=store{dir:dir,local:[]pack{old},packs:[]pack{next}};if len(s.updates())!=1{t.Fatal("update missing")}
 put(next);if e:=retireVersions(dir,next);e!=nil||installed(dir,old)||!installed(dir,next){t.Fatal(e)}
}
func TestClearOnlyPreviewCache(t *testing.T){
 d:=t.TempDir();for _,n:=range []string{"a.rgb565","b-manifest.json","catalog.txt","other.txt"}{os.WriteFile(filepath.Join(d,n),[]byte("test"),0644)}
 if n,e:=cacheFiles(d,true);e!=nil||n!=8{t.Fatal(n,e)}
 for _,n:=range []string{"catalog.txt","other.txt"}{if _,e:=os.Stat(filepath.Join(d,n));e!=nil{t.Fatal(e)}}
}

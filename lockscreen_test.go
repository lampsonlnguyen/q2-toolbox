package main

import (
 "bytes"
 "image/png"
 "os"
 "path/filepath"
 "testing"
)
func TestLockscreenExport(t *testing.T){
 dir:=t.TempDir()
 p:=pack{ID:"test",Version:"2-one"}
 v:=wallImage{ID:"red"}
 raw:=bytes.Repeat([]byte{19,73,141,255},375*320)
 if e:=exportLockscreen(dir,p,v,raw);e!=nil{t.Fatal(e)}
 path,e:=lockscreenOwned(dir,p,v);if e!=nil||path==""{t.Fatal(path,e)}
 b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 im,e:=png.Decode(bytes.NewReader(b));if e!=nil{t.Fatal(e)}
 if im.Bounds().Dx()!=375||im.Bounds().Dy()!=320{t.Fatal(im.Bounds())}
 r,g,blue,a:=im.At(0,0).RGBA();if r>>8!=19||g>>8!=73||blue>>8!=141||a>>8!=255{t.Fatal("colors changed")}
 if e:=exportLockscreen(dir,p,v,raw);e!=nil{t.Fatal(e)}
 entries,_:=lockscreenEntries(dir);if len(entries)!=1{t.Fatal("duplicate")}
 for _,name:=range []string{"manual.JPG","manual2.png","manual3.jpg","manual4.png"}{if e:=os.WriteFile(filepath.Join(dir,name),[]byte("manual"),0644);e!=nil{t.Fatal(e)}}
 if e:=exportLockscreen(dir,p,wallImage{ID:"other"},raw);e==nil{t.Fatal("limit not enforced")}
 if e:=os.WriteFile(path,[]byte("user changed"),0644);e!=nil{t.Fatal(e)}
 if got,e:=lockscreenOwned(dir,p,v);e!=nil||got!=""{t.Fatal("modified file treated as owned")}
}
func TestLockscreenRGB565(t *testing.T){
 raw:=bytes.Repeat([]byte{0,248},375*320)
 b,e:=encodeLockscreen(raw);if e!=nil{t.Fatal(e)}
 im,e:=png.Decode(bytes.NewReader(b));if e!=nil{t.Fatal(e)}
 r,g,blue,_:=im.At(374,319).RGBA();if r!=65535||g!=0||blue!=0{t.Fatal("RGB565 conversion")}
 if _,e:=encodeLockscreen([]byte{1});e==nil{t.Fatal("accepted invalid image")}
}

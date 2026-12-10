package main
import("bytes";"image";"image/png";"image/jpeg";"os";"path/filepath";"testing")
func TestExtraPreparation(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,375,320)));e!=nil{t.Fatal(e)}
 for _,k:=range []customKind{customLogo,customBackdrop}{if e:=os.WriteFile(filepath.Join(customDir(root,k),"image.png"),b.Bytes(),0600);e!=nil{t.Fatal(e)};if e:=saveSelection(root,k,"image.png");e!=nil{t.Fatal(e)}}
 f,e:=os.Open(filepath.Join(customBase(root),"prepared","boot-logo.jpg"));if e!=nil{t.Fatal(e)};defer f.Close();cfg,e:=jpeg.DecodeConfig(f);if e!=nil||cfg.Width!=320||cfg.Height!=375{t.Fatal(cfg,e)}
 f2,e:=os.Open(filepath.Join(customBase(root),"prepared","backdrop.png"));if e!=nil{t.Fatal(e)};defer f2.Close();cfg,e=png.DecodeConfig(f2);if e!=nil||cfg.Width!=375||cfg.Height!=320{t.Fatal(cfg,e)}
}
func TestExtraPackValidation(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 dir:=filepath.Join(customDir(root,customCharging),"test");if e:=os.Mkdir(dir,0755);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customCharging,"test");e==nil{t.Fatal("accepted empty charging pack")}
 dir=filepath.Join(customDir(root,customIcons),"test");if e:=os.Mkdir(dir,0755);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"dots.txt"),[]byte("#ffffff\n#555555\n"),0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customIcons,"test");e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"dots.txt"),[]byte("bad"),0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customIcons,"test");e==nil{t.Fatal("accepted invalid dots")}
}

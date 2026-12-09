package main
import("bytes";"image";"image/png";"os";"path/filepath";"testing")
func TestCoverVariants(t *testing.T){
 im:=image.NewRGBA(image.Rect(0,0,40,20))
 out,e:=coverImages(im);if e!=nil||len(out)!=7{t.Fatal(e,len(out))}
 for i,b:=range out{cfg,e:=png.DecodeConfig(bytes.NewReader(b));if e!=nil||cfg.Width!=coverSizes[i].size||cfg.Height!=coverSizes[i].size{t.Fatal(i,cfg,e)}}
}
func TestCoverSelection(t *testing.T){
 root:=t.TempDir();if e:=initCustom(root);e!=nil{t.Fatal(e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,12,20)));e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(customDir(root,customCover),"cover.png"),b.Bytes(),0600);e!=nil{t.Fatal(e)}
 if e:=saveSelection(root,customCover,"cover.png");e!=nil{t.Fatal(e)}
 if n,e:=selected(root,customCover);e!=nil||n!="cover.png"{t.Fatal(n,e)}
 if e:=saveSelection(root,customCover,"");e!=nil{t.Fatal(e)}
}

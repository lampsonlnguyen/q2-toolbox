package main
import("testing";"encoding/json";"os";"path/filepath";"strings";"image";"image/color")
func TestGalleryManifest(t *testing.T){
 p:=pack{ID:"space",Version:"1",Count:1}
 v:=wallImage{ID:"saturn",Name:"Saturn",File:"space-saturn.rgb565",Thumbnail:"saturn.rgb565",Preview:"saturn-detail.rgb565"}
 a:=manifest{Schema:1,ID:p.ID,Version:p.Version,Images:[]wallImage{v}}
 b,_:=json.Marshal(a);if x,e:=parseManifest(b,p);e!=nil||len(x)!=1{t.Fatal(x,e)}
 a.Images[0].Preview="../secret";b,_=json.Marshal(a);if _,e:=parseManifest(b,p);e==nil{t.Fatal("unsafe preview")}
}
func TestLocalGallery(t *testing.T){
 root:=t.TempDir();p:=pack{ID:"space",Title:"Space",Version:"1",Digest:strings.Repeat("a",64),Tag:"pack-space-1",Count:1,Bytes:100}
 dir:=filepath.Join(root,key(p));if e:=os.Mkdir(dir,0755);e!=nil{t.Fatal(e)}
 os.WriteFile(filepath.Join(dir,".pack"),[]byte(p.Digest+"\n"+packRow(p)+"\n"),0644)
 os.WriteFile(filepath.Join(dir,"space-saturn.rgb565"),make([]byte,imageBytes),0644)
 os.WriteFile(filepath.Join(dir,"space-broken.rgb565"),[]byte("bad"),0644)
 s:=store{dir:root,previews:map[string][]byte{},failed:map[string]bool{}}
 s.openGallery(p);if len(s.images)!=1||s.images[0].ID!="saturn"{t.Fatal(s.images)}
 for i:=0;i<12;i++{s.cacheImage(string(rune('a'+i)),make([]byte,thumbBytes))}
 if len(s.previews)!=8{t.Fatal("unbounded cache")}
 s.full=true;s.moveImage(-1);if s.imageIndex!=0{t.Fatal("wrap")}
 im:=image.NewRGBA(image.Rect(0,0,375,320));s.drawGallery(im)
}
func TestThemeColors(t *testing.T){
 oldInk,oldMuted,oldAccent,oldBg,oldPanel,oldSelected,oldStyle:=ink,muted,accent,bg,panel,selected,themeStyle
 defer func(){ink,muted,accent,bg,panel,selected,themeStyle=oldInk,oldMuted,oldAccent,oldBg,oldPanel,oldSelected,oldStyle}()
 applyTheme("modern ffffff dddddd 111111 333333 ff3300 ffffff")
 if bg!=(color.RGBA{255,255,255,255})||accent!=(color.RGBA{255,51,0,255}){t.Fatal("theme not applied")}
 applyTheme("classic invalid");if themeStyle!="modern"{t.Fatal("bad theme accepted")}
}

func TestUnifiedFavorites(t *testing.T){
 root:=t.TempDir()
 p:=pack{ID:"space",Title:"Space",Version:"1",Digest:strings.Repeat("a",64),Tag:"pack-space-1",Count:1,Bytes:100}
 q:=p;q.ID="night";q.Title="Night"
 for _,a:=range []pack{p,q}{
  d:=filepath.Join(root,key(a));if e:=os.Mkdir(d,0755);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(filepath.Join(d,".pack"),[]byte(a.Digest+"\n"+packRow(a)+"\n"),0644);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(filepath.Join(d,a.ID+"-moon.rgb565"),make([]byte,imageBytes),0644);e!=nil{t.Fatal(e)}
 }
 s:=store{dir:root,cache:root,local:[]pack{p,q},favorites:map[string]bool{},previews:map[string][]byte{},failed:map[string]bool{}}
 s.openGallery(pack{ID:"@all",Title:"All Wallpapers"})
 if len(s.images)!=2||s.images[0].Owner==nil||s.images[1].Owner==nil{t.Fatal(s.images)}
 if imageKey(*s.gallery,s.images[0],false)==imageKey(*s.gallery,s.images[1],false){t.Fatal("cross-pack cache collision")}
 s.toggleFavorite()
 if len(loadFavorites(root))!=1||!loadFavorites(root)["space/moon"]{t.Fatal("favorite not saved")}
 s.openGallery(pack{ID:"@favorites",Title:"Favorites"})
 if len(s.images)!=1{t.Fatal("favorites not filtered")}
 s.full=true;s.toggleFavorite()
 if s.full||len(s.images)!=0||len(loadFavorites(root))!=0{t.Fatal("favorite not removed")}
}

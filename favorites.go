package main
import("bufio";"fmt";"os";"path/filepath";"sort";"strings";"time")
func isVirtual(p pack)bool{return p.ID=="@all"||p.ID=="@favorites"||p.ID=="@lockscreen"}
// Stable references survive pack updates: pack ID + image ID, never an absolute path.
func favoriteKey(p pack,v wallImage)string{if v.Owner!=nil{p=*v.Owner};return p.ID+"/"+v.ID}
func loadFavorites(dir string)map[string]bool{
 out:=map[string]bool{};f,e:=os.Open(filepath.Join(dir,".favorites.tsv"));if e!=nil{return out};defer f.Close()
 st,e:=f.Stat();if e!=nil||st.Size()>128*1024{return out}
 scan:=bufio.NewScanner(f);for scan.Scan(){a,b,ok:=strings.Cut(scan.Text(),"/");if ok&&token(a)&&token(b)&&len(out)<1024{out[a+"/"+b]=true}}
 return out
}
func saveFavorites(dir string,f map[string]bool)error{
 var rows []string;for k,v:=range f{if v{rows=append(rows,k)}};sort.Strings(rows)
 return atomicFile(filepath.Join(dir,".favorites.tsv"),[]byte(strings.Join(rows,"\n")+"\n"))
}
func(s *store)isFavorite(v wallImage,p pack)bool{return s.favorites[favoriteKey(p,v)]}
func(s *store)allImages(onlyFavorites bool)[]wallImage{
 var out []wallImage;seen:=map[string]bool{}
 // Prefer the currently advertised version when multiple versions coexist.
 packs:=append([]pack(nil),s.local...);sort.SliceStable(packs,func(i,j int)bool{current:=func(p pack)bool{for _,r:=range s.packs{if r.ID==p.ID&&r.Version==p.Version{return true}};return false};return current(packs[i])&&!current(packs[j])})
 for _,p:=range packs{p:=p;for _,v:=range localImages(s.dir,p){id:=favoriteKey(p,v);if seen[id]||onlyFavorites&&!s.favorites[id]{continue};seen[id]=true;v.Owner=&p;out=append(out,v)}}
 return out
}
func(s *store)localImage()bool{if s.gallery==nil||s.imageIndex>=len(s.images){return false};p:=*s.gallery;v:=s.images[s.imageIndex];if v.Owner!=nil{p=*v.Owner};return installed(s.dir,p)}
func(s *store)toggleFavorite(){
 if !s.localImage(){return}
 v:=s.images[s.imageIndex];id:=favoriteKey(*s.gallery,v);if s.favorites==nil{s.favorites=loadFavorites(s.dir)}
 previous:=s.favorites[id];if previous{delete(s.favorites,id)}else{s.favorites[id]=true}
 if e:=saveFavorites(s.dir,s.favorites);e!=nil{if previous{s.favorites[id]=true}else{delete(s.favorites,id)};s.message="Could not save Favourites";return}
 if previous{s.message="Removed from Favourites"}else{s.message="Added to Favourites"}
 if s.gallery.ID=="@favorites"&&previous{s.images=s.allImages(true);s.clampImage();if len(s.images)==0{s.full=false}}
 s.reveal=time.Now().Add(2*time.Second)
}
func(s *store)galleryInfo(p pack)string{if isVirtual(p){return countText(len(s.images))};return fmt.Sprintf("%s · %.1f MB",countText(p.Count),float64(p.Bytes)/1048576)}

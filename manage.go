package main

import (
 "fmt"
 "context"
 "image"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"
)

func(s *store)hasOlder(p pack)bool{
 for _,v:=range s.local{if v.ID==p.ID&&v.Version!=p.Version{return true}}
 return false
}
func(s *store)updates()[]pack{
 var out []pack
 for _,p:=range s.packs{if s.hasOlder(p)&&!installed(s.dir,p){out=append(out,p)}}
 return out
}
// Only retire a validated previous installation after the replacement is visible.
// Rename out of the shared scanner first; unknown files are never deleted.
func retireVersions(dir string,p pack)error{
 if !installed(dir,p){return fmt.Errorf("replacement not installed")}
 for _,old:=range localPacks(dir){
  if old.ID!=p.ID||old.Version==p.Version{continue}
  path:=filepath.Join(dir,key(old))
  entries,e:=os.ReadDir(path);if e!=nil{return e}
  safe:=true
  for _,v:=range entries{
   if v.Name()==".pack"{continue}
   ext:=packExt(old);stem:=strings.TrimSuffix(v.Name(),ext)
   st,e:=v.Info()
   if e!=nil||!st.Mode().IsRegular()||st.Size()!=int64(packImageBytes(old))||!strings.HasSuffix(v.Name(),ext)||!strings.HasPrefix(stem,old.ID+"-")||!token(strings.TrimPrefix(stem,old.ID+"-")){safe=false;break}
  }
  if !safe{continue}
  tmp,e:=os.MkdirTemp(dir,".retired-");if e!=nil{return e}
  target:=filepath.Join(tmp,"pack")
  if e=os.Rename(path,target);e!=nil{os.Remove(tmp);return e}
  if e=os.RemoveAll(tmp);e!=nil{return e}
 }
 return nil
}
type storageInfo struct{ images,collections int; art,cache,free uint64; freeKnown bool }
func cacheFiles(dir string,remove bool)(uint64,error){
 entries,e:=os.ReadDir(dir);if e!=nil{return 0,e};var bytes uint64
 for _,v:=range entries{
  name:=v.Name()
  if !strings.HasSuffix(name,".rgb565")&&!strings.HasSuffix(name,"-manifest.json"){continue}
  st,e:=v.Info();if e!=nil||!st.Mode().IsRegular(){continue}
  bytes+=uint64(st.Size())
  if remove{if e=os.Remove(filepath.Join(dir,name));e!=nil{return bytes,e}}
 };return bytes,nil
}
func(s *store)measureStorage()storageInfo{
 info:=storageInfo{}
 for _,p:=range localPacks(s.dir){n:=len(localImages(s.dir,p));info.collections++;info.images+=n;info.art+=uint64(n)*uint64(packImageBytes(p))}
 info.cache,_=cacheFiles(s.cache,false)
 var st syscall.Statfs_t;if syscall.Statfs(s.dir,&st)==nil{info.freeKnown=true;info.free=uint64(st.Bavail)*uint64(st.Bsize)}
 return info
}
func(s *store)openSettings(){
 if s.busy!=""{s.message="Wait for the one in progress";return}
 s.settings=true;s.settingsRow=0;s.confirm=false;s.storage=s.measureStorage();s.message=""
}
var settingsRows=[...]string{"Refresh Catalog","Clear Preview Cache","Update Language"}
func settingsTop()int{return barHeight()+128}
func(s *store)drawSettings(im *image.RGBA){
 titleBar(im,tr("Settings"))
 st:=s.storage;mb:=func(n uint64)string{if n>=1<<30{return fmt.Sprintf("%.1f GB",float64(n)/(1<<30))};return fmt.Sprintf("%.1f MB",float64(n)/1048576)}
 free:=tr("Unknown");if st.freeKnown{free=mb(st.free)}
 for i,v:=range [][2]string{{"Collections",fmt.Sprint(st.collections)},{"Wallpapers",fmt.Sprintf("%d · %s",st.images,mb(st.art))},{"Preview Cache",mb(st.cache)},{"Free Space",free}}{
  y:=barHeight()+8+i*28
  sans14.text(im,rowX(),y,160,28,alignLeft,tr(v[0]),ui.quiet);sans14.text(im,viewW-36,y,150,28,alignRight,v[1],ui.ink)
 }
 for i,v:=range settingsRows{
  y,ink:=settingsTop()+i*settingsRowHeight(),ui.ink
  if i==s.settingsRow{chosenRow(im,y,settingsRowHeight());ink=ui.pickInk}
  rowFace().text(im,rowX(),y,280,settingsRowHeight(),alignLeft,tr(v),ink)
 }
 sans14.text(im,viewW/2,settingsTop()+3*settingsRowHeight(),300,24,alignCentre,tr(s.message),ui.quiet)
 if s.confirm{prompt(im,tr("Clear Preview Cache?"),tr("Clear"),s.confirmRow)}
}
func pageRow()int{return byTheme(48,32)}
func settingsRowHeight()int{return 36}
func(s *store)settingsAction(){
 if s.busy!=""{return}
 switch s.settingsRow{case 0:s.settings=false;s.refresh();case 1:s.ask();case 2:s.message="Updating language…";s.start("LANGUAGE",func(ctx context.Context)result{return result{err:updateLanguage(ctx,s.c,s.root,systemLanguage(configFile))}})}
}
func(s *store)clearCache(){
 _,e:=cacheFiles(s.cache,true)
 s.previews=map[string][]byte{};s.cacheOrder=nil;s.failed=map[string]bool{};s.storage=s.measureStorage()
 if e!=nil{s.message="Can't clear the cache"}else{s.message="Preview cache cleared"}
}
func(s *store)handleSettings(e event,w *wheelMotion)bool{
 if s.confirm{if s.prompted(e,w){s.clearCache()};return false}
 if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{s.settings=false;return false}
 if e.kind=='k'&&e.act=='u'&&e.code==keyCentre{s.settingsAction();return false}
 if e.kind=='w'{s.settingsRow=min(max(s.settingsRow+w.eventSteps(e),0),len(settingsRows)-1)}
 if e.kind=='t'&&e.act=='u'&&e.y>=settingsTop()&&e.y<settingsTop()+len(settingsRows)*settingsRowHeight(){s.settingsRow=(e.y-settingsTop())/settingsRowHeight();s.settingsAction()}
 return false
}

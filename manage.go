package main

import (
 "fmt"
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
 if s.busy!=""{s.message="WAIT FOR CURRENT REQUEST";return}
 s.settings=true;s.settingsRow=0;s.confirm=false;s.storage=s.measureStorage();s.message=""
}
func(s *store)drawSettings(im *image.RGBA){
 rect(im,0,0,375,320,bg);header(im,"SETTINGS");label(im,12,18,1,48,"BACK",ink)
 st:=s.storage
 label(im,18,53,2,357,"STORAGE",ink)
 label(im,18,80,1,357,fmt.Sprintf("%d %s / %d %s",st.collections,tr("COLLECTIONS"),st.images,tr("WALLPAPERS")),muted)
 label(im,18,99,1,357,fmt.Sprintf("%s: %.1f MB",tr("WALLPAPERS"),float64(st.art)/1048576),ink)
 label(im,18,118,1,357,fmt.Sprintf("%s: %.1f MB",tr("PREVIEW CACHE"),float64(st.cache)/1048576),ink)
 free:="FREE SPACE: UNKNOWN";if st.freeKnown{free=fmt.Sprintf("%s: %.1f MB",tr("FREE SPACE"),float64(st.free)/1048576)}
 label(im,18,137,1,357,free,ink)
 for i,v:=range []string{"REFRESH CATALOG","CLEAR PREVIEW CACHE","BACK"}{y:=162+i*36;rect(im,18,y,339,31,panel);if s.settingsRow==i{outline(im,18,y,339,31,accent)};label(im,30,y+11,1,350,v,ink)}
 if s.confirm{rect(im,32,113,311,86,selected);outline(im,32,113,311,86,accent);label(im,45,132,1,330,"CLEAR DOWNLOADED PREVIEWS?",ink);label(im,45,155,1,330,"CENTRE CONFIRM / RETURN CANCEL",muted)}
 label(im,18,282,1,357,s.message,accent);label(im,18,303,1,357,"WHEEL SELECT  CENTRE OPEN  RETURN BACK",muted)
}
func(s *store)settingsAction(){
 if s.confirm{
  _,e:=cacheFiles(s.cache,true);s.confirm=false
  s.previews=map[string][]byte{};s.cacheOrder=nil;s.failed=map[string]bool{};s.storage=s.measureStorage()
  if e!=nil{s.message="CACHE CLEAR FAILED"}else{s.message="PREVIEW CACHE CLEARED"};return
 }
 switch s.settingsRow{case 0:s.settings=false;s.refresh();case 1:s.confirm=true;case 2:s.settings=false}
}
func(s *store)handleSettings(e event,w *wheelMotion)bool{
 if e.kind=='k'&&e.act=='u'&&e.code==keyReturn{if s.confirm{s.confirm=false}else{s.settings=false};return false}
 if e.kind=='k'&&e.act=='u'&&e.code==keyCentre{s.settingsAction();return false}
 if s.confirm{return false}
 if e.kind=='w'{s.settingsRow+=w.steps(e.code,time.Now());if s.settingsRow<0{s.settingsRow=0};if s.settingsRow>2{s.settingsRow=2}}
 if e.kind=='t'&&e.act=='u'{if e.y<36&&e.x<50{s.settings=false}else if e.y>=162&&e.y<270{s.settingsRow=(e.y-162)/36;s.settingsAction()}}
 return false
}

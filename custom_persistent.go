package main

import (
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
)

// Persistent overrides are deliberately separate from volatile bind mounts.
// The caller must first establish firmware support for the specific feature.
var persistentLang=regexp.MustCompile("^q2-lang-[A-Za-z_]{2,11}\\.tsv$")
func persistentLimit(name string)int{
 switch name{
 case "q2-cjk.ttf":return 16<<20
 case "boot-logo.jpg":return 512<<10
 case "q2pod-theme.pick.playing.png","q2pod-theme.pick.backdrop.png":return 128<<10
 }
 if persistentLang.MatchString(name){return 2<<20};return 0
}
type persistentVersion struct{ Present bool; Hash string; Mode uint32 }
type persistentReceipt struct{
 Version int
 Original persistentVersion
 OriginalBytes []byte
 Current persistentVersion
 Pending *persistentVersion
 Restoring bool
}
func versionFor(b []byte,mode os.FileMode)persistentVersion{
 if b==nil{return persistentVersion{}}
 return persistentVersion{true,digestBytes(b),uint32(mode.Perm())}
}
func readPersistent(path string,limit int)([]byte,persistentVersion,error){
 st,e:=os.Lstat(path);if os.IsNotExist(e){return nil,persistentVersion{},nil};if e!=nil{return nil,persistentVersion{},e}
 if !st.Mode().IsRegular(){return nil,persistentVersion{},errors.New("unsafe persistent target")}
 b,e:=customRead(path,limit);if e!=nil{return nil,persistentVersion{},e}
 return b,versionFor(b,st.Mode()),nil
}
func syncDir(path string)error{f,e:=os.Open(path);if e!=nil{return e};defer f.Close();return f.Sync()}
func durableFile(path string,b []byte,mode os.FileMode)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".toolbox-");if e!=nil{return e};defer os.Remove(f.Name())
 if e=f.Chmod(mode.Perm());e==nil{_,e=f.Write(b)};if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{return e}
 if e=os.Rename(f.Name(),path);e!=nil{return e};return syncDir(filepath.Dir(path))
}
func durableRemove(path string)error{if e:=os.Remove(path);e!=nil&&!os.IsNotExist(e){return e};return syncDir(filepath.Dir(path))}
func validVersion(v persistentVersion)bool{
 if !v.Present{return v.Hash==""&&v.Mode==0}
 return digestRE.MatchString(v.Hash)&&v.Mode<=0777
}
func persistentPaths(dataDir,name string)(string,string,int,error){
 limit:=persistentLimit(name);if limit==0{return "","",0,errors.New("unregistered persistent target")}
 st,e:=os.Lstat(dataDir);if e!=nil{return "","",0,e};if !st.IsDir(){return "","",0,errors.New("unsafe persistent directory")}
 backups:=filepath.Join(dataDir,".q2-toolbox-backups")
 if e=os.Mkdir(backups,0700);e!=nil&&!os.IsExist(e){return "","",0,e}
 st,e=os.Lstat(backups);if e!=nil{return "","",0,e};if !st.IsDir()||st.Mode().Perm()!=0700{return "","",0,errors.New("unsafe backup directory")}
 return filepath.Join(dataDir,name),filepath.Join(backups,name+".json"),limit,nil
}
func writeReceipt(path string,r persistentReceipt)error{b,e:=json.Marshal(r);if e!=nil{return e};return durableFile(path,b,0600)}
func loadReceipt(path string,limit int)(persistentReceipt,error){
 var r persistentReceipt
 b,e:=customRead(path,limit*2+4096);if e!=nil{return r,e};if e=json.Unmarshal(b,&r);e!=nil{return r,e}
 if r.Version!=1||!validVersion(r.Original)||!validVersion(r.Current)||r.Pending!=nil&&!validVersion(*r.Pending)||r.Restoring&&r.Pending==nil||len(r.OriginalBytes)>limit||r.Original!=versionFor(r.OriginalBytes,os.FileMode(r.Original.Mode)){return r,errors.New("invalid persistent backup")}
 return r,nil
}
// Reconcile an interrupted write using exact content and mode fingerprints.
// If neither the old nor planned state matches, refuse to overwrite it.
func reconcileReceipt(path string,r persistentReceipt,actual persistentVersion)(persistentReceipt,bool,error){
 if r.Pending==nil{
  if actual!=r.Current{return r,true,errors.New("persistent target changed outside Toolbox")};return r,true,nil
 }
 if actual==*r.Pending{
  if r.Restoring{return r,false,durableRemove(path)}
  r.Current=actual
 }else if actual!=r.Current{return r,true,errors.New("interrupted override conflicts with external change")}
 r.Pending=nil;r.Restoring=false
 return r,true,writeReceipt(path,r)
}
// nil desired restores the exact original bytes/mode or original absence.
// This does not change firmware configuration or select a theme/language.
func changePersistent(dataDir,name string,desired []byte)error{
 target,receipt,limit,e:=persistentPaths(dataDir,name);if e!=nil{return e}
 if desired!=nil&&(len(desired)==0||len(desired)>limit){return errors.New("invalid persistent asset size")}
 lock,e:=lockCustomEngine(filepath.Dir(receipt));if e!=nil{return e};defer lock.Close()
 original,actual,e:=readPersistent(target,limit);if e!=nil{return e}
 r,e:=loadReceipt(receipt,limit);exists:=e==nil
 if e!=nil&&!os.IsNotExist(e){return e}
 if exists{r,exists,e=reconcileReceipt(receipt,r,actual);if e!=nil{return e}}
 if !exists{
  if desired==nil{return nil}
  r=persistentReceipt{Version:1,Original:actual,OriginalBytes:original,Current:actual}
 }
 next:=versionFor(desired,0644)
 if desired==nil{next=r.Original;r.Restoring=true;desired=r.OriginalBytes}
 if !r.Restoring&&actual==next{return nil}
 r.Pending=&next
 if e=writeReceipt(receipt,r);e!=nil{return e}
 // Recheck the current target after persisting its original.
 _,now,e:=readPersistent(target,limit);if e!=nil{return e};if now!=actual{return errors.New("persistent target changed during preparation")}
 if next.Present{e=durableFile(target,desired,os.FileMode(next.Mode))}else{e=durableRemove(target)}
 if e!=nil{return fmt.Errorf("persistent write %s: %w",name,e)}
 _,now,e=readPersistent(target,limit);if e!=nil{return e};if now!=next{return errors.New("persistent write verification failed")}
 _,_,e=reconcileReceipt(receipt,r,now);return e
}

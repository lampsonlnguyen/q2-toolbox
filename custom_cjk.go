package main

import (
 "bytes"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "syscall"
)
const cjkPersistentName="q2-cjk.ttf"
// appDirs lists the card's app folders: .<id> at the root, then .q2/apps/<id>,
// where Q2 Pod 2.0.6+ keeps a relocatable app (a language pack can be one).
func appDirs(root string)([]string,error){
 entries,e:=os.ReadDir(root);if e!=nil{return nil,e}
 var dirs []string
 for _,entry:=range entries{
  if entry.IsDir()&&strings.HasPrefix(entry.Name(),".")&&token(strings.TrimPrefix(entry.Name(),".")){dirs=append(dirs,filepath.Join(root,entry.Name()))}
 }
 if moved,e:=os.ReadDir(filepath.Join(root,".q2","apps"));e==nil{
  for _,entry:=range moved{if entry.IsDir()&&token(entry.Name()){dirs=append(dirs,filepath.Join(root,".q2","apps",entry.Name()))}}
 }
 return dirs,nil
}
type cjkPlan struct{ selected bool; name string; data []byte; skipBackup bool }
// Firmware language_sync has priority on card mount/app install.
func checkCJKLanguagePacks(root string,desired []byte)error{
 dirs,e:=appDirs(root);if e!=nil{return e}
 for _,dir:=range dirs{
  q,e:=customRead(filepath.Join(dir,"q2app"),4096);if os.IsNotExist(e){continue};if e!=nil{return e}
  lang:=false
  for _,l:=range strings.Split(string(q),"\n"){k,v,ok:=strings.Cut(strings.TrimSpace(l),"=");if ok&&strings.TrimSpace(k)=="lang"&&strings.TrimSpace(v)=="1"{lang=true;break}}
  if !lang{continue}
  path:=filepath.Join(dir,"lang","cjk.ttf")
  b,e:=customRead(path,cjkFontLimit);if os.IsNotExist(e){continue};if e!=nil{return fmt.Errorf("cannot inspect language-pack CJK font: %w",e)}
  if !bytes.Equal(b,desired){return fmt.Errorf("CJK font conflicts with language pack %s",filepath.Base(dir))}
 }
 return nil
}
// findLangPackCJK returns the first installed language pack's cjk.ttf bytes, if any.
func findLangPackCJK(root string)([]byte,bool){
 dirs,e:=appDirs(root);if e!=nil{return nil,false}
 for _,dir:=range dirs{
  q,e:=customRead(filepath.Join(dir,"q2app"),4096);if e!=nil{continue}
  lang:=false
  for _,l:=range strings.Split(string(q),"\n"){k,v,ok:=strings.Cut(strings.TrimSpace(l),"=");if ok&&strings.TrimSpace(k)=="lang"&&strings.TrimSpace(v)=="1"{lang=true;break}}
  if !lang{continue}
  b,e:=customRead(filepath.Join(dir,"lang","cjk.ttf"),cjkFontLimit);if e!=nil{continue}
  return b,true
 }
 return nil,false
}
func prepareCJK(root,dataDir string)(cjkPlan,error){
 var p cjkPlan
 // No selection marker: do not touch firmware's fallback.
 if _,e:=os.Lstat(selectionPath(root,customCJK));os.IsNotExist(e){return p,nil}else if e!=nil{return p,e}
 n,e:=selected(root,customCJK);if e!=nil{return p,e};p.selected=true;p.name=n
 var b []byte
 if n!=""{
  b,e=readCustomAsset(root,customCJK,n);if e!=nil{return p,e}
  b,e=cjkFontBytes(b);if e!=nil{return p,e}
 }
 old,actual,e:=readPersistent(filepath.Join(dataDir,cjkPersistentName),cjkFontLimit);if e!=nil{return p,e}
 receipt:=filepath.Join(dataDir,".q2-toolbox-backups",cjkPersistentName+".json")
 prior,e:=loadReceipt(receipt,cjkFontLimit);hasReceipt:=e==nil
 if e!=nil&&!os.IsNotExist(e){return p,e}
 langCJK,hasLangPack:=findLangPackCJK(root)
 langPackOriginal:=hasLangPack&&actual.Present&&digestBytes(langCJK)==actual.Hash
 if hasReceipt&&actual!=prior.Current&&(prior.Pending==nil||actual!=*prior.Pending){
  if langPackOriginal{
   // Language pack synced q2-cjk.ttf; clear stale receipt so Toolbox can re-apply cleanly.
   _ = durableRemove(receipt);hasReceipt=false
  }else{return p,errors.New("CJK font changed outside Toolbox")}
 }
 if n==""&&!hasReceipt{
  if hasLangPack&&actual.Present&&!langPackOriginal{
   // Remove custom q2-cjk.ttf (needs 0 bytes free); firmware language_sync restores if needed.
   p.skipBackup=true;p.data=nil;return p,nil
  }
  return p,nil
 }
 if n!=""&&actual==versionFor(b,0644){p.data=b;return p,nil}
 // Avoid duplicating a large .langs cjk.ttf as Base64 inside /mnt/data when it already lives on SD.
 if n!=""&&(langPackOriginal||(!hasReceipt&&hasLangPack)){p.skipBackup=true}
 backupBytes:=len(old);if hasReceipt{backupBytes=len(prior.OriginalBytes)}
 if p.skipBackup{backupBytes=0}
 writeBytes:=len(b);if n==""&&hasReceipt{writeBytes=backupBytes}
 var fs syscall.Statfs_t;if e=syscall.Statfs(dataDir,&fs);e!=nil{return p,e}
 reserve:=uint64(4<<20)+uint64(writeBytes)+uint64(backupBytes)*2+65536
 if uint64(fs.Bavail)*uint64(fs.Bsize)<reserve{return p,errors.New("Not enough internal storage for CJK font and backup")}
 p.data=b;return p,nil
}
func applyCJK(dataDir string,p cjkPlan)error{
 if !p.selected{return nil}
 if p.skipBackup{
  target,receipt,_,e:=persistentPaths(dataDir,cjkPersistentName);if e!=nil{return e}
  lock,e:=lockCustomEngine(filepath.Dir(receipt));if e!=nil{return e};defer lock.Close()
  _ = durableRemove(receipt)
  if p.data==nil{return durableRemove(target)}
  return durableFile(target,p.data,0644)
 }
 return changePersistent(dataDir,cjkPersistentName,p.data)
}

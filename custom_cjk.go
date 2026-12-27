package main

import (
 "bytes"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "syscall"
)
const cjkPersistentName="q2-cjk.ttf"
// Q2 Pod 2.0.4+ (the cjkcustom word) reads this file before q2-cjk.ttf, which it keeps as the
// language pack's: at each card mount it copies the pack's cjk.ttf over anything else there.
const cjkOwnName="q2-cjk-custom.ttf"
func cjkFile(root string)string{if firmwareHas(root,"cjkcustom"){return cjkOwnName};return cjkPersistentName}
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
type cjkPlan struct{ selected bool; name string; data []byte; skipBackup,own bool }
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
 if cjkFile(root)==cjkOwnName{p.own=true;p.data=b;return p,nil}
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
// releaseSharedCJK gives q2-cjk.ttf back once Toolbox has a file of its own: with a language pack
// it goes and Q2 Pod copies the pack's again, else the original in the receipt returns. One
// changed since Toolbox wrote it stays.
func releaseSharedCJK(root,dataDir string)error{
 target,receipt,_,e:=persistentPaths(dataDir,cjkPersistentName);if e!=nil{return e}
 _,actual,e:=readPersistent(target,cjkFontLimit);if e!=nil{return e}
 if pack,ok:=findLangPackCJK(root);ok{
  if actual.Present&&actual.Hash!=digestBytes(pack){if e=durableRemove(target);e!=nil{return e}}
  return durableRemove(receipt)
 }
 r,e:=loadReceipt(receipt,cjkFontLimit);if os.IsNotExist(e){return nil};if e!=nil{return e}
 if actual!=r.Current&&(r.Pending==nil||actual!=*r.Pending){return durableRemove(receipt)}
 return changePersistent(dataDir,cjkPersistentName,nil)
}
// applyOwnCJK writes b as Toolbox's own file, nil for none. The font on the card is the only
// original, so there is no backup, and the old file goes first: two needn't fit.
func applyOwnCJK(dataDir string,b []byte)error{
 target:=filepath.Join(dataDir,cjkOwnName)
 if b==nil{return durableRemove(target)}
 old,e:=customRead(target,cjkFontLimit);if e==nil&&bytes.Equal(old,b){return nil}
 if e=checkDirSpace(dataDir,int64(len(b)-len(old)),4<<20,"Not enough internal storage for CJK font");e!=nil{return e}
 if e=durableRemove(target);e!=nil{return e}
 return durableFile(target,b,0644)
}
func applyCJK(root,dataDir string,p cjkPlan)error{
 if !p.selected{return nil}
 if p.own{if e:=releaseSharedCJK(root,dataDir);e!=nil{return e};return applyOwnCJK(dataDir,p.data)}
 if p.skipBackup{
  target,receipt,_,e:=persistentPaths(dataDir,cjkPersistentName);if e!=nil{return e}
  lock,e:=lockCustomEngine(filepath.Dir(receipt));if e!=nil{return e};defer lock.Close()
  _ = durableRemove(receipt)
  if p.data==nil{return durableRemove(target)}
  return durableFile(target,p.data,0644)
 }
 return changePersistent(dataDir,cjkPersistentName,p.data)
}

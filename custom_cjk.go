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
type cjkPlan struct{ selected bool; name string; data []byte }
// Firmware language_sync has priority on card mount/app install.
func checkCJKLanguagePacks(root string,desired []byte)error{
 entries,e:=os.ReadDir(root);if e!=nil{return e}
 for _,entry:=range entries{
  if !entry.IsDir()||!strings.HasPrefix(entry.Name(),".")||!token(strings.TrimPrefix(entry.Name(),".")){continue}
  dir:=filepath.Join(root,entry.Name())
  q,e:=customRead(filepath.Join(dir,"q2app"),4096);if os.IsNotExist(e){continue};if e!=nil{return e}
  lang:=false
  for _,l:=range strings.Split(string(q),"\n"){k,v,ok:=strings.Cut(strings.TrimSpace(l),"=");if ok&&strings.TrimSpace(k)=="lang"&&strings.TrimSpace(v)=="1"{lang=true;break}}
  if !lang{continue}
  path:=filepath.Join(dir,"lang","cjk.ttf")
  b,e:=customRead(path,cjkFontLimit);if os.IsNotExist(e){continue};if e!=nil{return fmt.Errorf("cannot inspect language-pack CJK font: %w",e)}
  if !bytes.Equal(b,desired){return fmt.Errorf("CJK font conflicts with language pack %s",entry.Name())}
 }
 return nil
}
func prepareCJK(root,dataDir string)(cjkPlan,error){
 var p cjkPlan
 // No selection marker: do not touch firmware's fallback.
 if _,e:=os.Lstat(selectionPath(root,customCJK));os.IsNotExist(e){return p,nil}else if e!=nil{return p,e}
 n,e:=selected(root,customCJK);if e!=nil{return p,e};p.selected=true;p.name=n
 if n==""{return p,nil}
 b,e:=readCustomAsset(root,customCJK,n);if e!=nil{return p,e}
 if e=validateFontBytes(customCJK,b);e!=nil{return p,e}
 if e=checkCJKLanguagePacks(root,b);e!=nil{return p,e}
 old,_,e:=readPersistent(filepath.Join(dataDir,cjkPersistentName),cjkFontLimit);if e!=nil{return p,e}
 if bytes.Equal(old,b){p.data=b;return p,nil}
 var fs syscall.Statfs_t;if e=syscall.Statfs(dataDir,&fs);e!=nil{return p,e}
 reserve:=uint64(16<<20)+uint64(len(b))+uint64(len(old))*2+65536
 receipt:=filepath.Join(dataDir,".q2-toolbox-backups",cjkPersistentName+".json")
 if st,e:=os.Lstat(receipt);e==nil{if !st.Mode().IsRegular(){return p,errors.New("Unsafe CJK receipt")};if uint64(st.Size())>uint64(len(old))*2{reserve+=uint64(st.Size())}}else if !os.IsNotExist(e){return p,e}
 if uint64(fs.Bavail)*uint64(fs.Bsize)<reserve{return p,errors.New("Not enough internal storage for CJK font and backup")}
 p.data=b;return p,nil
}
func applyCJK(dataDir string,p cjkPlan)error{if !p.selected{return nil};return changePersistent(dataDir,cjkPersistentName,p.data)}

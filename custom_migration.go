package main

import (
 "bytes"
 "errors"
 "fmt"
 "os"
 "path/filepath"
)

// The v2 handoff documents these library folders, but not the state.conf
// grammar. Import validated assets without guessing saved settings.
func importLegacyV2(root string)error{
 legacy:=filepath.Join(root,".customizer")
 st,e:=os.Lstat(legacy);if os.IsNotExist(e){return nil};if e!=nil{return e};if !st.IsDir(){return errors.New("Invalid Customizer directory")}
 var problems []error
 for _,k:=range []customKind{customCover,customLogo}{
  srcDir:=filepath.Join(legacy,string(k))
  st,e:=os.Lstat(srcDir);if os.IsNotExist(e){continue};if e!=nil||!st.IsDir(){problems=append(problems,fmt.Errorf("Invalid legacy %s directory",k));continue}
  entries,e:=os.ReadDir(srcDir);if e!=nil{problems=append(problems,e);continue}
  for _,entry:=range entries{
   n:=entry.Name();if !customName(k,n){continue}
   src,dst:=filepath.Join(srcDir,n),filepath.Join(customDir(root,k),n)
   if packKind(k){if !entry.IsDir(){continue};e=importLegacyPack(k,src,dst)}else{
    if !entry.Type().IsRegular(){continue}
    e=importLegacyFile(k,n,src,dst)
   }
   if e!=nil{problems=append(problems,fmt.Errorf("%s/%s: %w",k,n,e))}
  }
 }
 return errors.Join(append(problems,importLegacyDotPalettes(root,legacy))...)
}
// Only import color pairs, not retired icon, language or charging packs.
func importLegacyDotPalettes(root,legacy string)error{
 dir:=filepath.Join(legacy,"icons");st,e:=os.Lstat(dir);if os.IsNotExist(e){return nil};if e!=nil{return e};if !st.IsDir(){return errors.New("Unsafe legacy colors folder")}
 entries,e:=os.ReadDir(dir);if e!=nil{return e};var problems []error
 for _,entry:=range entries{
  n:=entry.Name();if !entry.IsDir()||!customName(customIcons,n){continue}
  src:=filepath.Join(dir,n,"dots.txt");b,e:=customRead(src,64);if os.IsNotExist(e){continue};if e!=nil{problems=append(problems,e);continue}
  if _,e=readDots(src);e!=nil{problems=append(problems,e);continue}
  dstDir:=filepath.Join(customDir(root,customIcons),n);if e=safeDir(dstDir);e!=nil{problems=append(problems,e);continue};dst:=filepath.Join(dstDir,"dots.txt")
  old,e:=customRead(dst,64);if e==nil{if !bytes.Equal(old,b){problems=append(problems,fmt.Errorf("Color palette conflict: %s",n))};continue};if !os.IsNotExist(e){problems=append(problems,e);continue}
  if e=atomicFile(dst,b);e!=nil{problems=append(problems,e)}
 }
 return errors.Join(problems...)
}
func importLegacyFile(k customKind,n,src,dst string)error{
 b,e:=customRead(src,assetLimit);if e!=nil{return e}
 if old,e:=customRead(dst,assetLimit);e==nil{if bytes.Equal(old,b){return nil};return errors.New("Customizer asset conflict")}else if !os.IsNotExist(e){return e}
 if _,e=validateCustomBytes(k,n,b);e!=nil{return e}
 return atomicFile(dst,b)
}
func legacyPackData(k customKind,path string)([]packAsset,error){
 a,e:=packAssetsAt(k,path);if e!=nil{return nil,e}
 if k==customIcons{
  b,e:=customRead(filepath.Join(path,"dots.txt"),64)
  if e==nil{if _,e=readDots(filepath.Join(path,"dots.txt"));e!=nil{return nil,e};a=append(a,packAsset{"dots.txt",b})}else if !os.IsNotExist(e){return nil,e}
 }
 return a,nil
}
func importLegacyPack(k customKind,src,dst string)error{
 a,e:=legacyPackData(k,src);if e!=nil{return e}
 if _,e=os.Lstat(dst);e==nil{
  b,e:=legacyPackData(k,dst);if e!=nil{return e}
  if len(a)!=len(b){return errors.New("Customizer pack conflict")}
  for i:=range a{if a[i].name!=b[i].name||!bytes.Equal(a[i].data,b[i].data){return errors.New("Customizer pack conflict")}}
  return nil
 }else if !os.IsNotExist(e){return e}
 stage,e:=os.MkdirTemp(filepath.Dir(dst),".import-");if e!=nil{return e};defer os.RemoveAll(stage)
 for _,v:=range a{if e=atomicFile(filepath.Join(stage,v.name),v.data);e!=nil{return e}}
 if _,e=os.Lstat(dst);!os.IsNotExist(e){return errors.New("Customizer pack destination changed")}
 return os.Rename(stage,dst)
}

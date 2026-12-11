package main

import (
 "errors"
 "os"
 "path/filepath"
 "sort"
)

// Existing per-category directories retain precedence so an upgrade cannot
// change the meaning of a saved filename. Both selectors see the union.
func sharedKinds(k customKind) []customKind {
 switch k {
 case customFont:return []customKind{customFont,customCJK}
 case customCJK:return []customKind{customCJK,customFont}
 case customBG:return []customKind{customBG,customBackdrop}
 case customBackdrop:return []customKind{customBackdrop,customBG}
 default:return []customKind{k}
 }
}
func customAssetPath(root string,k customKind,n string)(string,error){
 if !knownCustom(k)||!customName(k,n){return "",errors.New("Invalid asset name or category")}
 for _,kind:=range sharedKinds(k){
  dir:=customDir(root,kind)
  st,e:=os.Lstat(dir);if os.IsNotExist(e){continue};if e!=nil{return "",e};if !st.IsDir(){return "",errors.New("Invalid asset directory")}
  path:=filepath.Join(dir,n);st,e=os.Lstat(path)
  if os.IsNotExist(e){continue};if e!=nil{return "",e}
  if (packKind(k)&&!st.IsDir())||(!packKind(k)&&!st.Mode().IsRegular()){return "",errors.New("Invalid asset type")}
  return path,nil
 }
 return "",os.ErrNotExist
}
func readCustomAsset(root string,k customKind,n string)([]byte,error){
 path,e:=customAssetPath(root,k,n);if e!=nil{return nil,e};return customRead(path,customAssetLimit(k))
}
func listCustomAssets(root string,k customKind)[]string{
 if k==customDots{return dotItems(root)}
 out:=[]string{""};if !knownCustom(k){return out}
 seen:=map[string]bool{}
 for _,kind:=range sharedKinds(k){
  dir:=customDir(root,kind);st,e:=os.Lstat(dir);if e!=nil||!st.IsDir(){continue}
  entries,e:=os.ReadDir(dir);if e!=nil{continue}
  for _,v:=range entries{
   n:=v.Name();if seen[n]||!customName(k,n){continue}
   if _,e:=customAssetPath(root,k,n);e!=nil{continue}
   seen[n]=true;out=append(out,n)
  }
 }
 sort.Strings(out[1:]);return out
}
// Only a successful full import gets a marker. Explicit rescan retries errors
// or imports later additions. No legacy files are deleted.
func migrateLegacyCustom(root string,force bool)error{
 if e:=initCustom(root);e!=nil{return e}
 marker:=filepath.Join(customBase(root),"migration-v3.done")
 if !force{b,e:=customRead(marker,16);if e==nil&&string(b)=="3\n"{return nil};if e!=nil&&!os.IsNotExist(e){return e}}
 if e:=errors.Join(importLegacyCustom(root),importLegacyV2(root));e!=nil{return e}
 return atomicFile(marker,[]byte("3\n"))
}

func customPendingPath(root string)string{return filepath.Join(customBase(root),"custom-pending")}
func customPending(root string)bool{b,e:=customRead(customPendingPath(root),16);return e==nil&&string(b)=="1\n"}
func markCustomPending(root string)error{return atomicFile(customPendingPath(root),[]byte("1\n"))}
func clearCustomPending(root string)error{e:=os.Remove(customPendingPath(root));if os.IsNotExist(e){return nil};return e}

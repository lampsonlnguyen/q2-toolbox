package main

import (
 "bytes"
 "fmt"
 "image"
 "image/png"
 "os"
 "path/filepath"
)

var coverSizes = []struct{name string; size int}{
 {"play_defaultcover",166},{"default_album_big",98},{"default_album_flow",160},
 {"default_album_home",290},{"default_album_small",52},{"default_bigcover",292},{"default_smallcover",140},
}
const coverTargetDir = "/release/assets/default/raw/images/xx"

func coverImages(im image.Image) ([][]byte,error) {
 out:=make([][]byte,len(coverSizes))
 for i,c:=range coverSizes {
  var b bytes.Buffer
  if e:=png.Encode(&b,backgroundScale(im,c.size,c.size));e!=nil{return nil,e}
  out[i]=b.Bytes()
 }
 return out,nil
}

// Prepare every image and check mount ownership before changing any target.
// On failure detach only mounts installed by this attempt; stock remains available.
func applyCovers(root string) error {
 n,e:=selected(root,customCover);if e!=nil{return e}
 var data [][]byte
 if n!="" {
  b,e:=customRead(filepath.Join(customDir(root,customCover),n),assetLimit);if e!=nil{return e}
  im,e:=backgroundImage(b);if e!=nil{return e}
  data,e=coverImages(im);if e!=nil{return e}
 }
 for _,c:=range coverSizes {
  src:=filepath.Join(customTmp,"cover-"+c.name+".png")
  dst:=filepath.Join(coverTargetDir,c.name+".png")
  if _,e:=ownedMount(src,dst);e!=nil{return e}
  if n!="" {st,e:=os.Lstat(dst);if e!=nil{return e};if !st.Mode().IsRegular(){return fmt.Errorf("Invalid cover target: %s",dst)}}
 }
 for _,c:=range coverSizes {
  if e:=detachOwned(filepath.Join(customTmp,"cover-"+c.name+".png"),filepath.Join(coverTargetDir,c.name+".png"));e!=nil{return e}
 }
 if n==""{return nil}
 for i,c:=range coverSizes {
  src:=filepath.Join(customTmp,"cover-"+c.name+".png")
  dst:=filepath.Join(coverTargetDir,c.name+".png")
  if e:=bindAsset(src,dst,data[i]);e!=nil{
   for _,old:=range coverSizes[:i]{_ = detachOwned(filepath.Join(customTmp,"cover-"+old.name+".png"),filepath.Join(coverTargetDir,old.name+".png"))}
   return fmt.Errorf("Apply cover %s: %w",c.name,e)
  }
 }
 return nil
}

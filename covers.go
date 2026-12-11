package main

import (
 "bytes"
 "image"
 "image/png"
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


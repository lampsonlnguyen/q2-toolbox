package main
import("testing";"image";"image/color";"encoding/binary";"strings")
func TestRGBAFormat(t *testing.T){
 p:=pack{ID:"space",Version:"2-abc",Title:"Space",Count:1,Bytes:100,Digest:strings.Repeat("a",64),Tag:"pack-space-2-abc"}
 if packImageBytes(p)!=480000||packExt(p)!=".rgba8888"{t.Fatal("format")}
 row:=packRow(p);if _,e:=parseCatalog([]byte("AMBIENT-PACKS-1\n"+row));e==nil{t.Fatal("legacy accepted new pack")}
 if _,e:=parseCatalog([]byte("AMBIENT-PACKS-2\n"+row));e!=nil{t.Fatal(e)}
 raw:=make([]byte,rgbaBytes);copy(raw,[]byte{19,123,231,255})
 im:=image.NewRGBA(image.Rect(0,0,375,320));drawRGBA(im,raw)
 if im.RGBAAt(0,0)!=(color.RGBA{19,123,231,255}){t.Fatal("channel order")}
 thumb:=resizeRaw(raw,94,80);if binary.LittleEndian.Uint16(thumb)!=uint16(19>>3)<<11|uint16(123>>2)<<5|uint16(231>>3){t.Fatal("thumbnail")}
}

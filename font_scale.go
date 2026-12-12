package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	fontAssetLimit    = 16 * 1024 * 1024
	tmpHeadroomBytes  = 4 * 1024 * 1024
	dataHeadroomBytes = 2 * 1024 * 1024
	copyChunkBytes    = 32 * 1024
)


type fontScaleOption struct {
	id    string
	label string
	pct   int
}

// Options adjust TTF hhea/OS2 vertical metrics in-place on the /tmp copy.
// Q2 Pod's stb_truetype scales glyphs by pixelHeight / (ascent - descent),
// where the stock default.ttf has (ascent - descent) / UPM = 299 / 256.
var fontScaleOptions = []fontScaleOption{
	{id: "extra-large", label: "Extra Large", pct: 130},
	{id: "large", label: "Large", pct: 115},
	{id: "", label: "Default", pct: 100},
	{id: "small", label: "Small", pct: 90},
	{id: "extra-small", label: "Extra Small", pct: 80},
}

func fontScalePath(root string) string {
	return filepath.Join(customBase(root), "active_font_scale.txt")
}

func fontScaleByID(id string) (fontScaleOption, bool) {
	for _, opt := range fontScaleOptions {
		if opt.id == id {
			return opt, true
		}
	}
	return fontScaleOption{}, false
}

func fontScaleLabel(id string) string {
	if opt, ok := fontScaleByID(id); ok {
		return opt.label
	}
	return "Default"
}

func selectedFontScale(root string) (string, error) {
	b, e := customRead(fontScalePath(root), 64)
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	id := strings.TrimRight(string(b), "\r\n")
	if _, ok := fontScaleByID(id); !ok {
		return "", errors.New("Invalid saved font size")
	}
	return id, nil
}

func saveFontScale(root, id string) error {
	if _, ok := fontScaleByID(id); !ok {
		return errors.New("Invalid font size")
	}
	if e := initCustom(root); e != nil {
		return e
	}
	return atomicFile(fontScalePath(root), []byte(id+"\n"))
}

// validateFontFile checks size bounds and SFNT table directory without loading the whole TTF into RAM.
func validateFontFile(path string, limit int64) (int64,error) {
 f,size,e:=openFontSource(path,limit);if e!=nil{return 0,e};defer f.Close()
 _,_,e=validatedFontReader(customFont,f,size);return size,e
}

func copyFileAtomic(src, dst string, limit int64) error {
	in, _, e := openFontSource(src,limit)
	if e != nil {
		return e
	}
	defer in.Close()
	tmp, e := os.CreateTemp(filepath.Dir(dst), ".tmp-")
	if e != nil {
		return e
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	buf := make([]byte, copyChunkBytes)
	n, e := io.CopyBuffer(tmp, io.LimitReader(in, limit+1), buf)
	if e==nil{e=tmp.Sync()}
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if n > limit {
		return errors.New("File too large")
	}
	return os.Rename(tmpName, dst)
}

func filesEqual(a, b string, limit int64) (bool, error) {
	sa, e := os.Lstat(a)
	if e != nil {
		return false, e
	}
	sb, e := os.Lstat(b)
	if e != nil {
		return false, e
	}
	if !sa.Mode().IsRegular() || !sb.Mode().IsRegular() || sa.Size() > limit || sb.Size() > limit {
		return false, errors.New("Invalid or oversized file")
	}
	if sa.Size() != sb.Size() {
		return false, nil
	}
	fa, e := os.Open(a)
	if e != nil {
		return false, e
	}
	defer fa.Close()
	fb, e := os.Open(b)
	if e != nil {
		return false, e
	}
	defer fb.Close()
	ba, bb := make([]byte, copyChunkBytes), make([]byte, copyChunkBytes)
	for {
		na, ea := io.ReadFull(fa, ba)
		nb, eb := io.ReadFull(fb, bb)
		if na != nb || !bytes.Equal(ba[:na], bb[:nb]) {
			return false, nil
		}
		if ea == io.EOF || ea == io.ErrUnexpectedEOF {
			if eb != io.EOF && eb != io.ErrUnexpectedEOF {
				return false, eb
			}
			return true, nil
		}
		if ea != nil {
			return false, ea
		}
		if eb != nil {
			return false, eb
		}
	}
}

func checkDirSpace(dir string, need, headroom int64, msg string) error {
	var st syscall.Statfs_t
	if e := syscall.Statfs(dir, &st); e != nil {
		return e
	}
	avail := int64(st.Bavail) * int64(st.Bsize)
	if avail < need+headroom {
		return errors.New(msg)
	}
	return nil
}

func checkTmpSpace(dir string, need int64) error {
	return checkDirSpace(dir, need, tmpHeadroomBytes, "Not enough RAM in /tmp for font")
}

func sfntChecksum(f *os.File, off, length int64) (uint32, error) {
	if _, e := f.Seek(off, io.SeekStart); e != nil {
		return 0, e
	}
	buf := make([]byte, copyChunkBytes)
	var sum uint32
	rem := length
	for rem > 0 {
		want := int64(len(buf))
		if want > rem {
			want = rem
		}
		n, e := io.ReadFull(f, buf[:want])
		if e != nil {
			return 0, e
		}
		rem -= int64(n)
		full := n &^ 3
		for i := 0; i < full; i += 4 {
			sum += binary.BigEndian.Uint32(buf[i : i+4])
		}
		if rem == 0 && full < n {
			var tail [4]byte
			copy(tail[:], buf[full:n])
			sum += binary.BigEndian.Uint32(tail[:])
		}
	}
	return sum, nil
}

func fontScaleConfigured(root string)(bool,error){
 _,e:=os.Lstat(fontScalePath(root));if os.IsNotExist(e){return false,nil};return e==nil,e
}
func sumFontBytes(b []byte)uint32{
 var sum uint32
 for len(b)>=4{sum+=binary.BigEndian.Uint32(b);b=b[4:]}
 if len(b)>0{var tail [4]byte;copy(tail[:],b);sum+=binary.BigEndian.Uint32(tail[:])}
 return sum
}
// systemFontBytes sizes a custom system font: capitals as stock's at the saved Font Size.
func systemFontBytes(root string,b []byte)([]byte,error){
 id,e:=selectedFontScale(root);if e!=nil{return nil,e}
 return fitFontBytes(customFont,b,id,fitCap,stockCapRatio)
}
// stockFontBytes scales stock's own face by the Font Size percentage.
func stockFontBytes(b []byte,id string)([]byte,error){return fitFontBytes(customFont,b,id,fitRelative,0)}
// cjkFontBytes gives a CJK fallback stock's line per em, as a language pack's cjk.ttf has. It
// is persistent while the system font overlay is not, so it never takes Font Size: after a
// restart it still sits beside stock's own CJK at stock's size.
func cjkFontBytes(b []byte)([]byte,error){return fitFontBytes(customCJK,b,"",fitEm,0)}
// scaleFontBytes is a custom system font at Font Size id (tests and previews).
func scaleFontBytes(k customKind,b []byte,id string)([]byte,error){return fitFontBytes(k,b,id,fitCap,stockCapRatio)}

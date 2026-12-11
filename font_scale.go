package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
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

var cjkFontTarget = "/mnt/data/q2-cjk.ttf"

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
func validateFontFile(path string, limit int64) (int64, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return 0, e
	}
	if !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > limit {
		return 0, errors.New("Invalid or oversized file")
	}
	f, e := os.Open(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	var hdr [12]byte
	if _, e := io.ReadFull(f, hdr[:]); e != nil {
		return 0, errors.New("Expected TrueType font")
	}
	ver := binary.BigEndian.Uint32(hdr[:4])
	if ver != 0x00010000 && ver != 0x74727565 {
		return 0, errors.New("Expected TrueType font")
	}
	n := int(binary.BigEndian.Uint16(hdr[4:6]))
	if n < 1 || n > 256 || int64(12+16*n) > st.Size() {
		return 0, errors.New("Invalid font directory")
	}
	dir := make([]byte, 16*n)
	if _, e := io.ReadFull(f, dir); e != nil {
		return 0, errors.New("Invalid font directory")
	}
	required := map[string]bool{
		"cmap": false, "head": false, "hhea": false,
		"hmtx": false, "maxp": false, "loca": false, "glyf": false,
	}
	for i := 0; i < n; i++ {
		p := dir[16*i:]
		off := uint64(binary.BigEndian.Uint32(p[8:12]))
		size := uint64(binary.BigEndian.Uint32(p[12:16]))
		if off+size > uint64(st.Size()) {
			return 0, errors.New("Invalid font table")
		}
		tag := string(p[:4])
		if _, ok := required[tag]; ok && size > 0 {
			required[tag] = true
		}
	}
	for _, ok := range required {
		if !ok {
			return 0, errors.New("Missing TrueType table")
		}
	}
	return st.Size(), nil
}

func copyFileAtomic(src, dst string, limit int64) error {
	in, e := os.Open(src)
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
		return nil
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

func computeScaledMetrics(upm, origAsc, origDesc int, scaleID string) (int16, int16, error) {
	opt, ok := fontScaleByID(scaleID)
	if !ok {
		return 0, 0, errors.New("Invalid font size")
	}
	if opt.pct == 0 {
		return int16(origAsc), int16(origDesc), nil
	}
	if upm < 16 || upm > 16384 {
		return 0, 0, errors.New("Invalid font unitsPerEm")
	}
	targetSpan := int(math.Round(float64(upm) * (299.0 / 256.0) * (100.0 / float64(opt.pct))))
	if targetSpan < 16 {
		targetSpan = 16
	}
	if targetSpan > 32000 {
		targetSpan = 32000
	}
	ascRatio := 230.0 / 299.0
	if origAsc > 0 && origDesc < 0 {
		r := float64(origAsc) / float64(origAsc-origDesc)
		if r < 0.70 {
			r = 0.70
		} else if r > 0.85 {
			r = 0.85
		}
		ascRatio = r
	}
	newAsc := int16(math.Round(float64(targetSpan) * ascRatio))
	newDesc := -int16(targetSpan - int(newAsc))
	return newAsc, newDesc, nil
}

// patchFontMetricsFile adjusts hhea and OS/2 vertical metrics in-place on a copy
// so desktop fonts render at Q2-native or user-selected scale without touching glyf.
func patchFontMetricsFile(path, scaleID string) error {
	if _, ok := fontScaleByID(scaleID); !ok {
		return errors.New("Invalid font size")
	}
	f, e := os.OpenFile(path, os.O_RDWR, 0)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return e
	}
	var hdr [12]byte
	if _, e := f.ReadAt(hdr[:], 0); e != nil {
		return errors.New("Expected TrueType font")
	}
	n := int(binary.BigEndian.Uint16(hdr[4:6]))
	if n < 1 || n > 256 || int64(12+16*n) > st.Size() {
		return errors.New("Invalid font directory")
	}
	dir := make([]byte, 16*n)
	if _, e := f.ReadAt(dir, 12); e != nil {
		return errors.New("Invalid font directory")
	}
	type tblRef struct {
		idx int
		off int64
		len int64
		ok  bool
	}
	var headT, hheaT, os2T tblRef
	for i := 0; i < n; i++ {
		p := dir[16*i:]
		ref := tblRef{
			idx: i,
			off: int64(binary.BigEndian.Uint32(p[8:12])),
			len: int64(binary.BigEndian.Uint32(p[12:16])),
			ok:  true,
		}
		switch string(p[:4]) {
		case "head":
			headT = ref
		case "hhea":
			hheaT = ref
		case "OS/2":
			os2T = ref
		}
	}
	if !headT.ok || headT.len < 54 || !hheaT.ok || hheaT.len < 36 {
		return errors.New("Missing TrueType table")
	}
	var upmBuf [2]byte
	if _, e := f.ReadAt(upmBuf[:], headT.off+18); e != nil {
		return e
	}
	upm := int(binary.BigEndian.Uint16(upmBuf[:]))
	var hheaBuf [4]byte
	if _, e := f.ReadAt(hheaBuf[:], hheaT.off+4); e != nil {
		return e
	}
	origAsc := int(int16(binary.BigEndian.Uint16(hheaBuf[0:2])))
	origDesc := int(int16(binary.BigEndian.Uint16(hheaBuf[2:4])))

	newAsc, newDesc, e := computeScaledMetrics(upm, origAsc, origDesc, scaleID)
	if e != nil {
		return e
	}

	// Patch hhea ascent/descent
	binary.BigEndian.PutUint16(hheaBuf[0:2], uint16(newAsc))
	binary.BigEndian.PutUint16(hheaBuf[2:4], uint16(newDesc))
	if _, e := f.WriteAt(hheaBuf[:], hheaT.off+4); e != nil {
		return e
	}

	// Patch OS/2 usWinAscent/usWinDescent if present
	patchedOS2 := false
	if os2T.ok && os2T.len >= 78 {
		var winBuf [4]byte
		binary.BigEndian.PutUint16(winBuf[0:2], uint16(newAsc))
		binary.BigEndian.PutUint16(winBuf[2:4], uint16(-newDesc))
		if _, e := f.WriteAt(winBuf[:], os2T.off+74); e != nil {
			return e
		}
		patchedOS2 = true
	}

	// Zero head.checkSumAdjustment before recomputing table and file checksums
	var zero4 [4]byte
	if _, e := f.WriteAt(zero4[:], headT.off+8); e != nil {
		return e
	}

	updateDirSum := func(t tblRef) error {
		sum, e := sfntChecksum(f, t.off, t.len)
		if e != nil {
			return e
		}
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], sum)
		_, e = f.WriteAt(b[:], int64(12+16*t.idx+4))
		return e
	}
	if e := updateDirSum(hheaT); e != nil {
		return e
	}
	if patchedOS2 {
		if e := updateDirSum(os2T); e != nil {
			return e
		}
	}
	if e := updateDirSum(headT); e != nil {
		return e
	}

	total, e := sfntChecksum(f, 0, st.Size())
	if e != nil {
		return e
	}
	var adj [4]byte
	binary.BigEndian.PutUint32(adj[:], uint32(0xB1B0AFBA)-total)
	if _, e := f.WriteAt(adj[:], headT.off+8); e != nil {
		return e
	}
	return f.Close()
}

// applyFontFile streams src into customTmp, patches metrics if configured, and bind-mounts it.
func applyFontFile(root, srcPath string, size int64) error {
	if e := checkTmpSpace(customTmp, size); e != nil {
		return e
	}
	scaleID, e := selectedFontScale(root)
	if e != nil {
		return e
	}
	dst := filepath.Join(customTmp, "font.ttf")
	if e := detachOwned(dst, fontTarget); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(customTmp, ".font-")
	if e != nil {
		return e
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	if e := copyFileAtomic(srcPath, tmpName, fontAssetLimit); e != nil {
		return e
	}
	if e := patchFontMetricsFile(tmpName, scaleID); e != nil {
		return e
	}
	if e := os.Rename(tmpName, dst); e != nil {
		return e
	}
	return syscall.Mount(dst, fontTarget, "", syscall.MS_BIND, "")
}

// applyCJKFont installs the selected CJK font persistently to /mnt/data/q2-cjk.ttf
// using streaming copy and the active Font Size scale, or removes it for Stock.
func applyCJKFont(root string) error {
	n, e := selected(root, customCJK)
	if e != nil {
		return e
	}
	if n == "" {
		if e := os.Remove(cjkFontTarget); e != nil && !os.IsNotExist(e) {
			return e
		}
		return nil
	}
	srcPath, e := customAssetPath(root, customCJK, n)
	if e != nil {
		return e
	}
	sz, e := validateFontFile(srcPath, fontAssetLimit)
	if e != nil {
		return e
	}
	dir := filepath.Dir(cjkFontTarget)
	if e := safeDir(dir); e != nil {
		return e
	}
	if e := checkDirSpace(dir, sz, dataHeadroomBytes, "Not enough space in /mnt/data for CJK font"); e != nil {
		return e
	}
	scaleID, e := selectedFontScale(root)
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(dir, ".cjk-")
	if e != nil {
		return e
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	if e := copyFileAtomic(srcPath, tmpName, fontAssetLimit); e != nil {
		return e
	}
	if e := patchFontMetricsFile(tmpName, scaleID); e != nil {
		return e
	}
	return os.Rename(tmpName, cjkFontTarget)
}

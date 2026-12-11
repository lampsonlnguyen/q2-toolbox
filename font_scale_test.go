package main

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func buildMinimalTTF(t *testing.T, upm uint16, asc, desc int16, glyfPad int) []byte {
	t.Helper()
	type tbl struct {
		tag  string
		data []byte
	}
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:20], upm)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[4:6], uint16(asc))
	binary.BigEndian.PutUint16(hhea[6:8], uint16(desc))
	os2 := make([]byte, 96)
	binary.BigEndian.PutUint16(os2[74:76], uint16(asc))
	binary.BigEndian.PutUint16(os2[76:78], uint16(-desc))
	glyf := make([]byte, max(16, glyfPad))

	tables := []tbl{
		{"OS/2", os2},
		{"cmap", make([]byte, 16)},
		{"glyf", glyf},
		{"head", head},
		{"hhea", hhea},
		{"hmtx", make([]byte, 16)},
		{"loca", make([]byte, 16)},
		{"maxp", make([]byte, 32)},
	}
	dirLen := 12 + 16*len(tables)
	out := make([]byte, dirLen)
	binary.BigEndian.PutUint32(out[0:4], 0x00010000)
	binary.BigEndian.PutUint16(out[4:6], uint16(len(tables)))
	for i, tb := range tables {
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		off := len(out)
		out = append(out, tb.data...)
		var sum uint32
		for j := 0; j < len(tb.data); j += 4 {
			var word [4]byte
			copy(word[:], tb.data[j:])
			sum += binary.BigEndian.Uint32(word[:])
		}
		rec := out[12+16*i : 12+16*(i+1)]
		copy(rec[0:4], tb.tag)
		binary.BigEndian.PutUint32(rec[4:8], sum)
		binary.BigEndian.PutUint32(rec[8:12], uint32(off))
		binary.BigEndian.PutUint32(rec[12:16], uint32(len(tb.data)))
	}
	return out
}

func TestValidateFontFileAllowsOver8MiB(t *testing.T) {
	dir := t.TempDir()
	// 10.5 MiB valid TTF (similar to Q2Native-PingFangCJK.ttf)
	bigPath := filepath.Join(dir, "big.ttf")
	raw := buildMinimalTTF(t, 2048, 2171, -696, 10*1024*1024+512*1024)
	if e := os.WriteFile(bigPath, raw, 0600); e != nil {
		t.Fatal(e)
	}
	sz, e := validateFontFile(bigPath, fontAssetLimit)
	if e != nil || sz != int64(len(raw)) {
		t.Fatalf("expected 10.5 MiB TTF to pass, got sz=%d err=%v", sz, e)
	}
	// Rejects >16 MiB
	if _, e := validateFontFile(bigPath, 8*1024*1024); e == nil {
		t.Fatal("expected oversized rejection when limit is 8 MiB")
	}
	// Rejects OTF/CFF
	otf := filepath.Join(dir, "cff.ttf")
	b := append([]byte(nil), raw[:4096]...)
	copy(b[:4], "OTTO")
	if e := os.WriteFile(otf, b, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := validateFontFile(otf, fontAssetLimit); e == nil {
		t.Fatal("expected CFF/OTF rejection")
	}
}

func TestPatchFontMetricsFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "desktop.ttf")
	// Desktop CJK font: UPM=2048, ascent=2171, descent=-696 (span=2867, 1.40x UPM -> looks small on Q2)
	raw := buildMinimalTTF(t, 2048, 2171, -696, 4096)
	if e := os.WriteFile(p, raw, 0600); e != nil {
		t.Fatal(e)
	}
	// Default normalizes desktop font span to round(2048 * 299 / 256) = 2392
	if e := patchFontMetricsFile(p, ""); e != nil {
		t.Fatal(e)
	}
	if _, e := validateFontFile(p, fontAssetLimit); e != nil {
		t.Fatal("patched font failed validation:", e)
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, _ := f.Stat()
	total, e := sfntChecksum(f, 0, st.Size())
	if e != nil {
		t.Fatal(e)
	}
	if total != 0xB1B0AFBA {
		t.Fatalf("whole-file SFNT checksum mismatch: got 0x%08x want 0xB1B0AFBA", total)
	}

	patched, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	n := int(binary.BigEndian.Uint16(patched[4:6]))
	var hheaOff, os2Off uint32
	for i := 0; i < n; i++ {
		rec := patched[12+16*i : 12+16*(i+1)]
		tag := string(rec[:4])
		off := binary.BigEndian.Uint32(rec[8:12])
		if tag == "hhea" {
			hheaOff = off
		} else if tag == "OS/2" {
			os2Off = off
		}
	}
	asc := int16(binary.BigEndian.Uint16(patched[hheaOff+4 : hheaOff+6]))
	desc := int16(binary.BigEndian.Uint16(patched[hheaOff+6 : hheaOff+8]))
	span := int(asc) - int(desc)
	if span != 2392 {
		t.Fatalf("auto span=%d (asc=%d desc=%d), want 2392", span, asc, desc)
	}
	winAsc := binary.BigEndian.Uint16(patched[os2Off+74 : os2Off+76])
	winDesc := binary.BigEndian.Uint16(patched[os2Off+76 : os2Off+78])
	if int(winAsc) != int(asc) || int(winDesc) != -int(desc) {
		t.Fatalf("OS/2 mismatch: winAsc=%d winDesc=%d vs hhea %d/%d", winAsc, winDesc, asc, desc)
	}
}

func TestFontSizeMenuFlow(t *testing.T) {
	s, _, _ := flow(t)
	s.root = t.TempDir()
	s.home = true
	selectMenuID(t, s, menuFonts)
	selectMenuID(t, s, "font-size")
	if !s.fontScale || s.home {
		t.Fatal("font-size screen did not open")
	}
	// Default is index 2; pressing Prev moves to Large (index 1)
	s.press(keyPrev)
	s.press(keyCentre)
	id, e := selectedFontScale(s.root)
	if e != nil || id != "large" {
		t.Fatalf("saved font scale=%q err=%v, want large", id, e)
	}
	if !s.customDirty || !customPending(s.root) {
		t.Fatal("font scale selection did not mark pending")
	}
	s.press(keyReturn)
	if !s.home || s.fontScale || s.menuPage != menuFonts {
		t.Fatal("return did not go back to Fonts menu")
	}
}

func TestApplyCJKFont(t *testing.T) {
	root := t.TempDir()
	if e := initCustom(root); e != nil {
		t.Fatal(e)
	}
	raw := buildMinimalTTF(t, 2048, 2171, -696, 4096)
	if e := os.WriteFile(filepath.Join(customDir(root, customCJK), "cjk.ttf"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	if e := saveSelection(root, customCJK, "cjk.ttf"); e != nil {
		t.Fatal(e)
	}
	if e := saveFontScale(root, "large"); e != nil {
		t.Fatal(e)
	}

	origTarget := cjkFontTarget
	cjkFontTarget = filepath.Join(t.TempDir(), "q2-cjk.ttf")
	defer func() { cjkFontTarget = origTarget }()

	if e := applyCJKFont(root); e != nil {
		t.Fatal(e)
	}
	if _, e := validateFontFile(cjkFontTarget, fontAssetLimit); e != nil {
		t.Fatal("installed CJK font failed validation:", e)
	}
	f, e := os.Open(cjkFontTarget)
	if e != nil {
		t.Fatal(e)
	}
	st, _ := f.Stat()
	total, e := sfntChecksum(f, 0, st.Size())
	f.Close()
	if e != nil || total != 0xB1B0AFBA {
		t.Fatalf("installed CJK checksum mismatch: 0x%08x err=%v", total, e)
	}

	// Resetting to Stock removes q2-cjk.ttf cleanly
	if e := saveSelection(root, customCJK, ""); e != nil {
		t.Fatal(e)
	}
	if e := applyCJKFont(root); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(cjkFontTarget); !os.IsNotExist(e) {
		t.Fatalf("expected q2-cjk.ttf removed on Stock, got err=%v", e)
	}
}

func TestRenderFontPreviewRealTTF(t *testing.T) {
	realFont := os.Getenv("Q2_TEST_FONT")
	if realFont == "" {
		t.Skip("Q2_TEST_FONT not set")
	}
	if _, e := os.Stat(realFont); e != nil {
		t.Skip("Q2_TEST_FONT not present")
	}
	bg := color.RGBA{32, 34, 38, 255}
	ink := color.RGBA{245, 245, 245, 255}
	quiet := color.RGBA{165, 170, 178, 255}
	for _, tc := range []struct {
		sc   string
		mode fontPreviewMode
	}{
		{"", previewSystem},
		{"", previewCJK},
		{"large", previewScale},
		{"extra-small", previewScale},
	} {
		im, e := renderFontPreview(realFont, tc.sc, tc.mode, 331, 74, bg, ink, quiet)
		if e != nil {
			t.Fatalf("renderFontPreview(%q, %d) failed: %v", tc.sc, tc.mode, e)
		}
		nonBg := 0
		for y := 0; y < 74; y++ {
			for x := 0; x < 331; x++ {
				if im.RGBAAt(x, y) != bg {
					nonBg++
				}
			}
		}
		if nonBg < 300 {
			t.Fatalf("renderFontPreview(%q, %d) drew too few pixels: %d", tc.sc, tc.mode, nonBg)
		}
	}
	if outDir := os.Getenv("Q2_DUMP_PREVIEW"); outDir != "" {
		s, _, _ := flow(t)
		s.root = t.TempDir()
		if e := initCustom(s.root); e != nil {
			t.Fatal(e)
		}
		if e := copyFileAtomic(realFont, filepath.Join(customDir(s.root, customFont), "Q2Native-PingFangCJK.ttf"), fontAssetLimit); e != nil {
			t.Fatal(e)
		}
		_ = saveSelection(s.root, customFont, "Q2Native-PingFangCJK.ttf")

		im := image.NewRGBA(image.Rect(0, 0, viewW, viewH))
		s.home = true
		s.homeIndex = 2
		s.draw(im)
		if f, err := os.Create(filepath.Join(outDir, "home_scrollbar_preview.png")); err == nil {
			_ = png.Encode(f, im)
			f.Close()
		}

		s.home = false
		s.openFontScale()
		s.draw(im)
		if f, err := os.Create(filepath.Join(outDir, "font_size_preview.png")); err == nil {
			_ = png.Encode(f, im)
			f.Close()
		}
	}
}


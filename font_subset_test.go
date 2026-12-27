package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Read by another parser, each character the firmware draws from the theme
// faces has the font's own outline and width, and nothing else is kept.
func TestThemeFaceKeepsItsCharacters(t *testing.T) {
	cut, e := themeFace(goregular.TTF)
	if e != nil {
		t.Fatal(e)
	}
	if e = fontData(cut); e != nil {
		t.Fatal(e)
	}
	// This parser wants a post table, which stb_truetype never reads.
	tables := map[string][]byte{"post": append([]byte{0, 3, 0, 0}, make([]byte, 28)...)}
	for tag, v := range sfntTables(cut) {
		tables[tag] = cut[v.off : v.off+v.size]
	}
	parsed, e := sfnt.Parse(sfntBytes(tables))
	if e != nil {
		t.Fatal(e)
	}
	whole, e := sfnt.Parse(goregular.TTF)
	if e != nil {
		t.Fatal(e)
	}
	in := func(r rune) bool {
		for _, v := range themeFaceRanges {
			if r >= v[0] && r <= v[1] {
				return true
			}
		}
		return false
	}
	glyph := func(f *sfnt.Font, r rune) (sfnt.GlyphIndex, []sfnt.Segment, fixed.Int26_6) {
		var b sfnt.Buffer
		g, e := f.GlyphIndex(&b, r)
		if e != nil {
			t.Fatal(e)
		}
		s, e := f.LoadGlyph(&b, g, fixed.I(2048), nil)
		if e != nil {
			t.Fatalf("U+%04X: %v", r, e)
		}
		s = append([]sfnt.Segment(nil), s...)
		w, e := f.GlyphAdvance(&b, g, fixed.I(2048), font.HintingNone)
		if e != nil {
			t.Fatal(e)
		}
		return g, s, w
	}
	kept := 0
	for r := rune(0x20); r < 0x10000; r++ {
		g, want, width := glyph(whole, r)
		c, got, w := glyph(parsed, r)
		if (c != 0) != (g != 0 && in(r)) {
			t.Fatalf("U+%04X is %d in the cut", r, c)
		}
		if c != 0 {
			if kept++; w != width || !reflect.DeepEqual(got, want) {
				t.Fatalf("U+%04X differs", r)
			}
		}
	}
	if kept < 400 || cmapGlyph(cut, 'é') == 0 {
		t.Fatal(kept, "characters")
	}
	if _, e = themeFace([]byte("stock")); e == nil {
		t.Fatal("no Basic Latin")
	}
}

// A font of any size stands in: what goes to /tmp is the cut.
func TestThemeFacesStaySmall(t *testing.T) {
	root := t.TempDir()
	tmp, m := overlayFixture(t)
	if e := initCustom(root); e != nil {
		t.Fatal(e)
	}
	big := append(bytes.Clone(goregular.TTF), make([]byte, 10<<20)...)
	if e := os.WriteFile(filepath.Join(customDir(root, customFont), "Big.ttf"), big, 0600); e != nil {
		t.Fatal(e)
	}
	if e := saveSelection(root, customFont, "Big.ttf"); e != nil {
		t.Fatal(e)
	}
	p, e := buildOverlayPlan(root, tmp, m)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"bold.ttf", "classic-light.ttf"} {
		d, _ := planChange(p, k)
		if d == nil || len(d) > len(goregular.TTF) {
			t.Fatal(k, len(d))
		}
		// Sized as the whole font would be.
		want, e := fitFontBytes(customFont, bytes.Clone(goregular.TTF), "", fitCap, stockCapRatio)
		if e != nil {
			t.Fatal(e)
		}
		a, b := sfntTables(d)["hhea"], sfntTables(want)["hhea"]
		if !bytes.Equal(d[a.off+4:a.off+8], want[b.off+4:b.off+8]) {
			t.Fatal(k, "line")
		}
	}
}

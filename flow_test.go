package main

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// flow is a store over a temporary card: "space" is installed, "night" isn't.
func flow(t *testing.T) (*store, pack, pack) {
	t.Helper()
	root := t.TempDir()
	cache := filepath.Join(root, "cache")
	p := pack{ID: "space", Title: "Space", Version: "1", Digest: strings.Repeat("a", 64), Tag: "pack-space-1", Count: 8, Bytes: 1 << 20}
	q := p
	q.ID, q.Title, q.Tag = "night", "Night", "pack-night-1"
	dir := filepath.Join(root, key(p))
	for _, d := range []string{cache, dir} {
		if e := os.Mkdir(d, 0755); e != nil {
			t.Fatal(e)
		}
	}
	files := map[string][]byte{".pack": []byte(p.Digest + "\n" + packRow(p) + "\n")}
	for _, c := range "abcdefgh" {
		files["space-"+string(c)+".rgb565"] = make([]byte, imageBytes)
	}
	for name, b := range files {
		if e := os.WriteFile(filepath.Join(dir, name), b, 0644); e != nil {
			t.Fatal(e)
		}
	}
	return &store{dir: root, cache: cache, packs: []pack{p, q}, local: localPacks(root), results: make(chan result, 1),
		previews: map[string][]byte{}, failed: map[string]bool{}, favorites: map[string]bool{}}, p, q
}

func (s *store) press(code int) {
	s.handle(event{kind: 'k', act: 'u', code: code}, &wheelMotion{units: 1})
}
func (s *store) tap(x, y int) {
	s.handle(event{kind: 't', act: 'd', x: x, y: y}, &wheelMotion{units: 1})
	s.handle(event{kind: 't', act: 'u', x: x, y: y}, &wheelMotion{units: 1})
}
func (s *store) turn(n int) { s.handle(event{kind: 'w', code: -n}, &wheelMotion{units: 16}) }

func TestRemoveFlow(t *testing.T) {
	s, p, _ := flow(t)
	if s.tap(200, rowsTop()+rowHeight+1); s.index != 1 || s.gallery != nil {
		t.Fatal("a tap on another row chooses it", s.index)
	}
	s.tap(200, rowsTop()+1)
	if s.tap(200, rowsTop()+1); s.gallery == nil || s.gallery.ID != p.ID || len(s.images) != 8 {
		t.Fatal("a tap on the chosen row opens it")
	}
	if s.tap(100, actionTop()+1); !s.confirm {
		t.Fatal("the button asks")
	}
	if s.requestThumb(); s.busy != "" {
		t.Error("a request behind the prompt")
	}
	for _, leave := range []func(){
		func() { s.press(keyCentre) }, func() { s.press(keyReturn) },
		func() { _, _, y := promptBox(); s.tap(187, y+1) },
	} {
		if leave(); s.confirm || s.gallery == nil || !installed(s.dir, p) {
			t.Fatal("Cancel keeps the pack and its page")
		}
		if s.press(keyPlay); !s.confirm || s.confirmRow != 0 {
			t.Fatal("Play/Pause asks, from Cancel")
		}
	}
	s.turn(1)
	if s.press(keyCentre); installed(s.dir, p) || s.gallery != nil || len(s.local) != 0 || s.message != "Pack removed" {
		t.Error("Remove", s.gallery, s.local, s.message)
	}
}

func TestClearFlow(t *testing.T) {
	s, _, _ := flow(t)
	file := filepath.Join(s.cache, "x.rgb565")
	if e := os.WriteFile(file, make([]byte, 9), 0644); e != nil {
		t.Fatal(e)
	}
	there := func() bool { _, e := os.Stat(file); return e == nil }
	if s.tap(310, 10); !s.settings || s.storage.cache != 9 || s.storage.images != 8 {
		t.Fatal("the dots open Settings", s.storage)
	}
	if s.press(keyReturn); s.settings {
		t.Fatal("Return leaves Settings")
	}
	s.tap(310, 10)
	if s.tap(187, settingsTop()+pageRow()+1); !s.confirm || !there() {
		t.Fatal("Clear Preview Cache asks")
	}
	if s.press(keyCentre); s.confirm || !there() {
		t.Fatal("Cancel keeps the cache")
	}
	if s.turn(3); s.settingsRow != 1 {
		t.Fatal("the last row")
	}
	s.press(keyCentre)
	s.turn(1)
	if s.press(keyCentre); s.confirm || there() || s.storage.cache != 0 || s.message != "Preview cache cleared" {
		t.Error("Clear", s.message)
	}
	s.turn(-3)
	s.busy = "PREVIEW" // so that nothing is fetched
	if s.press(keyCentre); s.settings || s.confirm {
		t.Error("Refresh Catalog leaves Settings")
	}
	s.message = ""
	if s.openSettings(); s.settings || s.message == "" {
		t.Error("Settings while something is in progress")
	}
}

func TestGalleryTouch(t *testing.T) {
	s, p, _ := flow(t)
	s.openGallery(p)
	for i := 0; i < 6; i++ {
		s.full = false
		if s.tap(gridX+i%3*tileW+50, gridTop()+i/3*tileH+50); !s.full || s.imageIndex != i {
			t.Error("tile", i, s.imageIndex)
		}
	}
	if s.tap(312, 284); len(s.favorites) != 1 || !s.favorites["space/f"] {
		t.Error("the heart", s.favorites)
	}
	if s.tap(100, 284); len(s.favorites) != 1 {
		t.Error("the caption")
	}
	s.press(keyReturn)
	if s.turn(1); s.full || s.imageIndex != 6 {
		t.Error("Return, then the wheel", s.full, s.imageIndex)
	}
	if s.tap(gridX+tileW+50, gridTop()+50); !s.full || s.imageIndex != 7 {
		t.Error("the next page", s.imageIndex)
	}
	s.full = false
	if s.press(keyReturn); s.gallery != nil {
		t.Error("Return leaves the pack")
	}
}

// TestDrawn: what a page shows is where its touches are.
func TestDrawn(t *testing.T) {
	old := ui
	defer func() { ui = old }()
	im := image.NewRGBA(image.Rect(0, 0, viewW, viewH))
	shot := func(s *store) []byte { s.draw(im); return bytes.Clone(im.Pix) }
	// rows of the picture that differ: the first and the last
	span := func(a, b []byte) (first, last int) {
		first = -1
		for y := 0; y < viewH; y++ {
			if !bytes.Equal(a[y*im.Stride:(y+1)*im.Stride], b[y*im.Stride:(y+1)*im.Stride]) {
				if first < 0 {
					first = y
				}
				last = y
			}
		}
		return first, last
	}
	for theme := themeMinimal; theme <= themeClassicModern; theme++ {
		ui = lookOf(t, "THEME="+string(rune('0'+theme)), "", "", noon)
		s, p, q := flow(t)
		a := shot(s)
		s.index = 1
		if y, z := span(a, shot(s)); y != rowsTop() || z != rowsTop()+2*rowHeight-1 {
			t.Error(theme, "the chosen row", y, z)
		}
		s.openGallery(p)
		s.ask()
		b := shot(s)
		if c := im.RGBAAt(30, gridTop()+50); c.R != ui.rest.R/2 { // a tile with no picture
			t.Error(theme, "the page behind a prompt is dimmed", c)
		}
		s.confirmRow = 1
		_, _, top := promptBox()
		if y, z := span(b, shot(s)); y < top || z >= top+2*popRow || z < top+popRow {
			t.Error(theme, "the prompt's rows", y, z)
		}
		c, d := image.NewRGBA(im.Rect), image.NewRGBA(im.Rect)
		prompt(c, "", "iii", 0)
		prompt(d, "", "WWWWW", 0)
		if y, z := span(c.Pix, d.Pix); y < top+popRow || z >= top+2*popRow {
			t.Error(theme, "the act is the second row", y, z)
		}
		s.confirm, s.full, s.reveal = false, true, time.Now()
		s.previews[imageKey(p, s.images[0], true)] = make([]byte, imageBytes)
		a = shot(s)
		s.favorites["space/a"] = true
		if y, z := span(a, shot(s)); y < 264 || z >= 300 {
			t.Error(theme, "the heart", y, z)
		}
		s.gallery, s.images, s.full, s.busy = &q, nil, false, "DOWNLOADING"
		a = shot(s)
		s.progress.Store(50)
		if y, z := span(a, shot(s)); y != actionTop() || z != actionTop()+35 || im.RGBAAt(60, actionTop()+3) != ui.on || im.RGBAAt(300, actionTop()+3) != ui.rest {
			t.Error(theme, "the download", y, z)
		}
	}
}

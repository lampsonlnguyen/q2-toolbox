package main

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// drawn is how much ink s leaves in a face, and the columns it reaches.
func drawn(f *face, align, w int, s string) (ink, left, right int) {
	im := image.NewRGBA(image.Rect(0, 0, 400, 40))
	f.text(im, 200, 0, w, 40, align, s, white)
	left = 400
	for i := 0; i < len(im.Pix); i += 4 {
		if im.Pix[i] > 0 {
			ink, left, right = ink+int(im.Pix[i]), min(left, i/4%400), max(right, i/4%400)
		}
	}
	return ink, left, right
}

func TestText(t *testing.T) {
	for i, f := range []*face{sans20, sans17, sans15, sans14, bold18, classic19, classic16, classic15} {
		for r := rune(1); r < 0x250; r++ {
			want := r > 0x20 && r < 0x7f || r > 0xa0 && r < 0x100
			if n, _, _ := drawn(f, alignLeft, 300, string(r)); (n > 0) != want && r != 0xad {
				t.Errorf("face %d: %q leaves %d", i, r, n)
			}
		}
		if f.h < 14 || f.width("WWii") != 2*f.width("W")+2*f.width("i") || f.width("") != 0 {
			t.Error("face", i)
		}
		if _, l, r := drawn(f, alignLeft, 120, "Wallpapers of the World, é"); l < 199 || l > 202 || r > 321 || r < 280 {
			t.Error("cut to its room", i, l, r)
		}
		if _, l, r := drawn(f, alignCentre, 120, "HOH"); l+r < 397 || l+r > 401 {
			t.Error("about x", i, l, r)
		}
		if _, _, r := drawn(f, alignRight, 120, "HOH"); r < 196 || r > 199 {
			t.Error("up to x", i, r)
		}
	}
	_, _, r := drawn(sans17, alignLeft, 99, "iii")
	if _, _, s := drawn(spaced(sans17), alignLeft, 99, "iii"); s != r+4 || spaced(sans17).width("iii") != sans17.width("iii")+4 {
		t.Error("spaced", r, s)
	}
}

func TestBlend(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 2, 1))
	rect(im, 0, 0, 2, 1, color.RGBA{100, 200, 0, 255})
	blend(im, 0, 0, color.RGBA{200, 100, 50, 255}, 51)
	blend(im, 1, 0, color.RGBA{A: 128}, 255)
	blend(im, 2, 0, white, 255)
	if got := hexOf(im.RGBAAt(0, 0), im.RGBAAt(1, 0)); got != "78b40a 326400" {
		t.Error(got)
	}
}

// A string with a letter the faces lack is all in the other scripts' set; a letter in neither is left out.
func TestTextScripts(t *testing.T) {
	defer func(old []byte) { languageGlyphs = old }(languageGlyphs)
	languageGlyphs = []byte(strings.Repeat("\x00", 3*glyphStride))
	for i, r := range []rune{'x', '…', '中'} {
		b := languageGlyphs[i*glyphStride:]
		b[0], b[1], b[2] = byte(r), byte(r>>8), 12
		b[3] = 0b11_10_01_00
	}
	gs, rows, w := sans17.shape("x中\U0001f600", 99)
	if len(gs) != 2 || rows != glyphRows || w != 24 || len(gs[1].alpha) != 16*glyphRows || string(gs[1].alpha[:5]) != "\x00\x55\xaa\xff\x00" {
		t.Error(gs, rows, w)
	}
	if gs, _, w := sans17.shape("x中x中", 40); len(gs) != 3 || w != 36 {
		t.Error("cut", len(gs), w)
	}
	languageGlyphs = languageGlyphs[2*glyphStride:] // no ellipsis in it
	if gs, _, w := sans17.shape("中中中\xff", 30); len(gs) != 2 || w != 24 {
		t.Error("no ellipsis", len(gs), w)
	}
	languageGlyphs = nil
	if _, rows, w := sans17.shape("x中", 99); rows != sans17.h || w != sans17.width("x") {
		t.Error("no set")
	}
}

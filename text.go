package main

// Text in Q2 Pod's faces (fonts/, from tools/font.py). A string with a letter a face lacks is drawn
// whole in the other scripts' set (language.go), as the firmware changes face for a whole string.

import (
	"embed"
	"image"
	"image/color"
)

//go:embed fonts/*.bin
var fonts embed.FS

const faceGlyphs = 95 + 96 + 1 // ASCII, Latin-1 and the ellipsis

type face struct {
	h     int
	track int // between its letters
	adv   [faceGlyphs]int
	off   [faceGlyphs]int
	px    []byte
}

var (
	sans20, sans17 = loadFace("sans20"), loadFace("sans17")
	sans15, sans14 = loadFace("sans15"), loadFace("sans14")
	bold18         = loadFace("bold18") // Modern's title
	classic19      = loadFace("classic19")
	classic16      = loadFace("classic16")
	classic15      = loadFace("classic15")
)

func loadFace(name string) *face {
	b, e := fonts.ReadFile("fonts/" + name + ".bin")
	if e != nil || len(b) < 1+faceGlyphs {
		panic("font " + name)
	}
	f := &face{h: int(b[0]), px: b[1+faceGlyphs:]}
	o := 0
	for i := range f.adv {
		f.adv[i], f.off[i] = int(b[1+i]), o
		o += (f.adv[i] + 2) * f.h
	}
	return f
}

// spaced is Minimal's capitals, in its pop-up.
func spaced(f *face) *face { s := *f; s.track = 2; return &s }

// faceIndex is a letter's place in a face, -1 for one no face has.
func faceIndex(r rune) int {
	switch {
	case r >= 0x20 && r < 0x7f:
		return int(r) - 0x20
	case r >= 0xa0 && r < 0x100:
		return int(r) - 0xa0 + 95
	case r == '…':
		return 95 + 96
	}
	return -1
}

// A glyph is an alpha byte a pixel, w to a row, from left of the pen.
type glyph struct {
	left, w, advance int
	alpha            []byte
}

// shape is s's glyphs, with how many rows and pixels wide they are: those that fit in w, then an
// ellipsis, when not all do. A letter with no glyph is left out.
func (f *face) shape(s string, w int) (gs []glyph, rows, width int) {
	script := false
	for _, r := range s {
		script = script || faceIndex(r) < 0 && glyphFor(r) != nil
	}
	rows = f.h
	if script {
		rows = glyphRows
	}
	add := func(gs []glyph, r rune) []glyph {
		if script {
			return scriptGlyph(gs, r)
		}
		if i := faceIndex(r); i >= 0 {
			n := f.adv[i] + 2
			gs = append(gs, glyph{1, n, f.adv[i], f.px[f.off[i] : f.off[i]+n*f.h]})
		}
		return gs
	}
	for _, r := range s {
		gs = add(gs, r)
	}
	all := func() int {
		width = -f.track
		for _, g := range gs {
			width += g.advance + f.track
		}
		return max(width, 0)
	}
	if all() > w {
		dots := add(nil, '…')
		for _, g := range dots {
			w -= f.track + g.advance
		}
		for len(gs) > 0 && all() > w {
			gs = gs[:len(gs)-1]
		}
		gs = append(gs, dots...)
	}
	return gs, rows, all()
}

func (f *face) width(s string) int { _, _, w := f.shape(s, 1<<20); return w }

const (
	alignLeft = iota
	alignCentre
	alignRight
)

// text draws s in the middle of rows y to y+h, from x, about it or up to it, at most w wide.
func (f *face) text(im *image.RGBA, x, y, w, h, align int, s string, c color.RGBA) {
	gs, rows, width := f.shape(s, w)
	x -= width * align / 2
	y += (h - rows) / 2
	for _, g := range gs {
		for i, a := range g.alpha {
			blend(im, x-g.left+i%g.w, y+i/g.w, c, int(a))
		}
		x += g.advance + f.track
	}
}

// blend puts c, by its alpha, over a pixel at a (of 255).
func blend(im *image.RGBA, x, y int, c color.RGBA, a int) {
	if a == 0 || !(image.Point{X: x, Y: y}).In(im.Rect) {
		return
	}
	a = a * int(c.A) / 255
	p := im.Pix[im.PixOffset(x, y):]
	p[0] = uint8(int(p[0]) + (int(c.R)-int(p[0]))*a/255)
	p[1] = uint8(int(p[1]) + (int(c.G)-int(p[1]))*a/255)
	p[2] = uint8(int(p[2]) + (int(c.B)-int(p[2]))*a/255)
	p[3] = 255
}

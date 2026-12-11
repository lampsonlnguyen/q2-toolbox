package main

// The parts Q2 Pod's pages are made of, flat in every theme.

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
)

func byTheme[T any](other, classic T) T {
	if ui.classic() {
		return classic
	}
	return other
}

func titleFace() *face {
	if ui.theme == themeModern {
		return bold18
	}
	return byTheme(sans17, classic15)
}
func nameFace() *face { return byTheme(sans20, classic19) } // beside a picture
func rowFace() *face  { return byTheme(sans17, classic19) }
func tabFace() *face  { return byTheme(sans14, classic15) }
func barHeight() int  { return byTheme(30, 26) }
func rowX() int       { return byTheme(36, 20) } // where a row's words start

var white = color.RGBA{255, 255, 255, 255}

func rect(im *image.RGBA, x, y, w, h int, c color.RGBA) {
	draw.Draw(im, image.Rect(x, y, x+w, y+h), &image.Uniform{C: c}, image.Point{}, draw.Over)
}

// box is a rectangle with round corners, smoothed.
func box(im *image.RGBA, x, y, w, h, r int, c color.RGBA) {
	rect(im, x+r, y, w-2*r, h, c)
	rect(im, x, y+r, r, h-2*r, c)
	rect(im, x+w-r, y+r, r, h-2*r, c)
	for j := 0; j < r; j++ {
		for i := 0; i < r; i++ {
			a := 0 // how much of the pixel the corner's circle covers
			for s := 0; s < 16; s++ {
				if dx, dy := 8*(r-i)-2*(s%4)-1, 8*(r-j)-2*(s/4)-1; dx*dx+dy*dy <= 64*r*r {
					a += 255
				}
			}
			for _, p := range [4][2]int{{i, j}, {w - 1 - i, j}, {i, h - 1 - j}, {w - 1 - i, h - 1 - j}} {
				blend(im, x+p[0], y+p[1], c, a/16)
			}
		}
	}
}

// heart is a favourite's mark, 2*r wide about cx, cy.
func heart(im *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := -r; y < r; y++ {
		for x := -r; x < r; x++ {
			a := 0
			for s := 0; s < 16; s++ { // a square on its corner, and a circle on each of its upper sides
				u, v := 8*x+2*(s%4)+1, 8*y+2*(s/4)+1
				if u = max(u, -u); u+max(v, -v) <= 6*r || (u-3*r)*(u-3*r)+(v+3*r)*(v+3*r) <= 18*r*r {
					a += 255
				}
			}
			blend(im, cx+x, cy+y, c, a/16)
		}
	}
}

// titleBar clears the page and draws the firmware's bar, its title in the middle.
func titleBar(im *image.RGBA, title string) {
	h := barHeight()
	rect(im, 0, 0, viewW, viewH, ui.page)
	rect(im, 0, 0, viewW, h-1, ui.bar)
	rect(im, 0, h-1, viewW, 1, ui.line)
	titleFace().text(im, viewW/2, 0, 220, h, alignCentre, title, ui.ink)
}

// moreDots are the bar's way into Settings, where the firmware's battery is.
func moreDots(im *image.RGBA) {
	for i := 0; i < 3; i++ {
		box(im, 300+i*8, barHeight()/2-2, 5, 5, 2, ui.ink)
	}
}

// chosenRow is Minimal's card, Modern's bar or Classic's band.
func chosenRow(im *image.RGBA, y, h int) {
	if ui.rounded {
		box(im, 6, y, viewW-12, h, h/2, ui.pick)
	} else {
		rect(im, 0, y, viewW, h, ui.pick)
	}
}

// chevron marks a row that opens a page; Classic's is on the chosen row alone.
func chevron(im *image.RGBA, cy int, chosen bool, c color.RGBA) {
	if ui.classic() && !chosen {
		return
	}
	half := byTheme(9, 6)
	for d := -half; d <= half; d++ {
		rect(im, 322+half-max(d, -d), cy+d, byTheme(3, 4), 1, c)
	}
}

// scrollbar draws a slim right-edge position indicator when total > visible.
func scrollbar(im *image.RGBA, top, h, index, visible, total int) {
	if total <= visible || visible <= 0 || h < 24 {
		return
	}
	const barW = 4
	x := viewW - barW - 2
	box(im, x, top, barW, h, 2, ui.line)
	thumbH := max(24, h*visible/total)
	if thumbH > h {
		thumbH = h
	}
	thumbY := top
	if total > 1 {
		thumbY = top + (h-thumbH)*min(max(index, 0), total-1)/(total-1)
	}
	box(im, x, thumbY, barW, thumbH, 2, ui.quiet)
}

// pill is a button, part of it lit (0 none), with the mark of the key that presses it.
func pill(im *image.RGBA, x, y, w, h, part int, mark bool, s string) {
	mid := x + w/2
	if mark {
		mid += 14
	}
	all := func(im *image.RGBA, fill, ink color.RGBA) {
		box(im, x, y, w, h, h/2, fill)
		byTheme(sans17, classic15).text(im, mid, y, w-64, h, alignCentre, s, ink)
		for j := -5; mark && j <= 5; j++ { // Play/Pause
			rect(im, x+22, y+h/2+j, 2*(6-max(j, -j))-1, 1, ink)
			rect(im, x+35, y+h/2+j, 2, 1, ink)
			rect(im, x+39, y+h/2+j, 2, 1, ink)
		}
	}
	all(im, ui.rest, ui.ink)
	if part > 0 {
		all(im.SubImage(image.Rect(x, y, x+part, y+h)).(*image.RGBA), ui.on, ui.onInk)
	}
}

// caption is the firmware's photo viewer's: white on a dark band over the picture's foot, w left for s.
func caption(im *image.RGBA, s string, w int) {
	box(im, 36, 264, viewW-72, 36, 8, color.RGBA{A: 0xb3})
	sans17.text(im, 48, 264, w, 36, alignLeft, s, white)
}

const (
	popW   = 281
	popRow = 32
	popX   = (viewW - popW) / 2
)

// promptBox is where the prompt is and where its first row is.
func promptBox() (y, h, rows int) {
	h, rows = 46+2*popRow, 38
	if ui.pop.style == themeClassic {
		h, rows = 33+2*popRow, 33
	}
	y = (viewH - h) / 2
	return y, h, y + rows
}

// prompt asks before an act, as the theme's pop-up: Cancel, then the act.
func prompt(im *image.RGBA, title, act string, chosen int) {promptChoices(im,title,tr("Cancel"),act,chosen)}
func promptChoices(im *image.RGBA, title, cancel, act string, chosen int) {
	for i := range im.Pix {
		if i&3 != 3 {
			im.Pix[i] /= 2
		}
	}
	p := &ui.pop
	y, h, top := promptBox()
	big, small := byTheme(sans17, classic15), byTheme(sans15, classic16)
	switch p.style {
	case themeClassic: // its strip under the title is the bar's
		box(im, popX-1, y-1, popW+2, h+2, 13, p.frame)
		box(im, popX, y, popW, h, 12, p.box)
		box(im, popX, y, popW, 24, 12, ui.bar)
		rect(im, popX, y+12, popW, popRow-12, ui.bar)
		rect(im, popX, y+popRow, popW, 1, p.frame)
	case themeMinimal:
		big, small = spaced(big), spaced(small)
		title = strings.ToUpper(title)
		box(im, popX, y, popW, h, 6, p.frame)
		box(im, popX+2, y+2, popW-4, h-4, 4, p.box)
	default:
		box(im, popX, y, popW, h, 12, p.frame)
		box(im, popX+2, y+2, popW-4, h-4, 10, p.box)
	}
	big.text(im, viewW/2, y+(top-y-popRow)/2, popW-24, popRow, alignCentre, title, p.title)
	for i, s := range []string{cancel, act} {
		ry, ink := top+i*popRow, p.text
		if i == chosen {
			ink = p.pickText
		}
		switch p.style {
		case themeClassic:
			if i == chosen {
				rect(im, popX, ry, popW, popRow-12*i, p.pick)
				box(im, popX, ry+8*i, popW, 24, 12*i, p.pick)
			}
			small.text(im, popX+16, ry, popW-28, popRow, alignLeft, s, ink)
		case themeMinimal:
			if i == chosen {
				box(im, popX+76, ry+popRow/2-3, 6, 6, 3, p.pick)
			}
			small.text(im, popX+92, ry, popW-104, popRow, alignLeft, strings.ToUpper(s), ink)
		default:
			if i == chosen {
				box(im, popX+10, ry+1, popW-20, popRow-2, 6, p.pick)
			}
			small.text(im, viewW/2, ry, popW-28, popRow, alignCentre, s, ink)
		}
	}
}

// promptRow is the prompt's row at a touch, -1 off them.
func promptRow(x, y int) int {
	_, _, top := promptBox()
	if x < popX || x >= popX+popW || y < top || y >= top+2*popRow {
		return -1
	}
	return (y - top) / popRow
}

// tool marks a choice made but not applied yet, its one use.
var tool = color.RGBA{0xf2, 0x8c, 0x28, 0xff}

func pendingDot(im *image.RGBA, x, cy int) { box(im, x, cy-3, 7, 7, 3, tool) }

// statusStrip is a page's foot: a rule, then one line, a pending dot before it.
func statusStrip(im *image.RGBA, s string, pending bool) {
	y, x := viewH-36, rowX()
	rect(im, 0, y, viewW, 1, ui.rest)
	if pending {
		pendingDot(im, x, y+18)
		x += 15
	}
	sans14.text(im, x, y+1, viewW-x-12, 35, alignLeft, s, ui.quiet)
}

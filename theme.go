package main

// Q2 Pod's look, read once as the firmware reads it (q2-pod patch/theme_engine.c, card_theme.c): the
// theme, its accent, Light Mode and Rounded Corners from its config.ini, a card theme's accent and
// page under Minimal and Modern, and the pop-up's colours from Q2_POPUP. What is missing or malformed
// is the firmware's default. Every colour is as the screen shows it.

import (
	"image/color"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	configFile = "/mnt/data/config.ini"
	cardFile   = "/mnt/data/q2pod-theme"
)

const (
	themeMinimal = iota
	themeClassic
	themeModern
	themeClassicModern
)

type look struct {
	theme            int
	light, rounded   bool
	page, ink, quiet color.RGBA // quiet: a second line
	rest             color.RGBA // a control at rest
	bar, line        color.RGBA // the title bar, and the row under it
	pick, pickInk    color.RGBA // the chosen row
	on, onInk        color.RGBA // how far a download is
	pop              popup
}

type popup struct {
	style                                   int // themeMinimal, themeClassic or themeModern
	box, frame, title, text, pick, pickText color.RGBA
}

func (l *look) classic() bool { return l.theme == themeClassic || l.theme == themeClassicModern }

var ui = readLook("", "", "", time.Time{}) // the firmware's defaults, until main reads them

// accents: each one's chosen row, and its lighter tone.
var accents = [...][2]uint32{
	{0x424242, 0xd8d8d8}, // Graphite
	{0xe8123f, 0xff1448}, // Crimson
	{0x13838d, 0x30929b}, // Tidal
	{0x8c732c, 0x9a8446}, // Champagne
	{0x2a6ad8, 0x447cdd}, // Cobalt
	{0xc45400, 0xcb681e}, // Tangerine
	{0x903868, 0x9d4f7a}, // Plum
	{0xeeeeec, 0xd8d8d8}, // Ivory
	{0x647f34, 0x778e4c}, // Green
	{0x007dde, 0x207cde}, // Classic Blue
	{0xffbbdd, 0xffb6de}, // Pink
}

// A theme's accent key, its default, and the accents it offers (bit v: accent v).
var accentKeys = [...]struct {
	key     string
	def     int
	offered uint
}{
	{"MINIMAL_ACCENT", 0, 0x5ff},
	{"CLASSIC_LIGHT_ACCENT", 9, 0x77f},
	{"ACCENT", 0, 0x57f},
	{"CLASSIC_LIGHT_ACCENT", 9, 0x77f},
}

func readLook(config, card, popup string, now time.Time) look {
	ini := iniSection(config, "IPOD")
	l := look{theme: iniNumber(ini, "THEME", 4, themeMinimal)}
	k := accentKeys[l.theme]
	a := iniNumber(ini, k.key, len(accents), k.def)
	if k.offered>>a&1 == 0 {
		a = k.def
	}
	tone, lit := accents[a][0], accents[a][1]
	light := iniNumber(ini, "LIGHT", 3, 0)
	l.light = light == 1 || light == 2 && now.Hour() >= 7 && now.Hour() < 19
	round := 0
	if l.theme == themeMinimal {
		round = 1
	}
	l.rounded = !l.classic() && iniNumber(ini, "ROUNDED", 2, round) == 1

	var themed, paged uint32 // the card theme's accent and page
	if !l.classic() {
		themed, paged = cardTheme(card)
	}
	if themed != 0 {
		tone = readable(themed&0xffffff, 0, 2900)
		if lit = mix(tone, 0xffffff, 12, 100); neutral(lit) {
			lit = 0xd8d8d8
		}
	}
	if paged != 0 {
		l.light = luma(paged&0xffffff) >= 125
	}
	pop, handed := parsePopup(popup)
	if handed { // the half the firmware is in, its clock's Auto too
		l.light = pop.title.G < 128
	}

	paper, ink := uint32(0), uint32(0xffffff)
	if l.light && l.classic() {
		paper, ink = 0xffffff, 0
	} else if l.light {
		paper, ink = 0xf4f4f4, 0x161616
	}
	if paged != 0 && l.light {
		paper = readable(paged&0xffffff, 0xffffff, 5830)
	} else if paged != 0 {
		paper = readable(paged&0xffffff, 0, 700)
	}
	l.page, l.ink = rgb(paper), rgb(ink)

	l.quiet, l.rest = l.drawn(0xaaaaaa), rgb(0x2c2c2e)
	if l.theme == themeMinimal {
		l.quiet = l.drawn(0x8c8c8c)
	} else if l.classic() {
		l.quiet = l.drawn(0x949294)
	}
	if paged != 0 {
		l.rest = l.drawn(0x2c2c2c)
	} else if l.light {
		l.rest = rgb(0xe9e9ec)
	}
	l.bar, l.line = l.page, l.page
	switch {
	case l.classic() && l.light: // the middle of its gloss, flat
		l.bar, l.line = rgb(0xcecbce), rgb(0x5a595a)
	case l.classic():
		l.bar, l.line = rgb(0x1c1c1c), rgb(0x333333)
	case l.theme == themeModern && l.light && paged == 0:
		l.bar, l.line = rgb(0xdedede), rgb(0xdedede)
	}

	// a grey row turns with the page (not Classic's); a pale one has dark words
	l.pick, l.pickInk = rgb(tone), rgb(0xffffff)
	if luma(tone) > 160 {
		l.pickInk = rgb(0x171717)
	}
	if neutral(tone) && !l.classic() {
		l.pick = l.drawn(tone)
		if l.pickInk = l.ink; luma(tone) > 160 {
			l.pickInk = l.drawn(0x171717)
		}
	}
	if l.on = l.pick; l.classic() || neutral(tone) {
		l.on = l.drawn(lit)
	}
	if l.classic() && l.light && lit == 0xffb6de { // Pink, deeper on white
		l.on = rgb(0xc96396)
	}
	if l.onInk = rgb(0xffffff); l.on.G > 160 {
		l.onInk = rgb(0x171717)
	}

	if l.pop = pop; !handed {
		l.pop = l.popup()
	}
	if l.pop.style == themeClassic { // Q2_POPUP's is the middle of a gradient
		l.pop.pick = l.pick
	}
	return l
}

// drawn is c as Light Mode or a card theme's page has it: a grey goes from the page (black) to its
// ink (white), a hue stays.
func (l *look) drawn(c uint32) color.RGBA {
	if !neutral(c) {
		return rgb(c)
	}
	k := rgb(c)
	f := func(v, page, ink uint8) uint8 { return uint8(int(page) + int(v)*(int(ink)-int(page))/255) }
	return color.RGBA{f(k.R, l.page.R, l.ink.R), f(k.G, l.page.G, l.ink.G), f(k.B, l.page.B, l.ink.B), 255}
}

// popup is the look's own pop-up, when there is no Q2_POPUP.
func (l *look) popup() popup {
	switch {
	case l.classic():
		return popup{themeClassic, l.page, l.line, l.ink, l.ink, l.pick, l.pickInk}
	case l.theme == themeModern:
		return popup{themeModern, l.drawn(0x1c1c1c), l.drawn(0x3a3a3a), l.ink, l.drawn(0xaaaaaa), l.pick, l.pickInk}
	}
	return popup{themeMinimal, l.page, l.drawn(0x4a4a4a), l.ink, l.drawn(0x8c8c8c), l.ink, l.ink}
}

// parsePopup reads "<style> <box> <frame> <title> <text> <pick> <pick_text>", each RRGGBB; Classic's
// gradients, after them, aren't used.
func parsePopup(s string) (p popup, ok bool) {
	f := strings.Fields(s)
	if len(f) < 7 {
		return p, false
	}
	style, ok := map[string]int{"minimal": themeMinimal, "classic": themeClassic, "modern": themeModern}[f[0]]
	p.style = style
	for i, c := range []*color.RGBA{&p.box, &p.frame, &p.title, &p.text, &p.pick, &p.pickText} {
		v := hexColour(f[i+1])
		ok = ok && v != 0
		*c = rgb(v)
	}
	return p, ok
}

// iniSection reads a section of the firmware's config.ini; a missing one is empty. A key's first
// line counts.
func iniSection(path, name string) map[string]string {
	b, _ := os.ReadFile(path)
	out, in := map[string]string{}, false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			in = line == "["+name+"]"
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if _, had := out[k]; ok && in && !had {
			out[k] = strings.TrimSpace(v)
		}
	}
	return out
}

// iniNumber is a key's value if it is a number below n, in three digits at most; else def.
func iniNumber(ini map[string]string, key string, n, def int) int {
	v, e := strconv.ParseUint(ini[key], 10, 16)
	if e != nil || len(ini[key]) > 3 || int(v) >= n {
		return def
	}
	return int(v)
}

// cardTheme is a card theme's accent and page, each 1<<24 | RRGGBB or 0 for none. A file that isn't
// whole (its first line, its last) has neither; of a line given twice the last counts.
func cardTheme(path string) (accent, page uint32) {
	b, e := os.ReadFile(path)
	if e != nil || len(b) > 16384 {
		return 0, 0
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(b), "\xef\xbb\xbf"), "\r\n", "\n")
	lines := strings.Split(strings.TrimRight(text, "\r\n"), "\n")
	if lines[0] != "q2theme 1" || lines[len(lines)-1] != "end" || strings.Contains(text, "\x00") {
		return 0, 0
	}
	for _, line := range lines {
		for verb, to := range map[string]*uint32{"accent #": &accent, "color bg #": &page} {
			if hex, ok := strings.CutPrefix(line, verb); ok && hexColour(hex) != 0 {
				*to = hexColour(hex)
			}
		}
	}
	return accent, page
}

// hexColour is 1<<24 | RRGGBB, 0 for what isn't one.
func hexColour(s string) uint32 {
	v, e := strconv.ParseUint(s, 16, 24)
	if e != nil || len(s) != 6 {
		return 0
	}
	return 1<<24 | uint32(v)
}

func rgb(v uint32) color.RGBA { return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }

func luma(c uint32) uint32 { return (c>>16&255*299 + c>>8&255*587 + c&255*114) / 1000 }

// neutral is a grey: its channels are within 16 of each other.
func neutral(c uint32) bool {
	k := rgb(c)
	return max(k.R, k.G, k.B)-min(k.R, k.G, k.B) <= 16
}

func mix(from, to, j, n uint32) uint32 {
	c := uint32(0)
	for s := 0; s < 24; s += 8 {
		c |= (from>>s&255*(n-j) + to>>s&255*j) / n << s
	}
	return c
}

// readable mixes c a sixteenth at a time toward black or white until its luminance is at most, or
// at least, limit (of 10,000), as the firmware does for a card theme's colours.
func readable(c, to, limit uint32) uint32 {
	for {
		lum := uint32(0)
		for s, w := range [3]uint32{722, 7152, 2126} {
			v := c >> (8 * s) & 255
			lum += w * (v * v * (1020 + v) / 1275)
		}
		if to == 0 && lum <= limit*255*255 || to != 0 && lum >= limit*255*255 {
			return c
		}
		c = mix(c, to, 1, 16)
	}
}

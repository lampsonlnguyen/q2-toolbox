package main

// How a font is sized for Q2 Pod. The firmware's stb_truetype draws a face at
// px / (hhea ascent - descent), so a face's visible size is set by its line,
// not its em. Stock default.ttf's capitals are 183 of its 299-unit line
// (q2-pod patch/script.c). A custom face is given the line that puts its
// capitals at that same share, times the Font Size percentage, so Default
// looks like stock whatever the font's own line spacing. A face whose cap
// height can't be found falls back to stock's line per em (299/256).

import (
	"encoding/binary"
	"errors"
	"math"
)

const stockCapRatio = 183.0 / 299.0
const stockLinePerEm = 299.0 / 256.0
const firmwareMinLine = 256

type fitMode int

const (
	fitCap      fitMode = iota // capitals at ref of the line, times pct
	fitEm                      // stock's line per em, times pct (CJK fallback)
	fitRelative                // the face's own line, times pct (stock scaled)
)

type fontMetrics struct{ units, asc, desc, cap int }

type sfntTable struct{ idx, off, size int }

func sfntTables(b []byte) map[string]sfntTable {
	tabs := map[string]sfntTable{}
	if len(b) < 12 {
		return tabs
	}
	n := int(binary.BigEndian.Uint16(b[4:]))
	for i := 0; i < n && 12+16*i+16 <= len(b); i++ {
		r := b[12+16*i:]
		tag := string(r[:4])
		if _, ok := tabs[tag]; ok {
			continue
		}
		off, size := int(binary.BigEndian.Uint32(r[8:])), int(binary.BigEndian.Uint32(r[12:]))
		if off < 0 || size < 0 || off > len(b) || size > len(b)-off {
			continue
		}
		tabs[tag] = sfntTable{i, off, size}
	}
	return tabs
}

// cmapGlyph finds r's glyph in a Unicode cmap subtable (format 4 or 12); 0 for none.
func cmapGlyph(b []byte, r rune) int {
	t, ok := sfntTables(b)["cmap"]
	if !ok || t.size < 4 {
		return 0
	}
	c := b[t.off : t.off+t.size]
	count := int(binary.BigEndian.Uint16(c[2:]))
	best, bestFmt := -1, 0
	for i := 0; i < count && 4+8*i+8 <= len(c); i++ {
		rec := c[4+8*i:]
		pid, eid := binary.BigEndian.Uint16(rec), binary.BigEndian.Uint16(rec[2:])
		off := int(binary.BigEndian.Uint32(rec[4:]))
		if off+2 > len(c) || !(pid == 0 || (pid == 3 && (eid == 1 || eid == 10))) {
			continue
		}
		f := int(binary.BigEndian.Uint16(c[off:]))
		if (f == 12 && bestFmt != 12) || (f == 4 && bestFmt == 0) {
			best, bestFmt = off, f
		}
	}
	if best < 0 {
		return 0
	}
	s := c[best:]
	if bestFmt == 12 {
		if len(s) < 16 {
			return 0
		}
		groups := int(binary.BigEndian.Uint32(s[12:]))
		for g := 0; g < groups && 16+12*g+12 <= len(s); g++ {
			e := s[16+12*g:]
			lo, hi, start := rune(binary.BigEndian.Uint32(e)), rune(binary.BigEndian.Uint32(e[4:])), int(binary.BigEndian.Uint32(e[8:]))
			if r < lo { // in order
				return 0
			}
			if r <= hi {
				return start + int(r-lo)
			}
		}
		return 0
	}
	if r > 0xffff || len(s) < 14 {
		return 0
	}
	segs := int(binary.BigEndian.Uint16(s[6:])) / 2
	ends, starts, deltas, ranges := 14, 16+2*segs, 16+4*segs, 16+6*segs
	if ranges+2*segs > len(s) {
		return 0
	}
	for i := 0; i < segs; i++ {
		end := rune(binary.BigEndian.Uint16(s[ends+2*i:]))
		if r > end {
			continue
		}
		start := rune(binary.BigEndian.Uint16(s[starts+2*i:]))
		if r < start {
			return 0
		}
		delta := int(binary.BigEndian.Uint16(s[deltas+2*i:]))
		ro := int(binary.BigEndian.Uint16(s[ranges+2*i:]))
		if ro == 0 {
			return (int(r) + delta) & 0xffff
		}
		at := ranges + 2*i + ro + 2*int(r-start)
		if at+2 > len(s) {
			return 0
		}
		g := int(binary.BigEndian.Uint16(s[at:]))
		if g == 0 {
			return 0
		}
		return (g + delta) & 0xffff
	}
	return 0
}

// glyphData is TrueType glyph gid's own bytes, nil for none or an empty glyph.
func glyphData(b []byte, tabs map[string]sfntTable, gid int) []byte {
	head, loca, glyf := tabs["head"], tabs["loca"], tabs["glyf"]
	if gid < 0 || head.size < 54 {
		return nil
	}
	long := binary.BigEndian.Uint16(b[head.off+50:]) == 1
	var off, next int
	if long {
		if 4*gid+8 > loca.size {
			return nil
		}
		off, next = int(binary.BigEndian.Uint32(b[loca.off+4*gid:])), int(binary.BigEndian.Uint32(b[loca.off+4*gid+4:]))
	} else {
		if 2*gid+4 > loca.size {
			return nil
		}
		off, next = 2*int(binary.BigEndian.Uint16(b[loca.off+2*gid:])), 2*int(binary.BigEndian.Uint16(b[loca.off+2*gid+2:]))
	}
	if off < 0 || next-off < 10 || next > glyf.size {
		return nil
	}
	return b[glyf.off+off : glyf.off+next]
}

// glyphTop is a TrueType glyph's yMax, false for none or an empty glyph.
func glyphTop(b []byte, gid int) (int, bool) {
	g := glyphData(b, sfntTables(b), gid)
	if gid <= 0 || g == nil {
		return 0, false
	}
	return int(int16(binary.BigEndian.Uint16(g[8:]))), true
}

// capHeight: OS/2 sCapHeight (version 2 on), else the "H" glyph's top; 0 when neither.
func capHeight(b []byte) int {
	if t, ok := sfntTables(b)["OS/2"]; ok && t.size >= 90 && binary.BigEndian.Uint16(b[t.off:]) >= 2 {
		if c := int(int16(binary.BigEndian.Uint16(b[t.off+88:]))); c > 0 {
			return c
		}
	}
	if top, ok := glyphTop(b, cmapGlyph(b, 'H')); ok && top > 0 {
		return top
	}
	return 0
}

// faceCapRatio is a face's capitals over its line, or stock's when unknown.
func faceCapRatio(b []byte) float64 {
	tabs := sfntTables(b)
	hh := tabs["hhea"]
	if hh.size < 36 {
		return stockCapRatio
	}
	line := int(int16(binary.BigEndian.Uint16(b[hh.off+4:]))) - int(int16(binary.BigEndian.Uint16(b[hh.off+6:])))
	c := capHeight(b)
	if c <= 0 || line < firmwareMinLine {
		return stockCapRatio
	}
	r := float64(c) / float64(line)
	if r < 0.3 || r > 0.9 {
		return stockCapRatio
	}
	return r
}

// fitLine is the new ascent and descent for metrics m at Font Size id.
func fitLine(m fontMetrics, id string, mode fitMode, ref float64) (int16, int16, error) {
	opt, ok := fontScaleByID(id)
	if !ok {
		return 0, 0, errors.New("Invalid font size")
	}
	if m.units < 16 || m.units > 16384 {
		return 0, 0, errors.New("Invalid font unitsPerEm")
	}
	k := 100.0 / float64(opt.pct)
	var span float64
	switch {
	case mode == fitRelative:
		span = float64(m.asc-m.desc) * k
	case mode == fitCap && m.cap > 0 && ref > 0:
		span = float64(m.cap) / ref * k
	default:
		span = float64(m.units) * stockLinePerEm * k
	}
	target := int(math.Round(span))
	// stb's bitmap math needs a 256-unit line: a font on a small grid gets that, a little smaller.
	if target < firmwareMinLine {
		target = firmwareMinLine
	}
	if target > 32000 {
		target = 32000
	}
	ascRatio := 230.0 / 299.0
	if m.asc > 0 && m.desc < 0 {
		ascRatio = math.Min(0.85, math.Max(0.70, float64(m.asc)/float64(m.asc-m.desc)))
	}
	asc := int16(math.Round(float64(target) * ascRatio))
	return asc, -int16(target - int(asc)), nil
}

// fitFontBytes rewrites b's line (hhea, OS/2 win metrics, checksums) in place.
func fitFontBytes(k customKind, b []byte, id string, mode fitMode, ref float64) ([]byte, error) {
	_, m, e := checkFontBytes(k, b)
	if e != nil {
		return nil, e
	}
	tabs := sfntTables(b)
	head, hhea := tabs["head"], tabs["hhea"]
	asc, desc, e := fitLine(m, id, mode, ref)
	if e != nil {
		return nil, e
	}
	binary.BigEndian.PutUint16(b[hhea.off+4:], uint16(asc))
	binary.BigEndian.PutUint16(b[hhea.off+6:], uint16(desc))
	binary.BigEndian.PutUint32(b[head.off+8:], 0)
	update := func(t sfntTable) {
		binary.BigEndian.PutUint32(b[12+16*t.idx+4:], sumFontBytes(b[t.off:t.off+t.size]))
	}
	if t, ok := tabs["OS/2"]; ok && t.size >= 78 {
		binary.BigEndian.PutUint16(b[t.off+74:], uint16(asc))
		binary.BigEndian.PutUint16(b[t.off+76:], uint16(-desc))
		update(t)
	}
	update(head)
	update(hhea)
	binary.BigEndian.PutUint32(b[head.off+8:], uint32(0xB1B0AFBA)-sumFontBytes(b))
	if _, _, e = checkFontBytes(k, b); e != nil {
		return nil, e
	}
	return b, nil
}

// covers reports whether b maps every rune of s.
func covers(b []byte, s string) bool {
	for _, r := range s {
		if r != ' ' && cmapGlyph(b, r) == 0 {
			return false
		}
	}
	return true
}

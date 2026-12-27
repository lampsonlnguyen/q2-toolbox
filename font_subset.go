package main

// Theme Fonts' copies. Q2 Pod draws only themeFaceRanges from bold.ttf and
// classic-light.ttf and takes every other character from default.ttf (q2-pod
// tools/build.py FACE_RANGES and PLAY_MARK, patch/script.c), so what is mounted
// over those two is the custom font cut to them: 50-300 KB of /tmp each, where
// the whole font was up to 6 MB (issue #13).

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"sort"
)

var themeFaceRanges = [][2]rune{
	{0x20, 0x52f},    // Latin, Greek, Cyrillic
	{0x1ea0, 0x1ef9}, // Vietnamese
	{0x2000, 0x21ff}, // punctuation, arrows
	{0x25b6, 0x25b6}, // the play mark
}

// themeFace is TrueType font b cut to themeFaceRanges: the same outlines and
// widths under new glyph numbers, with only the tables stb_truetype reads and
// OS/2 for the cap height. Its line still has to be set (fitFontBytes). The
// error says why b can't stand in for the theme faces.
func themeFace(b []byte) ([]byte, error) {
	if !covers(b, basicLatin) {
		return nil, errors.New("Theme Fonts need A–Z, 0–9 and punctuation")
	}
	bad := errors.New("Theme Fonts can't use this font")
	be, tabs := binary.BigEndian, sfntTables(b)
	table := func(tag string) []byte { t := tabs[tag]; return b[t.off : t.off+t.size] }
	hhea, hmtx := append([]byte(nil), table("hhea")...), table("hmtx")
	head, maxp := append([]byte(nil), table("head")...), append([]byte(nil), table("maxp")...)
	if len(head) < 54 || len(hhea) < 36 || len(maxp) < 6 {
		return nil, bad
	}
	metrics := int(be.Uint16(hhea[34:]))
	if metrics < 1 || 4*metrics > len(hmtx) {
		return nil, bad
	}

	// old[i] is the font's glyph kept as i; .notdef stays 0.
	old, kept := []int{0}, map[int]int{0: 0}
	keep := func(gid int) int {
		i, ok := kept[gid]
		if !ok {
			i = len(old)
			kept[gid], old = i, append(old, gid)
		}
		return i
	}
	type group struct{ lo, hi, gid int }
	var groups []group
	for _, r := range themeFaceRanges {
		for c := r[0]; c <= r[1]; c++ {
			gid := cmapGlyph(b, c)
			if gid == 0 {
				continue
			}
			i := keep(gid)
			if n := len(groups) - 1; n >= 0 && groups[n].hi+1 == int(c) && groups[n].gid+int(c)-groups[n].lo == i {
				groups[n].hi++
			} else {
				groups = append(groups, group{int(c), int(c), i})
			}
		}
	}

	var glyf, loca, widths []byte
	for i := 0; i < len(old); i++ { // grows: a composite's parts are kept after it
		g := append([]byte(nil), glyphData(b, tabs, old[i])...)
		if len(g) >= 10 && int16(be.Uint16(g)) < 0 {
			for at, more := 10, true; more; {
				if at+4 > len(g) {
					return nil, bad
				}
				flags := be.Uint16(g[at:])
				be.PutUint16(g[at+2:], uint16(keep(int(be.Uint16(g[at+2:])))))
				at += 6
				if flags&0x01 != 0 { // the offsets are words
					at += 2
				}
				switch {
				case flags&0x08 != 0: // one scale
					at += 2
				case flags&0x40 != 0: // x and y
					at += 4
				case flags&0x80 != 0: // two by two
					at += 8
				}
				more = flags&0x20 != 0
			}
		}
		loca = be.AppendUint32(loca, uint32(len(glyf)))
		glyf = pad4(append(glyf, g...))
		width, side := be.Uint16(hmtx[4*min(old[i], metrics-1):]), uint16(0)
		at := 4*old[i] + 2
		if old[i] >= metrics {
			at = 4*metrics + 2*(old[i]-metrics)
		}
		if at+2 <= len(hmtx) {
			side = be.Uint16(hmtx[at:])
		}
		widths = be.AppendUint16(be.AppendUint16(widths, width), side)
	}
	loca = be.AppendUint32(loca, uint32(len(glyf)))
	be.PutUint16(head[50:], 1) // 32-bit loca
	be.PutUint16(hhea[34:], uint16(len(old)))
	be.PutUint16(maxp[4:], uint16(len(old)))

	// One Unicode subtable, format 12.
	cmap := []byte{0, 0, 0, 1, 0, 3, 0, 10, 0, 0, 0, 12, 0, 12, 0, 0}
	for _, v := range []int{16 + 12*len(groups), 0, len(groups)} {
		cmap = be.AppendUint32(cmap, uint32(v))
	}
	for _, g := range groups {
		cmap = be.AppendUint32(be.AppendUint32(be.AppendUint32(cmap, uint32(g.lo)), uint32(g.hi)), uint32(g.gid))
	}

	out := map[string][]byte{"cmap": cmap, "glyf": glyf, "head": head, "hhea": hhea, "hmtx": widths, "loca": loca, "maxp": maxp}
	if os2 := table("OS/2"); len(os2) > 0 {
		out["OS/2"] = os2
	}
	return sfntBytes(out), nil
}

func pad4(b []byte) []byte { return append(b, make([]byte, -len(b)&3)...) }

// sfntBytes is a TrueType file of tables. head's checksum adjustment is left to
// fitFontBytes, which every font mounted goes through.
func sfntBytes(tables map[string][]byte) []byte {
	be, n := binary.BigEndian, len(tables)
	var tags []string
	for tag := range tables {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	log := bits.Len(uint(n)) - 1
	dir := be.AppendUint32(nil, 0x10000)
	for _, v := range []int{n, 16 << log, log, 16*n - 16<<log} {
		dir = be.AppendUint16(dir, uint16(v))
	}
	var body []byte
	for _, tag := range tags {
		t := tables[tag]
		dir = append(dir, tag...)
		for _, v := range []uint32{sumFontBytes(t), uint32(12 + 16*n + len(body)), uint32(len(t))} {
			dir = be.AppendUint32(dir, v)
		}
		body = pad4(append(body, t...))
	}
	return append(dir, body...)
}

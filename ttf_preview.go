package main

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math"
	"os"
	"sort"
)

type ttfTable struct {
	off int64
	len int64
}

type ttfReader struct {
	f          *os.File
	size       int64
	upm        int
	ascent     int
	descent    int
	numHMetric int
	numGlyphs  int
	locaFormat int16
	cmap       []byte
	cmapFormat uint16
	cmapOff    int
	loca       ttfTable
	glyf       ttfTable
	hmtx       ttfTable
}

func openTTFReader(path string) (*ttfReader, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	st, e := f.Stat()
	if e != nil {
		f.Close()
		return nil, e
	}
	var hdr [12]byte
	if _, e := f.ReadAt(hdr[:], 0); e != nil {
		f.Close()
		return nil, errors.New("Expected TrueType font")
	}
	ver := binary.BigEndian.Uint32(hdr[:4])
	if ver != 0x00010000 && ver != 0x74727565 {
		f.Close()
		return nil, errors.New("Expected TrueType font")
	}
	n := int(binary.BigEndian.Uint16(hdr[4:6]))
	if n < 1 || n > 256 || int64(12+16*n) > st.Size() {
		f.Close()
		return nil, errors.New("Invalid font directory")
	}
	dir := make([]byte, 16*n)
	if _, e := f.ReadAt(dir, 12); e != nil {
		f.Close()
		return nil, errors.New("Invalid font directory")
	}
	tabs := map[string]ttfTable{}
	for i := 0; i < n; i++ {
		p := dir[16*i:]
		off := int64(binary.BigEndian.Uint32(p[8:12]))
		ln := int64(binary.BigEndian.Uint32(p[12:16]))
		if off+ln > st.Size() {
			f.Close()
			return nil, errors.New("Invalid font table")
		}
		tabs[string(p[:4])] = ttfTable{off, ln}
	}
	headT, ok1 := tabs["head"]
	hheaT, ok2 := tabs["hhea"]
	maxpT, ok3 := tabs["maxp"]
	cmapT, ok4 := tabs["cmap"]
	locaT, ok5 := tabs["loca"]
	glyfT, ok6 := tabs["glyf"]
	hmtxT, ok7 := tabs["hmtx"]
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 || headT.len < 54 || hheaT.len < 36 || maxpT.len < 6 {
		f.Close()
		return nil, errors.New("Missing TrueType table")
	}
	var headBuf [54]byte
	if _, e := f.ReadAt(headBuf[:], headT.off); e != nil {
		f.Close()
		return nil, e
	}
	var hheaBuf [36]byte
	if _, e := f.ReadAt(hheaBuf[:], hheaT.off); e != nil {
		f.Close()
		return nil, e
	}
	var maxpBuf [6]byte
	if _, e := f.ReadAt(maxpBuf[:], maxpT.off); e != nil {
		f.Close()
		return nil, e
	}
	if cmapT.len > 512*1024 {
		f.Close()
		return nil, errors.New("Unsupported cmap size")
	}
	cmapBuf := make([]byte, cmapT.len)
	if _, e := f.ReadAt(cmapBuf, cmapT.off); e != nil {
		f.Close()
		return nil, e
	}
	r := &ttfReader{
		f:          f,
		size:       st.Size(),
		upm:        int(binary.BigEndian.Uint16(headBuf[18:20])),
		ascent:     int(int16(binary.BigEndian.Uint16(hheaBuf[4:6]))),
		descent:    int(int16(binary.BigEndian.Uint16(hheaBuf[6:8]))),
		numHMetric: int(binary.BigEndian.Uint16(hheaBuf[34:36])),
		numGlyphs:  int(binary.BigEndian.Uint16(maxpBuf[4:6])),
		locaFormat: int16(binary.BigEndian.Uint16(headBuf[50:52])),
		cmap:       cmapBuf,
		loca:       locaT,
		glyf:       glyfT,
		hmtx:       hmtxT,
	}
	if !r.selectCmap() {
		f.Close()
		return nil, errors.New("Unsupported font cmap")
	}
	return r, nil
}

func (r *ttfReader) close() {
	if r.f != nil {
		r.f.Close()
		r.f = nil
	}
}

func (r *ttfReader) selectCmap() bool {
	if len(r.cmap) < 4 {
		return false
	}
	numSub := int(binary.BigEndian.Uint16(r.cmap[2:4]))
	if 4+8*numSub > len(r.cmap) {
		return false
	}
	bestPrio := -1
	for i := 0; i < numSub; i++ {
		rec := r.cmap[4+8*i:]
		plat := binary.BigEndian.Uint16(rec[0:2])
		enc := binary.BigEndian.Uint16(rec[2:4])
		off := int(binary.BigEndian.Uint32(rec[4:8]))
		if off+2 > len(r.cmap) {
			continue
		}
		fmtID := binary.BigEndian.Uint16(r.cmap[off : off+2])
		if fmtID != 4 && fmtID != 12 {
			continue
		}
		prio := 0
		if plat == 3 && enc == 10 && fmtID == 12 {
			prio = 4
		} else if plat == 0 && enc == 4 && fmtID == 12 {
			prio = 3
		} else if plat == 3 && enc == 1 && fmtID == 4 {
			prio = 2
		} else if plat == 0 && enc == 3 && fmtID == 4 {
			prio = 1
		}
		if prio > bestPrio {
			bestPrio = prio
			r.cmapFormat = fmtID
			r.cmapOff = off
		}
	}
	return bestPrio >= 0
}

func (r *ttfReader) glyphID(ch rune) uint16 {
	sub := r.cmap[r.cmapOff:]
	cp := uint32(ch)
	if r.cmapFormat == 12 {
		if len(sub) < 16 {
			return 0
		}
		nGroups := int(binary.BigEndian.Uint32(sub[12:16]))
		if 16+12*nGroups > len(sub) {
			return 0
		}
		lo, hi := 0, nGroups-1
		for lo <= hi {
			mid := (lo + hi) / 2
			g := sub[16+12*mid:]
			start := binary.BigEndian.Uint32(g[0:4])
			end := binary.BigEndian.Uint32(g[4:8])
			if cp < start {
				hi = mid - 1
			} else if cp > end {
				lo = mid + 1
			} else {
				return uint16(binary.BigEndian.Uint32(g[8:12]) + (cp - start))
			}
		}
		return 0
	}
	// Format 4 (BMP)
	if cp > 0xFFFF || len(sub) < 14 {
		return 0
	}
	segCount := int(binary.BigEndian.Uint16(sub[6:8])) / 2
	endOff := 14
	startOff := endOff + 2*segCount + 2
	deltaOff := startOff + 2*segCount
	rangeOff := deltaOff + 2*segCount
	if rangeOff+2*segCount > len(sub) {
		return 0
	}
	c16 := uint16(cp)
	lo, hi := 0, segCount-1
	for lo <= hi {
		mid := (lo + hi) / 2
		end := binary.BigEndian.Uint16(sub[endOff+2*mid:])
		if c16 > end {
			lo = mid + 1
			continue
		}
		start := binary.BigEndian.Uint16(sub[startOff+2*mid:])
		if c16 < start {
			hi = mid - 1
			continue
		}
		delta := binary.BigEndian.Uint16(sub[deltaOff+2*mid:])
		ro := binary.BigEndian.Uint16(sub[rangeOff+2*mid:])
		if ro == 0 {
			return c16 + delta
		}
		idxPos := rangeOff + 2*mid + int(ro) + 2*int(c16-start)
		if idxPos+2 > len(sub) {
			return 0
		}
		gid := binary.BigEndian.Uint16(sub[idxPos:])
		if gid == 0 {
			return 0
		}
		return gid + delta
	}
	return 0
}

func (r *ttfReader) advanceWidth(gid uint16) int {
	idx := int(gid)
	if idx >= r.numHMetric {
		idx = r.numHMetric - 1
	}
	if idx < 0 {
		return r.upm / 2
	}
	off := r.hmtx.off + int64(idx)*4
	if off+2 > r.hmtx.off+r.hmtx.len {
		return r.upm / 2
	}
	var b [2]byte
	if _, e := r.f.ReadAt(b[:], off); e != nil {
		return r.upm / 2
	}
	return int(binary.BigEndian.Uint16(b[:]))
}

func (r *ttfReader) glyphData(gid uint16) ([]byte, error) {
	if int(gid) >= r.numGlyphs {
		return nil, nil
	}
	var o0, o1 int64
	if r.locaFormat == 0 {
		var b [4]byte
		if _, e := r.f.ReadAt(b[:], r.loca.off+int64(gid)*2); e != nil {
			return nil, e
		}
		o0 = int64(binary.BigEndian.Uint16(b[0:2])) * 2
		o1 = int64(binary.BigEndian.Uint16(b[2:4])) * 2
	} else {
		var b [8]byte
		if _, e := r.f.ReadAt(b[:], r.loca.off+int64(gid)*4); e != nil {
			return nil, e
		}
		o0 = int64(binary.BigEndian.Uint32(b[0:4]))
		o1 = int64(binary.BigEndian.Uint32(b[4:8]))
	}
	if o1 <= o0 || o1 > r.glyf.len || o1-o0 > 65536 {
		return nil, nil
	}
	buf := make([]byte, o1-o0)
	if _, e := r.f.ReadAt(buf, r.glyf.off+o0); e != nil {
		return nil, e
	}
	return buf, nil
}

type ttfEdge struct {
	x0, y0, x1, y1 float64
	dir            int // +1 downward, -1 upward
}

func addLineEdge(edges *[]ttfEdge, x0, y0, x1, y1 float64) {
	if math.Abs(y1-y0) < 1e-6 {
		return
	}
	if y0 < y1 {
		*edges = append(*edges, ttfEdge{x0, y0, x1, y1, 1})
	} else {
		*edges = append(*edges, ttfEdge{x1, y1, x0, y0, -1})
	}
}

func addQuadEdge(edges *[]ttfEdge, x0, y0, cx, cy, x1, y1 float64) {
	const steps = 6
	px, py := x0, y0
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		mt := 1 - t
		nx := mt*mt*x0 + 2*mt*t*cx + t*t*x1
		ny := mt*mt*y0 + 2*mt*t*cy + t*t*y1
		addLineEdge(edges, px, py, nx, ny)
		px, py = nx, ny
	}
}

type ttfPt struct {
	x, y    float64
	onCurve bool
}

func (r *ttfReader) collectGlyphEdges(gid uint16, a, b, c, d, tx, ty float64, depth int, out *[]ttfEdge) {
	if depth > 8 {
		return
	}
	data, e := r.glyphData(gid)
	if e != nil || len(data) < 10 {
		return
	}
	nContours := int(int16(binary.BigEndian.Uint16(data[0:2])))
	if nContours == 0 {
		return
	}
	if nContours > 0 {
		pos := 10
		if pos+2*nContours+2 > len(data) {
			return
		}
		ends := make([]int, nContours)
		for i := 0; i < nContours; i++ {
			ends[i] = int(binary.BigEndian.Uint16(data[pos : pos+2]))
			pos += 2
		}
		nPts := ends[nContours-1] + 1
		if nPts <= 0 || nPts > 4096 {
			return
		}
		instrLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		pos += 2 + instrLen
		if pos > len(data) {
			return
		}
		flags := make([]byte, nPts)
		for i := 0; i < nPts && pos < len(data); i++ {
			fl := data[pos]
			pos++
			flags[i] = fl
			if fl&0x08 != 0 && pos < len(data) {
				rep := int(data[pos])
				pos++
				for j := 0; j < rep && i+1 < nPts; j++ {
					i++
					flags[i] = fl
				}
			}
		}
		xs := make([]int, nPts)
		curX := 0
		for i := 0; i < nPts; i++ {
			fl := flags[i]
			if fl&0x02 != 0 {
				if pos >= len(data) {
					return
				}
				dx := int(data[pos])
				pos++
				if fl&0x10 == 0 {
					dx = -dx
				}
				curX += dx
			} else if fl&0x10 == 0 {
				if pos+2 > len(data) {
					return
				}
				curX += int(int16(binary.BigEndian.Uint16(data[pos : pos+2])))
				pos += 2
			}
			xs[i] = curX
		}
		ys := make([]int, nPts)
		curY := 0
		for i := 0; i < nPts; i++ {
			fl := flags[i]
			if fl&0x04 != 0 {
				if pos >= len(data) {
					return
				}
				dy := int(data[pos])
				pos++
				if fl&0x20 == 0 {
					dy = -dy
				}
				curY += dy
			} else if fl&0x20 == 0 {
				if pos+2 > len(data) {
					return
				}
				curY += int(int16(binary.BigEndian.Uint16(data[pos : pos+2])))
				pos += 2
			}
			ys[i] = curY
		}
		xform := func(x, y float64) (float64, float64) {
			return a*x + b*y + tx, c*x + d*y + ty
		}
		start := 0
		for _, end := range ends {
			if end < start || end >= nPts {
				break
			}
			pts := make([]ttfPt, 0, end-start+1)
			for i := start; i <= end; i++ {
				px, py := xform(float64(xs[i]), float64(ys[i]))
				pts = append(pts, ttfPt{px, py, flags[i]&0x01 != 0})
			}
			m := len(pts)
			if m >= 2 {
				var sx, sy float64
				idx := 0
				if pts[0].onCurve {
					sx, sy = pts[0].x, pts[0].y
					idx = 1
				} else if pts[m-1].onCurve {
					sx, sy = pts[m-1].x, pts[m-1].y
				} else {
					sx = (pts[m-1].x + pts[0].x) * 0.5
					sy = (pts[m-1].y + pts[0].y) * 0.5
				}
				cx, cy := sx, sy
				hasCtrl := false
				ctrlX, ctrlY := 0.0, 0.0
				for k := 0; k < m; k++ {
					p := pts[(idx+k)%m]
					if p.onCurve {
						if hasCtrl {
							addQuadEdge(out, cx, cy, ctrlX, ctrlY, p.x, p.y)
							hasCtrl = false
						} else {
							addLineEdge(out, cx, cy, p.x, p.y)
						}
						cx, cy = p.x, p.y
					} else {
						if hasCtrl {
							mx, my := (ctrlX+p.x)*0.5, (ctrlY+p.y)*0.5
							addQuadEdge(out, cx, cy, ctrlX, ctrlY, mx, my)
							cx, cy = mx, my
						}
						ctrlX, ctrlY = p.x, p.y
						hasCtrl = true
					}
				}
				if hasCtrl {
					addQuadEdge(out, cx, cy, ctrlX, ctrlY, sx, sy)
				} else if cx != sx || cy != sy {
					addLineEdge(out, cx, cy, sx, sy)
				}
			}
			start = end + 1
		}
		return
	}

	// Composite glyph
	pos := 10
	for pos+4 <= len(data) {
		fl := binary.BigEndian.Uint16(data[pos : pos+2])
		compGID := binary.BigEndian.Uint16(data[pos+2 : pos+4])
		pos += 4
		var dx, dy float64
		if fl&0x0001 != 0 { // ARG_1_AND_2_ARE_WORDS
			if pos+4 > len(data) {
				break
			}
			if fl&0x0002 != 0 { // ARGS_ARE_XY_VALUES
				dx = float64(int16(binary.BigEndian.Uint16(data[pos : pos+2])))
				dy = float64(int16(binary.BigEndian.Uint16(data[pos+2 : pos+4])))
			}
			pos += 4
		} else {
			if pos+2 > len(data) {
				break
			}
			if fl&0x0002 != 0 {
				dx = float64(int8(data[pos]))
				dy = float64(int8(data[pos+1]))
			}
			pos += 2
		}
		ma, mb, mc, md := 1.0, 0.0, 0.0, 1.0
		if fl&0x0008 != 0 { // WE_HAVE_A_SCALE
			if pos+2 > len(data) {
				break
			}
			s := float64(int16(binary.BigEndian.Uint16(data[pos:pos+2]))) / 16384.0
			ma, md = s, s
			pos += 2
		} else if fl&0x0040 != 0 { // WE_HAVE_AN_X_AND_Y_SCALE
			if pos+4 > len(data) {
				break
			}
			ma = float64(int16(binary.BigEndian.Uint16(data[pos:pos+2]))) / 16384.0
			md = float64(int16(binary.BigEndian.Uint16(data[pos+2:pos+4]))) / 16384.0
			pos += 4
		} else if fl&0x0080 != 0 { // WE_HAVE_A_TWO_BY_TWO
			if pos+8 > len(data) {
				break
			}
			ma = float64(int16(binary.BigEndian.Uint16(data[pos:pos+2]))) / 16384.0
			mc = float64(int16(binary.BigEndian.Uint16(data[pos+2:pos+4]))) / 16384.0
			mb = float64(int16(binary.BigEndian.Uint16(data[pos+4:pos+6]))) / 16384.0
			md = float64(int16(binary.BigEndian.Uint16(data[pos+6:pos+8]))) / 16384.0
			pos += 8
		}
		na := a*ma + b*mc
		nb := a*mb + b*md
		nc := c*ma + d*mc
		nd := c*mb + d*md
		ntx := a*dx + b*dy + tx
		nty := c*dx + d*dy + ty
		r.collectGlyphEdges(compGID, na, nb, nc, nd, ntx, nty, depth+1, out)
		if fl&0x0020 == 0 { // MORE_COMPONENTS
			break
		}
	}
}

func rasterizeEdges(im *image.RGBA, edges []ttfEdge, col color.RGBA) {
	if len(edges) == 0 {
		return
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	minY, maxY := h, 0
	for _, ed := range edges {
		y0 := int(math.Floor(ed.y0))
		y1 := int(math.Ceil(ed.y1))
		if y0 < minY {
			minY = y0
		}
		if y1 > maxY {
			maxY = y1
		}
	}
	if minY < 0 {
		minY = 0
	}
	if maxY > h {
		maxY = h
	}
	if minY >= maxY {
		return
	}
	type hit struct {
		x   float64
		dir int
	}
	cov := make([]float64, w)
	var hits []hit
	const subSamples = 4
	const invSub = 1.0 / subSamples
	for y := minY; y < maxY; y++ {
		for i := range cov {
			cov[i] = 0
		}
		for s := 0; s < subSamples; s++ {
			sy := float64(y) + (float64(s)+0.5)*invSub
			hits = hits[:0]
			for _, ed := range edges {
				if sy >= ed.y0 && sy < ed.y1 {
					t := (sy - ed.y0) / (ed.y1 - ed.y0)
					hits = append(hits, hit{ed.x0 + t*(ed.x1-ed.x0), ed.dir})
				}
			}
			if len(hits) < 2 {
				continue
			}
			sort.Slice(hits, func(i, j int) bool { return hits[i].x < hits[j].x })
			winding := 0
			for i := 0; i+1 < len(hits); i++ {
				winding += hits[i].dir
				if winding == 0 {
					continue
				}
				x0, x1 := hits[i].x, hits[i+1].x
				if x1 <= 0 || x0 >= float64(w) {
					continue
				}
				if x0 < 0 {
					x0 = 0
				}
				if x1 > float64(w) {
					x1 = float64(w)
				}
				ix0 := int(math.Floor(x0))
				ix1 := int(math.Floor(x1))
				if ix0 == ix1 {
					if ix0 >= 0 && ix0 < w {
						cov[ix0] += (x1 - x0) * invSub
					}
				} else {
					if ix0 >= 0 && ix0 < w {
						cov[ix0] += (float64(ix0+1) - x0) * invSub
					}
					for ix := ix0 + 1; ix < ix1 && ix < w; ix++ {
						if ix >= 0 {
							cov[ix] += invSub
						}
					}
					if ix1 >= 0 && ix1 < w {
						cov[ix1] += (x1 - float64(ix1)) * invSub
					}
				}
			}
		}
		for x := 0; x < w; x++ {
			if cov[x] > 0 {
				a := int(math.Round(cov[x] * 255))
				if a > 255 {
					a = 255
				}
				blend(im, x, y, col, a)
			}
		}
	}
}

func (r *ttfReader) drawText(im *image.RGBA, x, topY, maxW, pixelHeight int, effAsc, effDesc int16, text string, col color.RGBA, fallback *ttfReader) {
	span := int(effAsc) - int(effDesc)
	if span <= 0 {
		return
	}
	scale := float64(pixelHeight) / float64(span)
	baseline := float64(topY) + float64(effAsc)*scale
	penX := float64(x)
	var edges []ttfEdge
	for _, ch := range text {
		src := r
		gid := src.glyphID(ch)
		sc := scale
		if gid == 0 && ch != ' ' && fallback != nil {
			if fg := fallback.glyphID(ch); fg != 0 {
				src = fallback
				gid = fg
				fSpan := fallback.ascent - fallback.descent
				if fSpan > 0 {
					sc = float64(pixelHeight) / float64(fSpan)
				}
			}
		}
		adv := float64(src.advanceWidth(gid)) * sc
		if penX+adv > float64(x+maxW) {
			break
		}
		if gid != 0 {
			edges = edges[:0]
			// Font Y is up; screen Y is down -> d = -sc
			src.collectGlyphEdges(gid, sc, 0, 0, -sc, penX, baseline, 0, &edges)
			rasterizeEdges(im, edges, col)
		}
		penX += adv
	}
}

type fontPreviewMode uint8

const (
	previewSystem fontPreviewMode = iota
	previewCJK
	previewScale
)

func hasCJKGlyph(path string) bool {
	r, e := openTTFReader(path)
	if e != nil {
		return false
	}
	defer r.close()
	return r.glyphID('中') != 0 || r.glyphID('あ') != 0 || r.glyphID('한') != 0
}

// renderFontPreview renders a 1:1 Q2 Pod preview (20px title + 15px subtitle)
// using the exact stb_truetype vertical scale formula and active Font Size setting.
func renderFontPreview(path, scaleID string, mode fontPreviewMode, w, h int, bg, ink, quiet color.RGBA) (*image.RGBA, error) {
	r, e := openTTFReader(path)
	if e != nil {
		return nil, e
	}
	defer r.close()
	effAsc, effDesc, e := computeScaledMetrics(r.upm, r.ascent, r.descent, scaleID)
	if e != nil {
		return nil, e
	}
	var fallback *ttfReader
	if path != fontTarget {
		if fb, err := openTTFReader(fontTarget); err == nil {
			fallback = fb
			defer fb.close()
		}
	}
	line1, line2 := "Aa Bb Cc 03:45", "Now Playing - Artist & Album"
	switch mode {
	case previewCJK:
		line1, line2 = "繁體 簡體 日本語 한국어", "音樂 音乐 あいう 가나다"
	case previewScale:
		line1, line2 = "Aa 繁體 簡體 日本語 한국어", "Now Playing 03:45"
	}
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	rect(im, 0, 0, w, h, bg)
	// Line 1: 20px (Q2 Pod nameFace / song title / list size)
	r.drawText(im, 10, 10, w-20, 20, effAsc, effDesc, line1, ink, fallback)
	// Line 2: 15px (Q2 Pod tabFace / artist subtitle size)
	r.drawText(im, 10, 48, w-20, 15, effAsc, effDesc, line2, quiet, fallback)
	return im, nil
}

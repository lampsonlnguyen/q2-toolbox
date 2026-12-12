package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func rec(typ, code uint16, value int32) []byte {
	b := make([]byte, inputEventSize)
	o := inputEventSize - 8
	binary.LittleEndian.PutUint16(b[o:], typ)
	binary.LittleEndian.PutUint16(b[o+2:], code)
	binary.LittleEndian.PutUint32(b[o+4:], uint32(value))
	return b
}

func TestEvdevKeysAndWheel(t *testing.T) {
	now := time.Now()
	k := &evdevDecoder{last: -1}
	if e, ok := k.decode(rec(evKey, 103, 1), now); !ok || e.kind != 'k' || e.act != 'd' || e.code != keyReturn {
		t.Fatal("Return down", e)
	}
	if e, ok := k.decode(rec(evKey, 116, 0), now); !ok || e.act != 'u' || e.code != keyCentre {
		t.Fatal("Centre up", e)
	}
	if _, ok := k.decode(rec(evKey, 116, 2), now); ok {
		t.Fatal("a repeat is no event")
	}
	if p, ok := parseEvent([]byte("k d 170")); !ok || p.code != keyReturn {
		t.Fatal("raw form")
	}
	w := &evdevDecoder{wheel: true, last: -1}
	if _, ok := w.decode(rec(evAbs, absX, 190), now); ok {
		t.Fatal("touch-down anchors")
	}
	if e, ok := w.decode(rec(evAbs, absX, 5), now); !ok || e.kind != 'w' || e.code != 15 {
		t.Fatal("wrap forward", e)
	}
	if e, ok := w.decode(rec(evAbs, absX, 195), now); !ok || e.code != -10 {
		t.Fatal("wrap back", e)
	}
	w.decode(rec(evAbs, absPrs, 0), now)
	if _, ok := w.decode(rec(evAbs, absX, 50), now); ok {
		t.Fatal("a new touch anchors again")
	}
}

func TestWifiSwitch(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.ini")
	os.WriteFile(p, []byte("[Q2POD]\nWIFI=1\n[SYSSET]\nWIFI=0\n"), 0600)
	if wifiSwitchOn(p) {
		t.Fatal("off")
	}
	os.WriteFile(p, []byte("[SYSSET]\nWIFI=1\n"), 0600)
	if !wifiSwitchOn(p) || wifiSwitchOn(filepath.Join(t.TempDir(), "none")) {
		t.Fatal("on")
	}
}

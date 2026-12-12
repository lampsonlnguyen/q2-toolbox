package main

// Takeover input. As a takeover app Toolbox runs with Q2 Pod stopped, so no
// firmware socket sends it events: it reads the Q2's evdev nodes itself, as
// Rockbox's Q2 port does (DiamondBond/q2-rockbox button-q2.c). The keys are
// "md-gpio-keys"; the wheel is "hyn_sliderbar", a capacitive ring reporting
// the finger's position as ABS_X (1..200 a turn, rising anticlockwise) and its
// touch as ABS_PRESSURE. Events become the same k/w events the firmware's
// socket would send, so the UI code is unchanged. The touchscreen is not read.

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"syscall"
)

const (
	evKey  = 0x01
	evAbs  = 0x03
	absX   = 0x00
	absPrs = 0x18
)

// Linux key codes to the AWTK codes the firmware sends (input.go).
var evdevKeys = map[uint16]int{
	103: keyReturn, // KEY_UP: Return
	108: keyPlay,   // KEY_DOWN: Play/Pause
	116: keyCentre, // KEY_POWER: the wheel's centre
	165: keyPrev,   // KEY_PREVIOUSSONG
	163: keyNext,   // KEY_NEXTSONG
}

// inputEventSize is struct input_event's size on this build: a timeval, then
// type, code and value.
var inputEventSize = int(unsafe.Sizeof(syscall.Timeval{})) + 8

// evdevDecoder turns raw input_event records into firmware-style events.
type evdevDecoder struct {
	wheel bool
	last  int // the wheel's last position, -1 with no finger
}

func (d *evdevDecoder) decode(rec []byte, now time.Time) (event, bool) {
	tv := len(rec) - 8
	typ, code := binary.LittleEndian.Uint16(rec[tv:]), binary.LittleEndian.Uint16(rec[tv+2:])
	value := int(int32(binary.LittleEndian.Uint32(rec[tv+4:])))
	if !d.wheel {
		k, ok := evdevKeys[code]
		if typ != evKey || !ok || value == 2 { // a repeat: the UI acts on the release
			return event{}, false
		}
		act := byte('u')
		if value == 1 {
			act = 'd'
		}
		return event{kind: 'k', act: act, code: k, at: now, raw: []byte(fmt.Sprintf("k %c %d", act, k))}, true
	}
	if typ != evAbs {
		return event{}, false
	}
	switch {
	case code == absPrs && value == 0:
		d.last = -1
	case code == absX && d.last < 0:
		d.last = value
	case code == absX:
		t := value - d.last
		if t > 100 {
			t -= 200
		} else if t < -100 {
			t += 200
		}
		d.last = value
		if t != 0 {
			return event{kind: 'w', code: t, at: now, raw: []byte(fmt.Sprintf("w %d", t))}, true
		}
	}
	return event{}, false
}

// openEvdevInput opens the keys and the wheel; an error when neither is there
// (a desktop host), so the caller can use the socket instead.
func openEvdevInput() (*input, error) {
	in := &input{events: make(chan event, 64), errs: make(chan error, 1), closed: make(chan struct{})}
	found := 0
	for i := 0; i < 16; i++ {
		name, _ := os.ReadFile(fmt.Sprintf("/sys/class/input/event%d/device/name", i))
		n := strings.TrimSpace(string(name))
		if n != "md-gpio-keys" && n != "hyn_sliderbar" {
			continue
		}
		f, e := os.Open(filepath.Join("/dev/input", fmt.Sprintf("event%d", i)))
		if e != nil {
			continue
		}
		in.files = append(in.files, f)
		found++
		go in.readEvdev(f, &evdevDecoder{wheel: n == "hyn_sliderbar", last: -1})
	}
	if found == 0 {
		return nil, fmt.Errorf("no Q2 keys or wheel")
	}
	return in, nil
}

func (in *input) readEvdev(f *os.File, d *evdevDecoder) {
	buf := make([]byte, inputEventSize*16)
	for {
		n, e := f.Read(buf)
		if e != nil {
			select {
			case <-in.closed:
			default:
				select {
				case in.errs <- fmt.Errorf("input %s: %w", f.Name(), e):
				default:
				}
			}
			return
		}
		now := time.Now()
		for off := 0; off+inputEventSize <= n; off += inputEventSize {
			ev, ok := d.decode(buf[off:off+inputEventSize], now)
			if !ok {
				continue
			}
			select {
			case in.events <- ev:
			case <-in.closed:
				return
			}
		}
	}
}

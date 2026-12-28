package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var sendProc = user.NewProc("SendMessageW")
var setProc = user.NewProc("SetWindowTextW")
var getProc = user.NewProc("GetWindowTextW")
var win uintptr
var controls = map[int]uintptr{}
var panels = map[int]int{}
var fonts = map[int]uintptr{}
var brushes = map[uintptr]uintptr{}
var palette = map[uintptr][2]uintptr{}
var buttons = map[uintptr]string{}
var primary uintptr = 0x624410

const white = 0xffffff
const dark = 0x372719
const accent = 0x60400d
const muted = 0x70665b
const mint = 0xc2f7a3
const fog = 0xf7f8f5

func u(s string) *uint16                     { p, _ := syscall.UTF16PtrFromString(s); return p }
func ptr[T any](p *T) uintptr                { return uintptr(unsafe.Pointer(p)) }
func call(n string, args ...uintptr) uintptr { v, _, _ := user.NewProc(n).Call(args...); return v }
func g(n string, args ...uintptr) uintptr    { v, _, _ := gdi.NewProc(n).Call(args...); return v }
func hideChild(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func dialog(owner uintptr, title, body string, style uintptr) uintptr {
	a, b := u(body), u(title)
	r := call("MessageBoxW", owner, ptr(a), ptr(b), style)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return r
}
func startupError(e error)                  { dialog(0, "Hearth", e.Error(), 16) }
func msg(id int, m, a, b uintptr) uintptr   { r, _, _ := sendProc.Call(controls[id], m, a, b); return r }
func addString(id int, m uintptr, s string) { p := u(s); msg(id, m, 0, ptr(p)); runtime.KeepAlive(p) }
func set(id int, s string)                  { p := u(s); setProc.Call(controls[id], ptr(p)); runtime.KeepAlive(p) }
func value(id int) string {
	var b [1024]uint16
	var pin runtime.Pinner
	pin.Pin(&b)
	defer pin.Unpin()
	getProc.Call(controls[id], ptr(&b[0]), 1024)
	return syscall.UTF16ToString(b[:])
}
func enable(id int, ok bool) {
	v := uintptr(0)
	if ok {
		v = 1
	}
	call("EnableWindow", controls[id], v)
}
func brush(c uintptr) uintptr {
	if brushes[c] == 0 {
		brushes[c] = g("CreateSolidBrush", c)
	}
	return brushes[c]
}
func font(size int) uintptr {
	if f := fonts[size]; f != 0 {
		return f
	}
	key, weight := size, 400
	if size < 0 {
		size = -size
		weight = 650
	}
	name := u("Segoe UI")
	fonts[key] = g("CreateFontW", uintptr(int32(-size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(name))
	runtime.KeepAlive(name)
	return fonts[key]
}

type rect struct{ L, T, R, B int32 }
type item struct {
	Kind, ID, Action, State uint32
	H, DC                   uintptr
	R                       rect
	Data                    uintptr
}

func drawButton(it *item) uintptr {
	bg, fg := uintptr(0xe8efeb), uintptr(dark)
	id := int(it.ID)
	if id == startID || id == stopID {
		bg = primary
		fg = white
	}
	if id == stopID {
		bg = 0x3657a7
	}
	if id == tabWorld+tab {
		bg = dark
		fg = mint
	}
	if it.State&1 != 0 {
		bg = 0x75613a
		fg = white
	}
	if it.State&4 != 0 {
		bg = 0xf2f4f2
		fg = 0xa09991
	}
	call("FillRect", it.DC, ptr(&it.R), brush(bg))
	old := g("SelectObject", it.DC, font(-15))
	g("SetBkMode", it.DC, 1)
	g("SetTextColor", it.DC, fg)
	p := u(buttons[it.H])
	call("DrawTextW", it.DC, ptr(p), 0xffffffff, ptr(&it.R), 0x825)
	runtime.KeepAlive(p)
	g("SelectObject", it.DC, old)
	if it.State&16 != 0 {
		r := it.R
		var pin runtime.Pinner
		pin.Pin(&r)
		defer pin.Unpin()
		r.L += 3
		r.T += 3
		r.R -= 3
		r.B -= 3
		call("DrawFocusRect", it.DC, ptr(&r))
	}
	return 1
}
func control(id int, class, label string, style uintptr, x, y, w, h, size, page int) uintptr {
	a, b := u(class), u(label)
	ex := uintptr(0)
	if class == "EDIT" || class == "LISTBOX" {
		ex = 0x200
	}
	hw := call("CreateWindowExW", ex, ptr(a), ptr(b), style|0x40000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), win, uintptr(id), instance, 0)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	if hw == 0 {
		panic(fmt.Sprintf("Control %d unavailable", id))
	}
	controls[id] = hw
	panels[id] = page
	msg(id, 0x30, font(size), 0)
	palette[hw] = [2]uintptr{dark, white}
	return hw
}

var nextLabel = 500

func label(page, x, y, w, h, size int, s string, fg, bg uintptr) int {
	nextLabel++
	hw := control(nextLabel, "STATIC", s, 0x80, x, y, w, h, size, page)
	palette[hw] = [2]uintptr{fg, bg}
	return nextLabel
}
func button(id, page, x, y, w, h int, s string) {
	hw := control(id, "BUTTON", s, 0x1000b, x, y, w, h, -15, page)
	buttons[hw] = s
}

type wc struct {
	Style                      uint32
	Proc                       uintptr
	ClassExtra, WindowExtra    int32
	Instance, Icon, Cursor, Bg uintptr
	Menu, Name                 *uint16
}
type message struct {
	HW      uintptr
	Msg     uint32
	WP, LP  uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

var instance uintptr

func windowProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x14:
		for _, part := range []struct {
			r     rect
			color uintptr
		}{
			{rect{0, 0, 834, 60}, dark}, {rect{0, 60, 225, 548}, fog}, {rect{225, 60, 834, 548}, white},
		} {
			var pin runtime.Pinner
			pin.Pin(&part.r)
			call("FillRect", w, ptr(&part.r), brush(part.color))
			pin.Unpin()
		}
		return 1
	case 0x135, 0x138:
		if colors, ok := palette[l]; ok {
			g("SetTextColor", w, colors[0])
			g("SetBkColor", w, colors[1])
			return brush(colors[1])
		}
	case 0x2b:
		if w != 0 {
			return drawButton((*item)(unsafe.Pointer(l)))
		}
	case 0x111:
		if ready {
			action(int(w&65535), int(w>>16))
		}
		return 0
	case 0x113:
		if ready {
			refresh()
		}
		return 0
	case 0x10:
		if !ready || canClose() {
			call("DestroyWindow", h)
		}
		return 0
	case 2:
		call("PostQuitMessage", 0)
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func desktop() {
	runtime.LockOSThread()
	var pin runtime.Pinner
	defer pin.Unpin()
	defer runtime.UnlockOSThread()
	instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	cls := u("HearthDesktopWindow")
	c := wc{Proc: syscall.NewCallback(windowProc), Instance: instance, Cursor: call("LoadCursorW", 0, 32512), Bg: brush(white), Name: cls}
	pin.Pin(&c)
	pin.Pin(cls)
	if call("RegisterClassW", ptr(&c)) == 0 {
		startupError(fmt.Errorf("Cannot register Hearth window"))
		return
	}
	r := rect{R: 834, B: 548}
	const style = 0x02ca0000
	pin.Pin(&r)
	call("AdjustWindowRect", ptr(&r), style, 0)
	width, height := uintptr(r.R-r.L), uintptr(r.B-r.T)
	title := u("Hearth  •  Minecraft Server Manager")
	win = call("CreateWindowExW", 0, ptr(cls), ptr(title), style, 0x80000000, 0, width, height, 0, 0, instance, 0)
	runtime.KeepAlive(cls)
	runtime.KeepAlive(title)
	runtime.KeepAlive(c)
	if win == 0 {
		startupError(fmt.Errorf("Cannot open Hearth window"))
		return
	}
	buildUI()
	ready = true
	call("ShowWindow", win, 5)
	call("UpdateWindow", win)
	var m message
	pin.Pin(&m)
	for {
		v := call("GetMessageW", ptr(&m), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		if call("IsDialogMessageW", win, ptr(&m)) == 0 {
			call("TranslateMessage", ptr(&m))
			call("DispatchMessageW", ptr(&m))
		}
	}
}

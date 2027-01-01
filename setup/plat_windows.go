package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func guessNative(string) bool { return false }
func openTerminalIfNeeded()   {}

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

func (g guid) String() string {
	return fmt.Sprintf("{%08X-%04X-%04X-%X-%X}", g.A, g.B, g.C, g.D[:2], g.D[2:])
}

func findHomes(g Game) []Home {
	var dirs []string
	// Documents may have been moved, for example into OneDrive, so ask Windows
	folder := guid{0xFDD39AD0, 0x238F, 0x46AF, [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}
	var p *uint16
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath").Call(uintptr(unsafe.Pointer(&folder)), 0, 0, uintptr(unsafe.Pointer(&p)))
	if r == 0 && p != nil {
		dirs = append(dirs, syscall.UTF16ToString(unsafe.Slice(p, 1024)[:utf16len(p)]))
		syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(p)))
	}
	u := os.Getenv("USERPROFILE")
	dirs = append(dirs, filepath.Join(u, "Documents"), filepath.Join(u, "OneDrive", "Documents"))
	var o []Home
	seen := map[string]bool{}
	for _, d := range dirs {
		h := filepath.Join(d, g.Folder)
		if st, err := os.Stat(h); err == nil && st.IsDir() && !seen[strings.ToLower(h)] {
			seen[strings.ToLower(h)] = true
			o = append(o, Home{g, h, false, d})
		}
	}
	return o
}

func utf16len(p *uint16) int {
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return n
}

func running(g Game) bool {
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(h, &e); err == nil; err = syscall.Process32Next(h, &e) {
		n := strings.ToLower(syscall.UTF16ToString(e.ExeFile[:]))
		for _, x := range g.Exe {
			if n == x+".exe" {
				return true
			}
		}
	}
	return false
}

// ------------------------------------------------ controllers, from DirectInput --

type diInstance struct {
	Size              uint32
	Instance, Product guid
	DevType           uint32
	InstName          [260]uint16
	ProdName          [260]uint16
	FFDriver          guid
	UsagePage, Usage  uint16
}
type diCaps struct {
	Size, Flags, DevType, Axes, Buttons, POVs, FFSample, FFMin, Firmware, Hardware, FFVersion uint32
}

// method calls entry n of a COM object's method table
func method(obj unsafe.Pointer, n int, a ...uintptr) uintptr {
	table := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(table, uintptr(n)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, a...)...)
	return r
}

var found []diInstance
var onDevice = syscall.NewCallback(func(d *diInstance, _ uintptr) uintptr {
	found = append(found, *d)
	return 1
})

func attached(Home) []Device {
	create := syscall.NewLazyDLL("dinput8.dll").NewProc("DirectInput8Create")
	if create.Find() != nil {
		return nil
	}
	mod, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	iid := guid{0xBF798031, 0x483A, 0x4DA2, [8]byte{0xAA, 0x99, 0x5D, 0x64, 0xED, 0x36, 0x97, 0x00}} // IDirectInput8W
	var di unsafe.Pointer
	if r, _, _ := create.Call(mod, 0x0800, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&di)), 0); r != 0 || di == nil {
		return nil
	}
	defer method(di, 2)
	found = nil
	method(di, 4, 4, onDevice, 0, 1) // EnumDevices: game controllers that are plugged in
	var o []Device
	for i := range found {
		d := found[i]
		id := "di8.'" + d.Instance.String() + "|" + d.Product.String() + "'"
		if !isHaulCommander(id) {
			continue
		}
		var dev unsafe.Pointer
		if method(di, 3, uintptr(unsafe.Pointer(&d.Instance)), uintptr(unsafe.Pointer(&dev)), 0) != 0 || dev == nil {
			continue
		}
		c := diCaps{}
		c.Size = uint32(unsafe.Sizeof(c))
		r := method(dev, 3, uintptr(unsafe.Pointer(&c)))
		method(dev, 2)
		if r>>31&1 == 0 {
			o = append(o, Device{id, int(c.Buttons)})
		}
	}
	return o
}

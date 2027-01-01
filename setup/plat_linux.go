package main

import (
	"fmt"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

func guessNative(dir string) bool { return !strings.Contains(dir, "/pfx/") }

func findHomes(g Game) []Home {
	home, _ := os.UserHomeDir()
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local/share")
	}
	var o []Home
	seen := map[string]bool{}
	add := func(dir string, native bool, note string) {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil || seen[real] {
			return
		}
		if st, err := os.Stat(real); err != nil || !st.IsDir() {
			return
		}
		seen[real] = true
		o = append(o, Home{g, dir, native, note})
	}
	add(filepath.Join(data, g.Folder), true, "Linux version")
	flat := filepath.Join(home, ".var/app/com.valvesoftware.Steam")
	add(filepath.Join(flat, ".local/share", g.Folder), true, "Linux version, Flatpak Steam")
	add(filepath.Join(flat, "data", g.Folder), true, "Linux version, Flatpak Steam")
	// Proton keeps a Windows Documents folder inside the Steam library
	path := regexp.MustCompile(`"path"\s+"([^"]+)"`)
	libs := []string{}
	for _, s := range []string{filepath.Join(home, ".steam/steam"), filepath.Join(home, ".steam/root"), filepath.Join(data, "Steam"), filepath.Join(flat, "data/Steam"), filepath.Join(flat, ".local/share/Steam"), filepath.Join(home, "snap/steam/common/.local/share/Steam")} {
		libs = append(libs, s)
		if b, err := os.ReadFile(filepath.Join(s, "steamapps/libraryfolders.vdf")); err == nil {
			for _, m := range path.FindAllStringSubmatch(string(b), -1) {
				libs = append(libs, strings.ReplaceAll(m[1], `\\`, `\`))
			}
		}
	}
	for _, l := range libs {
		for _, d := range []string{"Documents", "My Documents"} {
			add(filepath.Join(l, "steamapps/compatdata", g.AppID, "pfx/drive_c/users/steamuser", d, g.Folder), false, "Windows version in Proton")
		}
	}
	return o
}

// attached lists the boxes Linux can see. Proton gives controllers its own ids,
// so for the Windows version the game's own record is used instead.
func attached(h Home) []Device {
	if !h.Native {
		return nil
	}
	known := recordedIDs(h)
	b, err := os.ReadFile("/proc/bus/input/devices")
	if err != nil {
		return nil
	}
	return parseInput(string(b), known, func(ev string) int {
		k, _ := os.ReadFile("/sys/class/input/" + ev + "/device/capabilities/key")
		return countBits(string(k))
	})
}

var (
	busLine = regexp.MustCompile(`I: Bus=\w+ Vendor=(\w+) Product=(\w+)`)
	evName  = regexp.MustCompile(`\bevent\d+\b`)
)

func parseInput(text string, known []string, buttons func(string) int) []Device {
	var o []Device
	for _, block := range strings.Split(text, "\n\n") {
		m, ev := busLine.FindStringSubmatch(block), evName.FindString(block)
		if m == nil || ev == "" || !strings.Contains(block, "js") {
			continue
		}
		id := fmt.Sprintf("evdev.'/dev/input/%s@usb-%s:%s'", ev, strings.ToLower(m[1]), strings.ToLower(m[2]))
		if !isHaulCommander(id) {
			continue
		}
		// if the game has written an id in some other style, use that
		for _, k := range known {
			if !strings.HasPrefix(k, "evdev.") {
				id = k
			}
		}
		o = append(o, Device{id, buttons(ev)})
	}
	return o
}

func countBits(s string) int {
	n := 0
	for _, w := range strings.Fields(s) {
		v, _ := strconv.ParseUint(w, 16, 64)
		n += bits.OnesCount64(v)
	}
	return n
}

func running(g Game) bool {
	ps, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, p := range ps {
		b, _ := os.ReadFile(p)
		for _, e := range g.Exe {
			if strings.HasPrefix(strings.ToLower(string(b)), e) {
				return true
			}
		}
	}
	return false
}

// A double-clicked program has no window on Linux, so open one.
func openTerminalIfNeeded() {
	if os.Getenv("HAULCOMMANDER_TERMINAL") != "" {
		return
	}
	var t [64]byte
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, 0, syscall.TCGETS, uintptr(unsafe.Pointer(&t))); e == 0 {
		return // already in a terminal
	}
	if st, err := os.Stdin.Stat(); err == nil && (st.Mode()&os.ModeNamedPipe != 0 || st.Mode().IsRegular()) {
		return // answers are being fed in by a script
	}
	self, err := os.Executable()
	if err != nil || os.Getenv("DISPLAY")+os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	for _, t := range [][]string{{"konsole", "-e"}, {"ptyxis", "--"}, {"kgx", "--"}, {"gnome-terminal", "--wait", "--"}, {"xfce4-terminal", "-x"}, {"alacritty", "-e"}, {"kitty"}, {"foot"}, {"wezterm", "start", "--"}, {"xterm", "-e"}} {
		if p, err := exec.LookPath(t[0]); err == nil {
			c := exec.Command(p, append(t[1:], self)...)
			c.Env = append(os.Environ(), "HAULCOMMANDER_TERMINAL=1")
			if c.Run() == nil {
				os.Exit(0)
			}
		}
	}
}

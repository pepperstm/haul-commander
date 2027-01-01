package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const hc = "di8.'{A5E0C7C0-0C33-11EC-8001-444553540000}|{80372341-0000-0000-0000-504944564944}'"
const hc2 = "di8.'{B7E0C7C0-0C33-11EC-8002-444553540000}|{80372341-0000-0000-0000-504944564944}'"
const wheel = "di8.'{71E32520-9DAF-11E9-8001-444553540000}|{C29B046D-0000-0000-0000-504944564944}'"

func load(t *testing.T, dev map[string]string, mix map[string]string) *Controls {
	b, err := os.ReadFile("../ref/scroll.sii")
	if err != nil {
		t.Skip("no sample file")
	}
	c, err := parseControls(string(b))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range dev {
		c.set(devLine, c.dev[k], v)
	}
	for k, v := range mix {
		c.set(mixLine, c.mix[k], v)
	}
	return c
}
func mixOf(c *Controls, n string) string { return c.get(mixLine, c.mix[n]) }

func TestAssign(t *testing.T) {
	for _, m := range models {
		c := load(t, map[string]string{"joy": wheel, "joy2": hc}, map[string]string{"horn": "keyboard.h?0 | joy.b5?0 | semantical.horn?0", "radio": "joy2.b46?0 | semantical.radio?0", "pause": "modifier(no_modifier, joy2.b1?0)"})
		before := strings.Split(c.text(), "\n")
		r := c.assign("joy2", m.Keys)
		after := strings.Split(c.text(), "\n")
		want := 0
		for _, k := range m.Keys {
			if k.Mix == "" {
				continue
			}
			want++
			b := regexp.MustCompile(`joy2\.b` + itoa(k.Button) + `\?0`)
			if n := len(b.FindAllString(mixOf(c, k.Mix), -1)); n != 1 {
				t.Errorf("%s: %q", k.Name, mixOf(c, k.Mix))
			}
			if n := len(b.FindAllString(c.text(), -1)); n != 1 && k.Button != 1 {
				t.Errorf("button %d used %d times", k.Button, n)
			}
		}
		if r.Assigned != want || len(r.Missing) != 0 || len(r.Custom) != 1 {
			t.Errorf("result %+v want %d", r, want)
		}
		if len(before) != len(after) {
			t.Fatal("line count changed")
		}
		mixes := map[string]bool{"radio": true}
		for _, k := range m.Keys {
			mixes[k.Mix] = true
		}
		for i := range before {
			if before[i] != after[i] {
				if x := mixLine.FindStringSubmatch(trimEOL(after[i])); x == nil || !mixes[x[2]] {
					t.Errorf("unexpected change: %s", after[i])
				}
				if strings.HasSuffix(before[i], "\r") != strings.HasSuffix(after[i], "\r") {
					t.Error("line ending changed")
				}
			}
		}
		if h := mixOf(c, "horn"); !strings.Contains(h, "keyboard.h?0 | joy.b5?0") || !strings.HasSuffix(h, "semantical.horn?0") {
			t.Errorf("horn lost a key: %s", h)
		}
		once := c.text()
		c.assign("joy2", m.Keys)
		if c.text() != once {
			t.Error("running twice changes the result")
		}
	}
}
func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func TestSlots(t *testing.T) {
	defer func() { attachedBoxes = attached }()
	p := Profile{Home: Home{Dir: t.TempDir()}}
	mk2, hcas := models[0], models[1]
	try := func(name string, m Model, boxes []Device, dev map[string]string, slot, id string, fail bool) {
		attachedBoxes = func(Home) []Device { return boxes }
		c := load(t, dev, nil)
		s, i, err := chooseSlot(m, p, c)
		if fail != (err != nil) || !fail && (s != slot || i != id) {
			t.Errorf("%s: got %s %s %v", name, s, i, err)
		}
	}
	try("new box", hcas, []Device{{hc, 64}}, map[string]string{"joy": wheel}, "joy2", hc, false)
	try("no wheel", hcas, []Device{{hc, 64}}, nil, "joy2", hc, false)
	try("slot two busy", hcas, []Device{{hc, 64}}, map[string]string{"joy": wheel, "joy2": wheel}, "joy3", hc, false)
	try("already chosen", hcas, []Device{{hc, 64}}, map[string]string{"joy": wheel, "joy3": hc}, "joy3", hc, false)
	try("moved to another port", hcas, []Device{{hc2, 64}}, map[string]string{"joy2": hc}, "joy2", hc2, false)
	try("both boxes, same id twice (game bug)", hcas, []Device{{hc, 49}, {hc2, 64}}, map[string]string{"joy2": hc, "joy3": hc}, "joy3", hc2, false)
	try("both boxes, Mk 2 chosen", mk2, []Device{{hc, 49}, {hc2, 64}}, map[string]string{"joy2": hc, "joy3": hc}, "joy2", hc, false)
	try("both boxes, one set up", hcas, []Device{{hc, 49}, {hc2, 64}}, map[string]string{"joy2": hc}, "joy3", hc2, false)
	try("wrong model", hcas, []Device{{hc, 49}}, nil, "", "", true)
	try("unplugged, known", hcas, nil, map[string]string{"joy4": hc}, "joy4", hc, false)
	try("unplugged, unknown", hcas, nil, nil, "", "", true)
	os.WriteFile(p.Home.Dir+"/global_controls.sii", []byte("x: \"device `"+hc+"`\""), 0o644)
	try("only in the game's own list", hcas, nil, map[string]string{"joy": wheel}, "joy2", hc, false)
}

func TestIDs(t *testing.T) {
	for _, s := range []string{hc, "evdev.'/dev/input/event17@usb-2341:8037'", "sdl.'030000004123000037800000", "di8.'{..}|{92061b4f-0000-0000-0000-504944564944}'"} {
		if !isHaulCommander(s) {
			t.Error("not recognised", s)
		}
	}
	for _, s := range []string{wheel, "evdev.'/dev/input/event14@usb-046d:c21d'", "xinput.xinput_gamepad_1"} {
		if isHaulCommander(s) {
			t.Error("wrongly recognised", s)
		}
	}
	if profileName("447269766 572") == "Driver" || profileName("447269766572") != "Driver" {
		t.Error("profile name")
	}
	for _, f := range []string{"tom.sii", "cc.sii", "brake.sii"} {
		b, err := os.ReadFile("../ref/" + f)
		if err != nil {
			continue
		}
		c, err := parseControls(string(b))
		if err != nil {
			t.Error(f, err)
			continue
		}
		r := c.assign("joy3", models[1].Keys)
		t.Logf("%s: %d assigned, %d not in that game version", f, r.Assigned, len(r.Missing))
	}
}

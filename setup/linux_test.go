//go:build linux

package main

import "testing"

func TestEvdev(t *testing.T) {
	in := "I: Bus=0003 Vendor=046d Product=c29b Version=0111\nN: Name=\"G27\"\nH: Handlers=event5 js0\n\nI: Bus=0003 Vendor=2341 Product=8037 Version=0101\nN: Name=\"Arduino LLC Arduino Micro\"\nH: Handlers=event17 js1\nB: KEY=1\n\n"
	d := parseInput(in, nil, func(string) int { return countBits("ffffffffffff 0 0 0 0 0 0 ffff00000000 0 0 0 0") })
	if len(d) != 1 || d[0].ID != "evdev.'/dev/input/event17@usb-2341:8037'" || d[0].Buttons != 64 {
		t.Fatalf("%+v", d)
	}
}

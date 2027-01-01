package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Reading and changing a game controls file. Only three kinds of text are ever
// touched: one "device joyN" line, and the "mix" lines of functions in the key map
// (plus any line that already uses a Haul Commander button).

var (
	devLine = regexp.MustCompile("^(\\s*config_lines\\[\\d+\\]: \"device (joy\\d*) `)([^`]*)(`\".*)$")
	mixLine = regexp.MustCompile("^(\\s*config_lines\\[\\d+\\]: \"mix (\\S+) `)([^`]*)(`\".*)$")
)

type Controls struct {
	lines []string
	dev   map[string]int // "joy2" -> line
	mix   map[string]int // "horn" -> line
}

func parseControls(text string) (*Controls, error) {
	head := strings.TrimLeft(strings.TrimPrefix(text, "\ufeff"), " \t\r\n")
	if !strings.HasPrefix(head, "SiiNunit") {
		return nil, fmt.Errorf("this controls file is not in the plain-text form this program understands")
	}
	c := &Controls{lines: strings.SplitAfter(text, "\n"), dev: map[string]int{}, mix: map[string]int{}}
	for i, l := range c.lines {
		if m := devLine.FindStringSubmatch(trimEOL(l)); m != nil {
			c.dev[m[2]] = i
		} else if m := mixLine.FindStringSubmatch(trimEOL(l)); m != nil {
			c.mix[m[2]] = i
		}
	}
	if len(c.dev) == 0 || len(c.mix) < 20 {
		return nil, fmt.Errorf("this controls file looks incomplete; start the game once, open this profile, then quit")
	}
	return c, nil
}

func trimEOL(s string) string    { return strings.TrimRight(s, "\r\n") }
func eol(s string) string        { return s[len(trimEOL(s)):] }
func (c *Controls) text() string { return strings.Join(c.lines, "") }

func (c *Controls) get(re *regexp.Regexp, i int) string {
	return re.FindStringSubmatch(trimEOL(c.lines[i]))[3]
}
func (c *Controls) set(re *regexp.Regexp, i int, v string) {
	l := c.lines[i]
	m := re.FindStringSubmatch(trimEOL(l))
	c.lines[i] = m[1] + v + m[4] + eol(l)
}

func (c *Controls) device(slot string) string { return c.get(devLine, c.dev[slot]) }

// slots in the order they should be offered to a new controller. "joy" is left
// alone because that is where the game keeps the steering wheel.
var freeOrder = []string{"joy2", "joy3", "joy4", "joy5", "joy6", "joy7", "joy8"}

func (c *Controls) freeSlot() string {
	for _, s := range freeOrder {
		if _, ok := c.dev[s]; ok && strings.TrimSpace(c.device(s)) == "" {
			return s
		}
	}
	return ""
}

// An expression is a simple list when it is only "a | b | c".
func simpleTerms(e string) ([]string, bool) {
	if strings.TrimSpace(e) == "" {
		return nil, true
	}
	if strings.ContainsAny(e, "()&!,+*") || strings.Contains(e, "||") {
		return nil, false
	}
	t := strings.Split(e, "|")
	for i := range t {
		t[i] = strings.TrimSpace(t[i])
	}
	return t, true
}

type Result struct {
	Assigned int
	Missing  []Key    // functions this version of the game does not have
	Custom   []string // hand-written lines left alone that use one of our buttons
}

// assign puts every key of the model on the given slot.
func (c *Controls) assign(slot string, keys []Key) Result {
	var r Result
	ours := map[string]bool{}
	for _, k := range keys {
		ours[fmt.Sprintf("%s.b%d?0", slot, k.Button)] = true
	}
	// clear old uses of these buttons, so that no key does two things
	for name, i := range c.mix {
		e := c.get(mixLine, i)
		if !strings.Contains(e, slot+".b") {
			continue
		}
		t, ok := simpleTerms(e)
		if !ok {
			for o := range ours {
				if containsToken(e, o) {
					r.Custom = append(r.Custom, name)
					break
				}
			}
			continue
		}
		keep := t[:0]
		for _, x := range t {
			if !ours[x] {
				keep = append(keep, x)
			}
		}
		c.set(mixLine, i, strings.Join(keep, " | "))
	}
	for _, k := range keys {
		if k.Mix == "" {
			continue
		}
		i, ok := c.mix[k.Mix]
		if !ok {
			r.Missing = append(r.Missing, k)
			continue
		}
		b := fmt.Sprintf("%s.b%d?0", slot, k.Button)
		e := c.get(mixLine, i)
		t, simple := simpleTerms(e)
		if !simple {
			c.set(mixLine, i, "("+e+") | "+b)
			r.Assigned++
			continue
		}
		at := len(t) // the game lists its own "semantical" input last
		for at > 0 && strings.HasPrefix(t[at-1], "semantical.") {
			at--
		}
		t = append(t[:at:at], append([]string{b}, t[at:]...)...)
		c.set(mixLine, i, strings.Join(t, " | "))
		r.Assigned++
	}
	return r
}

func containsToken(e, tok string) bool {
	for i := 0; ; {
		j := strings.Index(e[i:], tok)
		if j < 0 {
			return false
		}
		j += i
		if j == 0 || !isWord(e[j-1]) {
			return true
		}
		i = j + 1
	}
}
func isWord(b byte) bool {
	return b == '_' || b == '.' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// ---------------------------------------------------------------- devices --

// USB ids an Arduino Pro Micro can show, depending on the board chosen at upload.
var usbIDs = [][2]string{{"2341", "8037"}, {"2341", "8036"}, {"2A03", "8037"}, {"2A03", "8036"}, {"1B4F", "9206"}, {"1B4F", "9204"}}

// The game writes a controller as   source.'text'
var devToken = regexp.MustCompile(`[A-Za-z0-9_]+\.'[^'\r\n` + "`" + `]*'`)

func isHaulCommander(id string) bool {
	u := strings.ToUpper(id)
	for _, v := range usbIDs {
		vid, pid := v[0], v[1]
		swap := func(h string) string { return h[2:] + h[:2] }
		if strings.Contains(u, "{"+pid+vid+"-") || strings.Contains(u, vid+":"+pid) ||
			strings.Contains(u, "0000"+swap(vid)+"0000"+swap(pid)+"0000") || strings.Contains(u, "VID_"+vid+"&PID_"+pid) {
			return true
		}
	}
	return false
}

// recorded returns every Haul Commander id the game itself has written in a file.
func recorded(text string) []string {
	var o []string
	for _, t := range devToken.FindAllString(text, -1) {
		if isHaulCommander(t) && !has(o, t) {
			o = append(o, t)
		}
	}
	return o
}

func has(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

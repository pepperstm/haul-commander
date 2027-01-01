// Haul Commander Setup: assigns the keys of a Haul Commander in
// Euro Truck Simulator 2 and American Truck Simulator.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const version = "1.0"
const backupMark = ".haulcommander-backup-"

var in = bufio.NewReader(os.Stdin)
var changed int // profiles written so far
var attachedBoxes = attached

type Game struct {
	Short, Folder, AppID string
	Exe                  []string
}

var games = []Game{
	{"Euro Truck Simulator 2", "Euro Truck Simulator 2", "227300", []string{"eurotrucks2"}},
	{"American Truck Simulator", "American Truck Simulator", "270880", []string{"amtrucks"}},
}

// Home is one place where a game keeps its files.
type Home struct {
	Game   Game
	Dir    string
	Native bool   // the Linux version of the game
	Note   string // shown when there is more than one
}

type Profile struct {
	Home  Home
	Name  string
	Path  string // the controls file
	Cloud bool
	Time  time.Time
}

type Device struct {
	ID      string
	Buttons int
}

func main() {
	openTerminalIfNeeded()
	fmt.Println("==============================================================")
	fmt.Println("  Haul Commander Setup " + version)
	fmt.Println("  Assigns your keys in Euro Truck Simulator 2 and")
	fmt.Println("  American Truck Simulator")
	fmt.Println("==============================================================")
	err := run()
	if err != nil {
		fmt.Println("\nSTOPPED: " + err.Error())
		if changed == 0 {
			fmt.Println("Nothing was changed.")
		}
	}
	fmt.Print("\nPress Enter to close.")
	in.ReadString('\n')
	if err != nil {
		os.Exit(1)
	}
}

func ask(q string, options []string) (int, error) {
	fmt.Println("\n" + q)
	for i, o := range options {
		fmt.Printf("  %d  %s\n", i+1, o)
	}
	for tries := 0; tries < 20; tries++ {
		fmt.Printf("Type a number from 1 to %d, then press Enter: ", len(options))
		s, err := in.ReadString('\n')
		if n, e := strconv.Atoi(strings.TrimSpace(s)); e == nil && n >= 1 && n <= len(options) {
			return n - 1, nil
		}
		if err != nil {
			break
		}
		fmt.Println("Sorry, that is not one of the choices.")
	}
	return 0, fmt.Errorf("no choice was made")
}

func run() error {
	// 1. always ask for the model first
	var names []string
	for _, m := range models {
		names = append(names, m.Name)
	}
	n, err := ask("Which Haul Commander are you using?", names)
	if err != nil {
		return err
	}
	model := models[n]

	// 2. the game
	n, err = ask("Which game do you want to set up?", []string{games[0].Short, games[1].Short})
	if err != nil {
		return err
	}
	game := games[n]
	homes := findHomes(game)
	if len(homes) == 0 {
		fmt.Printf("\nI could not find the %s folder.\n", game.Short)
		fmt.Println("It holds folders called profiles and steam_profiles, and is usually in Documents.")
		fmt.Print("Paste its full path, or just press Enter to stop: ")
		s, _ := in.ReadString('\n')
		s = strings.Trim(strings.TrimSpace(s), `"'`)
		if s == "" {
			return fmt.Errorf("the game folder was not found. Start the game once and create a profile, then try again")
		}
		homes = []Home{{Game: game, Dir: s, Native: guessNative(s)}}
	}

	// 3. the profile
	ps := findProfiles(homes)
	if len(ps) == 0 {
		return fmt.Errorf("no profile with saved controls was found in:\n  %s\nStart the game, open your profile, quit, then try again", homes[0].Dir)
	}
	pick := ps
	if len(ps) > 1 {
		var o []string
		for i, p := range ps {
			t := p.Name
			if p.Cloud {
				t += "  (Steam Cloud)"
			}
			if len(homes) > 1 {
				t += "  [" + p.Home.Note + "]"
			}
			t += "  last used " + p.Time.Format("2 Jan 2006")
			if i == 0 {
				t += "  <- most recent"
			}
			o = append(o, t)
		}
		n, err = ask("Which profile?", append(o, "All of them"))
		if err != nil {
			return err
		}
		if n < len(ps) {
			pick = ps[n : n+1]
		}
	} else {
		fmt.Printf("\nProfile: %s\n", ps[0].Name)
	}

	// 4. what to do
	n, err = ask("What would you like to do?", []string{
		"Assign the default keys (your other keys and wheel stay as they are)",
		"Put back the controls from before this program was first used"})
	if err != nil {
		return err
	}
	if running(game) {
		return fmt.Errorf("%s is running. Quit the game completely, then try again", game.Short)
	}
	if n == 1 {
		return restore(pick)
	}
	return assignAll(model, pick)
}

func assignAll(model Model, pick []Profile) error {
	type job struct {
		p    Profile
		c    *Controls
		old  string
		slot string
		res  Result
	}
	var jobs []job
	for _, p := range pick {
		b, err := os.ReadFile(p.Path)
		if err != nil {
			return err
		}
		c, err := parseControls(string(b))
		if err != nil {
			if len(pick) > 1 {
				fmt.Printf("\nSkipping %s: %v\n", p.Name, err)
				continue
			}
			return err
		}
		slot, id, err := chooseSlot(model, p, c)
		if err != nil {
			return err
		}
		c.set(devLine, c.dev[slot], id)
		j := job{p: p, c: c, old: string(b), slot: slot}
		j.res = c.assign(slot, model.Keys)
		jobs = append(jobs, j)
	}
	if len(jobs) == 0 {
		return fmt.Errorf("there was nothing to set up")
	}
	fmt.Println("\nReady to assign:")
	for _, j := range jobs {
		fmt.Printf("  %-28s %d controls, as controller \"%s\"\n", j.p.Name, j.res.Assigned, j.slot)
		if len(j.res.Missing) > 0 {
			fmt.Println("    This version of the game does not have a function for:")
			for _, k := range j.res.Missing {
				fmt.Printf("      %s (%s)\n", k.Name, k.Does)
			}
		}
		if len(j.res.Custom) > 0 {
			sort.Strings(j.res.Custom)
			fmt.Println("    Hand-written lines left alone: " + strings.Join(j.res.Custom, ", "))
		}
	}
	n, err := ask("Go ahead? A backup is made first.", []string{"Yes", "No, stop here"})
	if err != nil {
		return err
	}
	if n == 1 {
		return fmt.Errorf("you chose to stop")
	}
	for _, j := range jobs {
		bk := j.p.Path + backupMark + time.Now().Format("20060102-150405")
		if err := os.WriteFile(bk, []byte(j.old), 0o644); err != nil {
			return fmt.Errorf("the backup could not be written: %v", err)
		}
		if err := replaceFile(j.p.Path, j.c.text()); err != nil {
			return err
		}
		changed++
		fmt.Printf("\nDone: %s\n  Backup: %s\n", j.p.Name, bk)
	}
	fmt.Println("\nStart the game with the Haul Commander plugged in and try a few keys.")
	fmt.Println("If nothing responds, open Options > Controls, choose Arduino Micro as a")
	fmt.Println("controller, quit the game and run this program again.")
	fmt.Println("You can still change any key in Options > Keys & Buttons.")
	return nil
}

func replaceFile(path, text string) error {
	tmp := path + ".haulcommander-new"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return fmt.Errorf("could not write the controls file: %v", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("could not replace the controls file: %v", err)
	}
	return nil
}

// chooseSlot decides which of the game's controller slots the box uses, and the
// exact id to write there.
func chooseSlot(model Model, p Profile, c *Controls) (slot, id string, err error) {
	all := attachedBoxes(p.Home) // boxes the computer can see now, where that is possible
	var fit []Device
	for _, d := range all {
		if d.Buttons == model.Buttons {
			fit = append(fit, d)
		}
	}
	if len(fit) > 1 {
		return "", "", fmt.Errorf("two boxes of this model are connected. Unplug one and try again")
	}
	if len(fit) == 0 && len(all) > 0 {
		return "", "", fmt.Errorf("an Arduino is connected, but it has %d buttons and this model has %d.\nCheck that you picked the right model, and that the right program is on the Arduino", all[0].Buttons, model.Buttons)
	}
	var used []string // slots that already hold a Haul Commander
	for _, s := range append([]string{"joy"}, freeOrder...) {
		if _, ok := c.dev[s]; ok && isHaulCommander(c.device(s)) {
			used = append(used, s)
		}
	}
	if len(fit) == 1 {
		id = fit[0].ID
		for _, s := range used {
			if c.device(s) == id {
				return s, id, nil
			}
		}
		// A slot is ours to correct if its id belongs to no connected box, or if it
		// repeats another slot: the game gives two Arduinos the same id by mistake.
		seen := map[string]bool{}
		for _, s := range used {
			d := c.device(s)
			other := false
			for _, a := range all {
				other = other || a.ID == d
			}
			if seen[d] || (!other && len(used) == 1) {
				return s, id, nil
			}
			seen[d] = true
		}
		if s := c.freeSlot(); s != "" {
			return s, id, nil
		}
		return "", "", fmt.Errorf("all of the game's controller slots are in use. Clear one in Options > Controls")
	}
	// Nothing to go on but what the game has written itself.
	if len(used) == 1 {
		return used[0], c.device(used[0]), nil
	}
	if len(used) > 1 {
		var o []string
		for _, s := range used {
			o = append(o, "Controller slot \""+s+"\"")
		}
		n, e := ask("The game knows two Haul Commanders. Which slot is the one you are setting up?", o)
		if e != nil {
			return "", "", e
		}
		return used[n], c.device(used[n]), nil
	}
	rec := recordedIDs(p.Home)
	if len(rec) == 1 {
		if s := c.freeSlot(); s != "" {
			return s, rec[0], nil
		}
		return "", "", fmt.Errorf("all of the game's controller slots are in use. Clear one in Options > Controls")
	}
	return "", "", fmt.Errorf("the Haul Commander was not found.\n" +
		"  1. Plug it in and start the game.\n" +
		"  2. Open Options > Controls and choose Arduino Micro as an extra controller.\n" +
		"  3. Quit the game and run this program again")
}

func recordedIDs(h Home) []string {
	var o []string
	fs, _ := filepath.Glob(filepath.Join(globEscape(h.Dir), "*.sii"))
	for _, d := range []string{"profiles", "steam_profiles"} {
		m, _ := filepath.Glob(filepath.Join(globEscape(h.Dir), d, "*", "controls*.sii"))
		fs = append(fs, m...)
	}
	for _, f := range fs {
		if b, err := os.ReadFile(f); err == nil && len(b) < 4<<20 {
			for _, t := range recorded(string(b)) {
				if !has(o, t) {
					o = append(o, t)
				}
			}
		}
	}
	return o
}

func globEscape(s string) string {
	return strings.NewReplacer("[", "[[]", "*", "[*]", "?", "[?]").Replace(s)
}

func findProfiles(homes []Home) []Profile {
	var o []Profile
	for _, h := range homes {
		for _, d := range []string{"profiles", "steam_profiles"} {
			es, _ := os.ReadDir(filepath.Join(h.Dir, d))
			for _, e := range es {
				if !e.IsDir() {
					continue
				}
				names := []string{"controls.sii"}
				if h.Native {
					names = []string{"controls_linux.sii", "controls.sii"}
				}
				for _, f := range names {
					p := filepath.Join(h.Dir, d, e.Name(), f)
					if st, err := os.Stat(p); err == nil && !st.IsDir() {
						o = append(o, Profile{h, profileName(e.Name()), p, d == "steam_profiles", st.ModTime()})
						break
					}
				}
			}
		}
	}
	sort.SliceStable(o, func(i, j int) bool { return o[i].Time.After(o[j].Time) })
	return o
}

// Profile folders are named after the profile, written in hexadecimal.
func profileName(dir string) string {
	if b, err := hex.DecodeString(dir); err == nil && len(b) > 0 && utf8.Valid(b) {
		ok := true
		for _, r := range string(b) {
			ok = ok && r >= ' '
		}
		if ok {
			return string(b)
		}
	}
	return dir
}

func restore(pick []Profile) error {
	n := 0
	for _, p := range pick {
		bs, _ := filepath.Glob(globEscape(p.Path) + backupMark + "*")
		if len(bs) == 0 {
			fmt.Printf("\n%s: no backup found.\n", p.Name)
			continue
		}
		sort.Strings(bs)
		b, err := os.ReadFile(bs[0])
		if err != nil {
			return err
		}
		if now, err := os.ReadFile(p.Path); err == nil {
			os.WriteFile(p.Path+backupMark+time.Now().Format("20060102-150405"), now, 0o644)
		}
		if err := replaceFile(p.Path, string(b)); err != nil {
			return err
		}
		n++
		changed++
		fmt.Printf("\n%s: the controls from before the first setup are back.\n", p.Name)
	}
	if n == 0 {
		return fmt.Errorf("there was nothing to put back")
	}
	return nil
}

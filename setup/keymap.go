package main

// The default key map. Button numbers match the Arduino programs.
// "mix" is the game's own name for the function, as written in controls.sii.

type Key struct {
	Button int
	Name   string
	Mix    string // empty = left for the player
	Does   string
}

var panel = []Key{
	// left block, buttons 1-24, in reading order
	{1, "Spare L", "", "Free"},
	{2, "Mode", "tranpwrmode", "Transmission mode"},
	{3, "Retarder", "retarderauto", "Automatic retarder on/off"},
	{4, "Auto gearbox", "transemi", "Auto or sequential gearbox"},
	{5, "Nav", "dashmapzoom", "Navigation zoom mode"},
	{6, "Diag", "services", "Services"},
	{7, "Engine brake", "engbraketog", "Engine brake on/off"},
	{8, "Aux", "", "Free"},
	{9, "Menu", "menu", "Menu"},
	{10, "Map", "navmap", "World map"},
	{11, "Retarder +", "retarderup", "Retarder increase"},
	{12, "Engine brake +", "engbrakeup", "Engine brake increase"},
	{13, "Nav left", "advzoomout", "Route Advisor zoom out"},
	{14, "Nav right", "advzoomin", "Route Advisor zoom in"},
	{15, "Retarder -", "retarderdown", "Retarder decrease"},
	{16, "Engine brake -", "engbrakedwn", "Engine brake decrease"},
	{17, "Cruise set", "cruiectrl", "Cruise control on/off"},
	{18, "Cruise +", "cruiectrlinc", "Cruise speed increase"},
	{19, "Truck lift axle", "liftaxle", "Truck lift axle"},
	{20, "Trailer lift axle", "liftaxlet", "Trailer lift axle"},
	{21, "Adaptive cruise", "accmode", "Adaptive cruise mode"},
	{22, "Cruise -", "cruiectrldec", "Cruise speed decrease"},
	{23, "Hill hold", "parkingbrake", "Parking brake"},
	{24, "Trailer brake", "trailerbrake", "Trailer brake (hold)"},
	// right block, buttons 25-48
	{25, "Lane assist", "laneassist", "Lane keeping on/off"},
	{26, "Lane departure", "laneassmode", "Lane assist mode"},
	{27, "Info display", "display", "Dashboard display mode"},
	{28, "Spare R", "", "Free"},
	{29, "Diff lock", "diflock", "Differential lock"},
	{30, "Suspension reset", "suspreset", "Suspension reset"},
	{31, "Pages", "advoptions", "Route Advisor options"},
	{32, "Info cycle", "infotainment", "Infotainment display mode"},
	{33, "Front susp up", "frontsuspup", "Front suspension up"},
	{34, "Rear susp up", "rearsuspup", "Rear suspension up"},
	{35, "Window L up", "lwinclose", "Close left window"},
	{36, "Window R up", "rwinclose", "Close right window"},
	{37, "Front susp down", "frontsuspdwn", "Front suspension down"},
	{38, "Rear susp down", "rearsuspdwn", "Rear suspension down"},
	{39, "Window L down", "lwinopen", "Open left window"},
	{40, "Window R down", "rwinopen", "Open right window"},
	{41, "High beam", "hblight", "High beam"},
	{42, "Low beam", "light", "Light modes"},
	{43, "Coupling lock", "attach", "Attach or detach trailer"},
	{44, "Activate", "activate", "Activate"},
	{45, "Beacon", "beacon", "Beacon"},
	{46, "Wipers", "wipers", "Wipers"},
	{47, "Battery", "engineelect", "Engine electricity on/off"},
	{48, "Start/Stop", "engine", "Start or stop engine"},
	{49, "Hazard", "flasher4way", "Hazard warning"},
}

var hcasExtra = []Key{
	{50, "F1", "cam1", "Interior camera"},
	{51, "F2", "cam2", "Chase camera"},
	{52, "F3", "cam5", "Lean-out camera"},
	{53, "F4", "showmirrors", "On-screen mirrors"},
	{54, "F5", "radioprev", "Previous radio station"},
	{55, "F6", "radionext", "Next radio station"},
	{56, "F7", "adjuster", "Truck adjustment"},
	{57, "F8", "quicksave", "Quick save"},
	{58, "D-pad up", "lighthorn", "Flash headlights"},
	{59, "D-pad right", "rblinker", "Right indicator"},
	{60, "D-pad down", "horn", "Horn"},
	{61, "D-pad left", "lblinker", "Left indicator"},
	{62, "Dial press", "radio", "Audio player"},
	{63, "Dial clockwise", "radioup", "Volume up"},
	{64, "Dial anticlockwise", "radiodown", "Volume down"},
}

type Model struct {
	Name    string
	Buttons int
	Keys    []Key
}

var models = []Model{
	{"Haul Commander Mk 2   (wraps a Logitech G27 shifter, 49 buttons)", 49, panel},
	{"Haul Commander HCAS   (stands alone, with F keys, D-pad and dial, 64 buttons)", 64, append(append([]Key{}, panel...), hcasExtra...)},
}

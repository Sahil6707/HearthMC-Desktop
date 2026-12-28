package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	listID = 100 + iota
	newID
	saveID
	startID
	stopID
	folderID
	backupID
	tabWorld
	tabOptions
	tabLive
	nameID
	seedID
	modeID
	difficultyID
	terrainID
	playersID
	mobileID
	pvpID
	whitelistID
	keepID
	offlineID
	ramID
	viewID
	simID
	portID
	spawnID
	motdID
	hardcoreID
	structuresID
	flightID
	forceID
	addrID
	logID
	commandID
	sendID
	copyID
)

var ready, editing, fresh, dirty bool
var tab, headerID, noticeID int
var saved []Config
var selected Config
var choices = map[int][]string{}
var labels = map[int]string{}
var lastState, lastLog string

func field(id, page, x, y, width int, text string, opts ...string) {
	label(page, x, y, width, 21, -14, text, muted, white)
	labels[id] = text
	if len(opts) > 0 {
		control(id, "COMBOBOX", "", 0x210003, x, y+24, width, 210, 16, page)
		choices[id] = opts
		for _, s := range opts {
			addString(id, 0x143, s)
		}
	} else {
		control(id, "EDIT", "", 0x10080, x, y+24, width, 28, 16, page)
		msg(id, 0xc5, 64, 0)
	}
}
func check(id, page, x, y, w int, s string) { control(id, "BUTTON", s, 0x10003, x, y, w, 26, 15, page) }
func buildUI() {
	label(-1, 22, 11, 167, 38, -27, "Hearth", mint, dark)
	label(-1, 246, 20, 330, 25, -16, "Minecraft   /   Paper 1.21.11", white, dark)
	headerID = label(-1, 638, 19, 182, 28, -17, "Stopped", mint, dark)
	label(-1, 20, 79, 185, 22, -15, "SAVED SERVERS", muted, fog)
	button(newID, -1, 18, 110, 190, 36, "+  New server")
	control(listID, "LISTBOX", "", 0x210101, 18, 157, 190, 260, 16, -1)
	button(backupID, -1, 18, 432, 190, 36, "Back up server")
	button(folderID, -1, 18, 477, 190, 36, "Open storage")
	button(tabWorld, -1, 246, 78, 164, 35, "World settings")
	button(tabOptions, -1, 417, 78, 171, 35, "Advanced")
	button(tabLive, -1, 595, 78, 216, 35, "Connection && logs")
	field(nameID, 0, 246, 132, 267, "Server name")
	field(seedID, 0, 536, 132, 275, "Seed (blank for random)")
	field(modeID, 0, 246, 201, 267, "Game mode", "survival", "creative", "adventure", "spectator")
	field(difficultyID, 0, 536, 201, 275, "Difficulty", "peaceful", "easy", "normal", "hard")
	field(terrainID, 0, 246, 270, 267, "World type", "normal", "flat", "large_biomes", "amplified")
	field(playersID, 0, 536, 270, 275, "Player limit (1–100)")
	check(mobileID, 0, 246, 340, 280, "Mobile cross-play (Bedrock)")
	check(pvpID, 0, 536, 340, 270, "Player combat")
	check(whitelistID, 0, 246, 375, 280, "Allow listed players only")
	check(offlineID, 0, 536, 375, 270, "TLauncher / Offline Java")
	check(keepID, 0, 246, 410, 565, "Keep inventory on death (Overworld, Nether and End)")
	field(ramID, 1, 246, 132, 171, "Max RAM (2–12 GiB)")
	field(viewID, 1, 441, 132, 170, "View distance (3–24)")
	field(simID, 1, 636, 132, 175, "Simulation (3–view)")
	field(portID, 1, 246, 201, 267, "Java port (1024–65535)")
	field(spawnID, 1, 536, 201, 275, "Spawn protection (0–128)")
	field(motdID, 1, 246, 270, 565, "Server list message")
	check(hardcoreID, 1, 246, 340, 270, "Hardcore")
	check(structuresID, 1, 536, 340, 270, "Generate structures")
	check(flightID, 1, 246, 375, 270, "Allow flight")
	check(forceID, 1, 536, 375, 270, "Force game mode on join")
	label(1, 246, 412, 565, 38, 14, "For a 16 GB laptop, start with 3 GiB, view 6 and simulation 4.", muted, white)
	label(2, 246, 127, 370, 21, -14, "Join addresses  /  same private network", muted, white)
	control(addrID, "EDIT", "", 0x210844, 246, 151, 438, 64, 15, 2)
	button(copyID, 2, 696, 152, 115, 36, "Copy LAN")
	control(logID, "EDIT", "", 0x3108c4, 246, 227, 565, 168, 14, 2)
	control(commandID, "EDIT", "", 0x10080, 246, 405, 450, 30, 16, 2)
	button(sendID, 2, 705, 404, 106, 32, "Send")
	noticeID = label(-1, 246, 452, 565, 36, 14, "", accent, white)
	button(saveID, -1, 246, 493, 151, 39, "Save settings")
	button(stopID, -1, 405, 493, 158, 39, "Stop safely")
	button(startID, -1, 572, 493, 239, 39, "Start server")
	last, _ := os.ReadFile(filepath.Join(root, "last.txt"))
	reload(string(last))
	if len(saved) > 0 {
		index := int(int32(msg(listID, 0x188, 0, 0)))
		if index < 0 {
			index = 0
		}
		loadProfile(saved[index], false)
	} else {
		newProfile()
	}
	refresh()
}
func reload(name string) {
	saved = profiles()
	msg(listID, 0x184, 0, 0)
	for _, c := range saved {
		addString(listID, 0x180, c.Name)
	}
	selectName(name)
}
func selectName(name string) {
	msg(listID, 0x186, 0xffffffff, 0)
	for i, c := range saved {
		if c.Name == name {
			msg(listID, 0x186, uintptr(i), 0)
			return
		}
	}
}
func newProfile() {
	name := "My Server"
	for i := 2; exists(dirFor(light(name))); i++ {
		name = fmt.Sprintf("My Server %d", i)
	}
	loadProfile(light(name), true)
}
func show(n int) {
	tab = n
	for id, p := range panels {
		if p >= 0 && p != tab {
			call("ShowWindow", controls[id], 0)
		}
	}
	for id, p := range panels {
		if p < 0 || p == tab {
			call("ShowWindow", controls[id], 5)
		}
	}
	for i := tabWorld; i <= tabLive; i++ {
		style := uintptr(0)
		if i == tabWorld+tab {
			style = 1
		}
		msg(i, 0xf4, style, 1)
	}
	if tab == 2 {
		addresses()
	}
}
func loadProfile(c Config, isNew bool) {
	editing = true
	defer func() { editing = false }()
	selected = c
	fresh = isNew
	if fresh {
		selectName("")
	} else {
		selectName(c.Name)
	}
	for id, s := range map[int]string{nameID: c.Name, seedID: c.Seed, motdID: c.Motd} {
		set(id, s)
	}
	for id, n := range map[int]int{playersID: c.Players, ramID: c.Ram, viewID: c.View, simID: c.Sim, portID: c.Port, spawnID: c.Spawn} {
		set(id, strconv.Itoa(n))
	}
	for id, v := range map[int]string{modeID: c.Mode, difficultyID: c.Difficulty, terrainID: c.Terrain} {
		for i, s := range choices[id] {
			if v == s {
				msg(id, 0x14e, uintptr(i), 0)
			}
		}
	}
	for id, b := range map[int]bool{mobileID: c.Mobile, whitelistID: c.Whitelist, pvpID: c.Pvp, offlineID: c.Offline, keepID: c.KeepInventory, hardcoreID: c.Hardcore, structuresID: c.Structures, flightID: c.Flight, forceID: c.Force} {
		v := uintptr(0)
		if b {
			v = 1
		}
		msg(id, 0xf1, v, 0)
	}
	dirty = false
	show(0)
	buttonsState("Stopped")
	set(noticeID, "Choose your settings, then click Start server. Your profile saves automatically.")
	set(logID, "Server activity will appear here.")
	set(commandID, "")
}
func readProfile() (Config, error) {
	c := selected
	c.Name = strings.TrimSpace(value(nameID))
	c.Seed = value(seedID)
	c.Motd = value(motdID)
	for id, dest := range map[int]*string{modeID: &c.Mode, difficultyID: &c.Difficulty, terrainID: &c.Terrain} {
		i := int(int32(msg(id, 0x147, 0, 0)))
		if i < 0 || i >= len(choices[id]) {
			return c, fmt.Errorf("choose %s", labels[id])
		}
		*dest = choices[id][i]
	}
	for _, f := range []struct {
		id     int
		p      *int
		lo, hi int
	}{{playersID, &c.Players, 1, 100}, {ramID, &c.Ram, 2, 12}, {viewID, &c.View, 3, 24}, {simID, &c.Sim, 3, 24}, {portID, &c.Port, 1024, 65535}, {spawnID, &c.Spawn, 0, 128}} {
		n, e := strconv.Atoi(strings.TrimSpace(value(f.id)))
		if e != nil || n < f.lo || n > f.hi {
			show(panels[f.id])
			return c, fmt.Errorf("check %s", labels[f.id])
		}
		*f.p = n
	}
	for id, p := range map[int]*bool{mobileID: &c.Mobile, whitelistID: &c.Whitelist, pvpID: &c.Pvp, offlineID: &c.Offline, keepID: &c.KeepInventory, hardcoreID: &c.Hardcore, structuresID: &c.Structures, flightID: &c.Flight, forceID: &c.Force} {
		*p = msg(id, 0xf0, 0, 0) == 1
	}
	if c.Sim > c.View {
		show(1)
		return c, fmt.Errorf("simulation must be at most the view distance")
	}
	if !c.valid() {
		return c, fmt.Errorf("use 1–32 letters, digits, spaces, _ or - for the name, starting with a letter or number. Use plain English characters for the seed and message")
	}
	return c, nil
}
func addresses() {
	port := value(portID)
	var rows []string
	for _, ip := range lanIPs() {
		rows = append(rows, "Java   "+ip+":"+port)
		if msg(mobileID, 0xf0, 0, 0) == 1 {
			rows = append(rows, "Bedrock   "+ip+"   port 19132")
		}
	}
	if len(rows) == 0 {
		rows = append(rows, "No private LAN address detected.")
	}
	set(addrID, strings.Join(rows, "\r\n")+"\r\nThis PC   localhost:"+port)
	enable(copyID, len(lanIPs()) > 0)
}
func buttonsState(s string) {
	idle := s == "Stopped"
	running := s == "Online" || s == "Starting"
	for id, page := range panels {
		if page == 0 || page == 1 {
			enable(id, idle)
		}
	}
	for _, id := range []int{newID, listID, saveID, startID} {
		enable(id, idle)
	}
	enable(backupID, idle && !fresh)
	enable(nameID, idle && fresh)
	locked := !fresh && exists(filepath.Join(dirFor(selected), "world", "level.dat"))
	for _, id := range []int{terrainID, seedID, structuresID} {
		enable(id, idle && !locked)
	}
	for _, id := range []int{stopID, commandID, sendID} {
		enable(id, running)
	}
}
func refresh() {
	mu.Lock()
	s := state
	info := result
	logs := strings.Join(lines, "\r\n")
	mu.Unlock()
	if lastState != s {
		lastState = s
		set(headerID, s)
		buttonsState(s)
		switch s {
		case "Online":
			set(noticeID, "Server online. Share the LAN address with friends on your private network.")
		case "Starting":
			set(noticeID, "Starting Paper. Wait for Online before joining.")
		case "Preparing":
			set(noticeID, "Saved. Checking Java and server files. First setup may take several minutes.")
		case "Stopping":
			set(noticeID, "Saving the world. Keep Hearth open.")
		case "Backing up":
			set(noticeID, "Creating a backup in storage…")
		case "Stopped":
			if info != "" {
				set(noticeID, info)
			}
			call("KillTimer", win, 1)
		}
	}
	if lastLog != logs {
		lastLog = logs
		set(logID, logs)
		msg(logID, 0xb1, 0xffffffff, 0xffffffff)
		msg(logID, 0x115, 7, 0)
	}
}
func watch() {
	lastState = ""
	lastLog = ""
	call("SetTimer", win, 1, 800, 0)
	refresh()
}
func discard() bool {
	return !dirty || dialog(win, "Unsaved changes", "Discard the changes you have not saved?", 0x124) == 6
}
func canClose() bool {
	if status() != "Stopped" {
		dialog(win, "Hearth", "Stop the server safely and wait for the current task to finish before closing.", 64)
		return false
	}
	return discard()
}
func saveProfile() error {
	c, e := readProfile()
	if e != nil {
		return e
	}
	if !fresh && selected.Offline != c.Offline && exists(filepath.Join(dirFor(c), "world", "level.dat")) {
		if dialog(win, "Change player identities?", "Changing Java verification can give players different IDs. Inventory, progress and permissions may appear missing. Back up first. Offline names can be impersonated.\n\nSave this change?", 0x134) != 6 {
			return fmt.Errorf("account mode unchanged. Use Back up server to save a copy first")
		}
	}
	if e = submit(Request{Action: "save", Config: c, New: fresh}); e != nil {
		return e
	}
	selected = c
	fresh = false
	dirty = false
	reload(c.Name)
	buttonsState("Stopped")
	if e = write(filepath.Join(root, "last.txt"), []byte(c.Name)); e != nil {
		return e
	}
	set(noticeID, "Saved locally. Select this server next time to reopen it.")
	return nil
}
func action(id, code int) {
	if editing {
		return
	}
	if id >= nameID && id <= forceID {
		if code == 0x300 || code == 1 || code == 0 && (id >= mobileID && id <= offlineID || id >= hardcoreID) {
			dirty = true
			set(noticeID, "Unsaved changes. Click Save settings or Start server.")
		}
		return
	}
	if id == listID && code == 1 {
		i := int(int32(msg(listID, 0x188, 0, 0)))
		if i >= 0 && i < len(saved) {
			if !discard() {
				if fresh {
					selectName("")
				} else {
					selectName(selected.Name)
				}
				return
			}
			loadProfile(saved[i], false)
		}
		return
	}
	if code != 0 {
		return
	}
	var e error
	switch id {
	case tabWorld, tabOptions, tabLive:
		show(id - tabWorld)
	case newID:
		if discard() {
			newProfile()
		}
	case folderID:
		e = submit(Request{Action: "folder"})
	case saveID:
		e = saveProfile()
	case startID:
		if e = saveProfile(); e != nil {
			break
		}
		if e = readyCheck(selected); e != nil {
			break
		}
		if selected.Offline && dialog(win, "Offline Java", "Anyone with access can impersonate players or operators. Use only on an isolated trusted LAN. Continue?", 0x134) != 6 {
			return
		}
		if !exists(filepath.Join(dirFor(selected), "eula.txt")) || !accepted(selected) {
			if dialog(win, "Minecraft EULA", "Read https://www.minecraft.net/eula before continuing.\n\nDo you agree to the Minecraft EULA for this server?", 0x124) != 6 {
				return
			}
		}
		e = submit(Request{Action: "start", Config: selected, Eula: true, Acknowledge: true})
		if e == nil {
			show(2)
			watch()
		}
	case stopID:
		e = submit(Request{Action: "stop"})
		refresh()
	case backupID:
		e = submit(Request{Action: "backup", Config: selected})
		if e == nil {
			watch()
		}
	case sendID:
		e = submit(Request{Action: "command", Command: value(commandID)})
		if e == nil {
			set(commandID, "")
		}
		refresh()
	case copyID:
		s := strings.Split(value(addrID), "\r\nThis PC")[0]
		msg(addrID, 0xb1, 0, uintptr(len(s)))
		msg(addrID, 0x301, 0, 0)
		set(noticeID, "LAN details copied. These addresses work on the same network.")
	}
	if e != nil {
		dialog(win, "Hearth", e.Error(), 48)
	}
}
func accepted(c Config) bool {
	b, e := os.ReadFile(filepath.Join(dirFor(c), "eula.txt"))
	if e != nil {
		return false
	}
	for _, s := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(s) == "eula=true" {
			return true
		}
	}
	return false
}

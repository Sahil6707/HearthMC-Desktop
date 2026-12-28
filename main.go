package main

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"strings"
	"sync"
	"time"
)

type Config struct {
	KeepInventory                                                        bool
	Name, Seed, Mode, Difficulty, Terrain, Motd                          string
	Ram, Players, View, Sim, Port, Spawn                                 int
	Mobile, Offline, Whitelist, Pvp, Hardcore, Structures, Flight, Force bool
}

var root, active string
var state = "Stopped"
var mu sync.Mutex
var console io.WriteCloser
var lines = []string{}
var result string

func exists(p string) bool { _, e := os.Stat(p); return e == nil }
func say(s string)         { mu.Lock(); defer mu.Unlock(); logline(s) }
func logline(s string) {
	if len(s) > 1024 {
		s = strings.Clone(s[:1024]) + "..."
	}
	s = strings.Map(func(r rune) rune {
		if r < 32 || r >= 127 && r <= 159 {
			return -1
		}
		return r
	}, s)
	fmt.Println(s)
	lines = append(lines, s)
	if len(lines) > 100 {
		lines = lines[1:]
	}
}
func (c Config) valid() bool {
	return regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9 _-]{0,31}$").MatchString(c.Name) && strings.TrimSpace(c.Name) == c.Name &&
		regexp.MustCompile("^(survival|creative|adventure|spectator)$").MatchString(c.Mode) && regexp.MustCompile("^(easy|normal|hard|peaceful)$").MatchString(c.Difficulty) && regexp.MustCompile("^(normal|flat|amplified|large_biomes)$").MatchString(c.Terrain) &&
		regexp.MustCompile("^[ -~]{0,64}$").MatchString(c.Motd) && regexp.MustCompile("^[ -~]{0,64}$").MatchString(c.Seed) &&
		c.Ram >= 2 && c.Ram <= 12 && c.Players >= 1 && c.Players <= 100 && c.View >= 3 && c.View <= 24 && c.Sim >= 3 && c.Sim <= c.View && c.Port >= 1024 && c.Port <= 65535 && c.Spawn >= 0 && c.Spawn <= 128
}
func esc(s string) string { return strings.ReplaceAll(s, "\\", "\\\\") }
func (c Config) properties() string {
	return fmt.Sprintf(`level-name=world
level-seed=%s
level-type=minecraft:%s
gamemode=%s
difficulty=%s
motd=%s
max-players=%d
view-distance=%d
simulation-distance=%d
server-port=%d
spawn-protection=%d
online-mode=%t
enforce-secure-profile=false
white-list=%t
enforce-whitelist=%t
pvp=%t
hardcore=%t
generate-structures=%t
allow-flight=%t
force-gamemode=%t
enable-rcon=false
enable-query=false
`, esc(c.Seed), c.Terrain, c.Mode, c.Difficulty, esc(c.Motd), c.Players, c.View, c.Sim, c.Port, c.Spawn, !c.Offline, c.Whitelist, c.Whitelist, c.Pvp, c.Hardcore, c.Structures, c.Flight, c.Force)
}
func dirFor(c Config) string { return filepath.Join(root, "world-"+strings.ToLower(c.Name)) }
func write(p string, b []byte) error {
	if e := os.WriteFile(p+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(p+".tmp", p)
}
func profiles() []Config {
	out := []Config{}
	paths, _ := filepath.Glob(filepath.Join(root, "world-*", "profile.json"))
	for _, p := range paths {
		var c Config
		b, e := os.ReadFile(p)
		if e == nil && json.Unmarshal(b, &c) == nil && c.valid() {
			out = append(out, c)
		}
	}
	return out
}
func backup(dir string) error {
	p := dir + time.Now().Format("-20060102-150405.000.zip")
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	z := zip.NewWriter(f)
	for _, n := range []string{"profile.json", "world", "world_nether", "world_the_end", "whitelist.json", "ops.json", "banned-players.json", "banned-ips.json"} {
		src := filepath.Join(dir, n)
		if !exists(src) {
			continue
		}
		e = filepath.Walk(src, func(path string, i os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !i.Mode().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			w, err := z.Create(filepath.ToSlash(rel))
			if err != nil {
				return err
			}
			r, err := os.Open(path)
			if err != nil {
				return err
			}
			defer r.Close()
			_, err = io.Copy(w, r)
			return err
		})
		if e != nil {
			break
		}
	}
	ze := z.Close()
	fe := f.Close()
	for _, err := range []error{e, ze, fe} {
		if err != nil {
			os.Remove(p)
			return err
		}
	}
	say("Saved " + p)
	return nil
}

var serverCommand = exec.Command
var readyCheck = preflight
var prepareServer = func(c Config) (string, error) {
	dir := dirFor(c)
	j, e := java()
	if e != nil {
		return "", e
	}
	if e = install(dir, c); e != nil {
		return "", e
	}
	return j, nil
}

// Paper stores game rules per dimension. Wait for Paper to finish loading
// before sending the commands. Explicit false also reverses a previous true.
func applyInventory(w io.Writer, on bool) error {
	for _, dim := range []string{"overworld", "the_nether", "the_end"} {
		if _, err := fmt.Fprintf(w, "minecraft:execute in minecraft:%s run minecraft:gamerule minecraft:keep_inventory %t\n", dim, on); err != nil {
			return err
		}
	}
	return nil
}
func run(c Config) error {
	dir := dirFor(c)
	j, e := prepareServer(c)
	if e != nil {
		return e
	}

	if e = write(filepath.Join(dir, "server.properties"), []byte(c.properties())); e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "eula.txt"), []byte("eula=true\n")); e != nil {
		return e
	}
	cmd := serverCommand(j, "-Xms512M", fmt.Sprintf("-Xmx%dG", c.Ram), "-XX:+UseG1GC", "-XX:ActiveProcessorCount=3", "-Djava.awt.headless=true", "-jar", "paper.jar", "--nogui")
	cmd.Dir = dir
	hideChild(cmd)
	in, e := cmd.StdinPipe()
	if e != nil {
		return e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	cmd.Stderr = cmd.Stdout
	if e = readyCheck(c); e != nil {
		return e
	}
	if e = cmd.Start(); e != nil {
		return e
	}
	mu.Lock()
	console = in
	state = "Starting"
	mu.Unlock()
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 65536), 4<<20)
	for sc.Scan() {
		s := sc.Text()
		mu.Lock()
		logline(s)
		if state == "Starting" && strings.Contains(s, "Done (") && strings.Contains(s, "For help") {
			state = "Online"
			if err := applyInventory(in, c.KeepInventory); err != nil {
				logline("Keep Inventory command failed: " + err.Error())
			} else {
				logline(fmt.Sprintf("Keep Inventory = %t requested for Overworld, Nether and End. Check the responses below.", c.KeepInventory))
			}
		}
		mu.Unlock()
	}
	if sc.Err() != nil {
		io.Copy(io.Discard, out)
	}
	return cmd.Wait()
}
func start(c Config, action string) {
	var e error
	if action == "backup" {
		e = backup(dirFor(c))
	} else {
		e = run(c)
	}
	mu.Lock()
	defer mu.Unlock()
	if e != nil {
		result = "Error: " + e.Error()
		logline(result)
	}
	if e == nil {
		result = "Server stopped. Settings saved."
		if action == "backup" {
			result = "Backup saved in your Hearth folder."
		}
	}
	logline("Stopped.")
	state = "Stopped"
	active = ""
	console = nil
}

type Request struct {
	Action, Command        string
	Eula, Acknowledge, New bool
	Config                 Config
}

func handle(q Request) error {
	c := q.Config
	if q.Action == "folder" {
		return exec.Command("explorer.exe", root).Start()
	}

	if q.Action == "stop" || q.Action == "command" {
		if console == nil || state == "Stopping" {
			return fmt.Errorf("server not ready")
		}
		s := strings.TrimPrefix(strings.TrimSpace(q.Command), "/")
		if q.Action == "stop" {
			s = "stop"
		}
		if s == "" || strings.ContainsAny(s, "\r\n") {
			return fmt.Errorf("enter one command")
		}
		_, e := fmt.Fprintln(console, s)
		if e == nil && s == "stop" {
			state = "Stopping"
		}
		return e
	}
	if state != "Stopped" {
		return fmt.Errorf("stop the current world first")
	}
	if !c.valid() {
		return fmt.Errorf("check settings, use a simple world name and simulation distance ≤ view distance")
	}
	d := dirFor(c)
	p := filepath.Join(d, "profile.json")
	if q.Action == "backup" && exists(p) {
		result = ""
		state = "Backing up"
		active = c.Name
		go start(c, q.Action)
		return nil
	}
	if q.Action != "save" && q.Action != "start" {
		return fmt.Errorf("unknown action")
	}
	if q.Action == "start" && (!q.Eula || c.Offline && !q.Acknowledge) {
		return fmt.Errorf("review the EULA and offline warning")
	}
	if q.Action == "start" {
		if e := readyCheck(c); e != nil {
			return e
		}
	}
	if q.New && exists(d) {
		return fmt.Errorf("choose a different name, this world exists")
	}
	if !q.New && !exists(p) {
		return fmt.Errorf("select a saved profile")
	}
	if exists(filepath.Join(d, "world", "level.dat")) {
		var old Config
		b, e := os.ReadFile(p)
		if e != nil || json.Unmarshal(b, &old) != nil || old.Seed != c.Seed || old.Terrain != c.Terrain || old.Structures != c.Structures {
			return fmt.Errorf("seed, terrain and structures are fixed after generation")
		}
	}
	if e := os.MkdirAll(d, 0700); e != nil {
		return e
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	if e := write(p, b); e != nil {
		return e
	}
	if q.Action == "start" {
		active = c.Name
		result = ""
		state = "Preparing"
		lines = []string{"Checking server files …"}
		go start(c, q.Action)
	}
	return nil
}
func main() {
	base, e := os.UserConfigDir()
	if e != nil {
		startupError(e)
		return
	}
	root = filepath.Join(base, "HearthMC")
	if e = os.MkdirAll(root, 0700); e != nil {
		startupError(e)
		return
	}
	unlock, e := lockManager()
	if e != nil {
		startupError(e)
		return
	}
	defer unlock()
	desktop()
}

package main

import (
	"archive/zip"
	"bufio"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page string

type Config struct {
	Name, Seed, Mode, Difficulty, Terrain, Motd                          string
	Ram, Players, View, Sim, Port, Spawn                                 int
	Mobile, Offline, Whitelist, Pvp, Hardcore, Structures, Flight, Force bool
}

var root, active string
var state = "Stopped"
var mu sync.Mutex
var console io.WriteCloser
var lines = []string{}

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
func run(c Config) error {
	dir := dirFor(c)
	j, e := java()
	if e != nil {
		return e
	}
	if e = install(dir, c); e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "server.properties"), []byte(c.properties())); e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "eula.txt"), []byte("eula=true\n")); e != nil {
		return e
	}
	cmd := exec.Command(j, "-Xms512M", fmt.Sprintf("-Xmx%dG", c.Ram), "-XX:+UseG1GC", "-XX:ActiveProcessorCount=3", "-Djava.awt.headless=true", "-jar", "paper.jar", "--nogui")
	cmd.Dir = dir
	in, e := cmd.StdinPipe()
	if e != nil {
		return e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	cmd.Stderr = cmd.Stdout
	if e = preflight(c); e != nil {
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
		logline("Error: " + e.Error())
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
	if q.Action == "quit" && state == "Stopped" {
		go func() { time.Sleep(time.Second); os.Exit(0) }()
		return nil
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
		if e := preflight(c); e != nil {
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
		if e != nil || json.Unmarshal(b, &old) != nil || old.Seed != c.Seed || old.Terrain != c.Terrain || old.Structures != c.Structures || old.Offline != c.Offline {
			return fmt.Errorf("seed, terrain, structures and account mode are fixed after generation")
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
		state = "Preparing"
		lines = []string{"Checking server files …"}
		go start(c, q.Action)
	}
	return nil
}
func main() {
	base, e := os.UserConfigDir()
	if e != nil {
		panic(e)
	}
	root = filepath.Join(base, "HearthMC")
	if e = os.MkdirAll(root, 0700); e != nil {
		panic(e)
	}
	unlock, err := lockManager()
	if err != nil {
		fmt.Println(err)
		bufio.NewScanner(os.Stdin).Scan()
		return
	}
	defer unlock()
	if !menu(os.Stdin, os.Stdout) {
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:43859")
	url := "http://127.0.0.1:43859/"
	if e != nil {
		fmt.Println("Hearth may already be running.", url)
		return
	}
	token := rand.Text()
	ips := lanIPs()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; object-src 'none'; base-uri 'none'")
		if r.Host != l.Addr().String() {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.URL.Path == "/" && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, strings.ReplaceAll(page, "__TOKEN__", token))
			return
		}
		if r.Method != "POST" || r.Header.Get("X-Hearth") != token || r.Header.Get("Origin") != strings.TrimSuffix(url, "/") {
			http.Error(w, "Forbidden", 403)
			return
		}
		var q Request
		if json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&q) != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
		mu.Lock()
		if q.Action != "status" && q.Action != "poll" {
			if err := handle(q); err != nil {
				mu.Unlock()
				http.Error(w, err.Error(), 400)
				return
			}
		}
		snapshot := map[string]any{"state": state, "active": active, "logs": append([]string{}, lines...), "ips": ips}
		if q.Action != "poll" {
			snapshot["profiles"] = profiles()
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(snapshot)
	})
	fmt.Println("Optional dashboard: open this URL manually. Keep this window open.", url)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	fmt.Println(server.Serve(l))
}

package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResources(t *testing.T) {
	c := light("Test")
	if !c.valid() || c.Ram != 3 || c.View != 6 || c.Sim != 4 || c.Players != 4 {
		t.Fatal("light defaults")
	}
	for _, tc := range []struct {
		battery bool
		free    uint64
		ok      bool
	}{{true, 16 << 30, false}, {false, (5 << 30) - 1, false}, {false, 5 << 30, true}, {false, 8 << 30, true}} {
		if (resources(c, tc.battery, tc.free) == nil) != tc.ok {
			t.Errorf("unexpected check %+v", tc)
		}
	}
}
func TestMenuNoLaunch(t *testing.T) {
	root = t.TempDir()
	var out bytes.Buffer
	if menu(strings.NewReader("n\nPeaks\ne\n12345\ncreative\neasy\nflat\n3\n5\n7\n4\n25566\ny\ny\nn\nn\ns\n\nq\n"), &out) {
		t.Fatal("opened dashboard")
	}
	p := profiles()
	if len(p) != 1 || p[0].Seed != "12345" || p[0].Mode != "creative" || p[0].Port != 25566 || !p[0].Whitelist || p[0].Pvp {
		t.Fatal(p, out.String())
	}
	entries, e := os.ReadDir(dirFor(p[0]))
	if e != nil || len(entries) != 1 || entries[0].Name() != "profile.json" || state != "Stopped" {
		t.Fatal("unexpected startup effects")
	}
	if menu(strings.NewReader("1\nb\n\nq\n"), io.Discard) {
		t.Fatal("opened dashboard")
	}
	z, _ := filepath.Glob(filepath.Join(root, "*.zip"))
	if len(z) != 1 {
		t.Fatal("backup failed")
	}
	if !menu(strings.NewReader("w\n"), io.Discard) {
		t.Fatal("manual dashboard unavailable")
	}
}
func TestTerminalStop(t *testing.T) {
	r, w := io.Pipe()
	console = w
	state = "Online"
	result := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(r)
		var commands []string
		for sc.Scan() {
			commands = append(commands, sc.Text())
			if sc.Text() == "stop" {
				break
			}
		}
		mu.Lock()
		console = nil
		state = "Stopped"
		mu.Unlock()
		result <- strings.Join(commands, ",")
	}()
	defer r.Close()
	defer w.Close()
	term := terminal{bufio.NewScanner(strings.NewReader("list\n\ntps\nstop\n")), io.Discard}
	done := make(chan struct{})
	go func() { term.monitor(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("failed to stop")
	}
	if s := <-result; s != "list,tps,stop" {
		t.Fatal(s)
	}
}
func TestLogSize(t *testing.T) {
	lines = nil
	logline(strings.Repeat("a", 10000))
	if len(lines[0]) > 1030 {
		t.Fatal("oversize log")
	}
	for i := 0; i < 110; i++ {
		logline("ok")
	}
	if len(lines) > 100 {
		t.Fatal("unbounded logs")
	}
}

package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfile(t *testing.T) {
	root = t.TempDir()
	c := Config{Name: "Hill", Mode: "survival", Difficulty: "normal", Terrain: "normal", Ram: 4, Players: 8, View: 8, Sim: 5, Port: 25565, Mobile: true}
	q := Request{Action: "save", New: true, Config: c}
	if handle(q) != nil || len(profiles()) != 1 || profiles()[0] != c {
		t.Fatal("profile save")
	}
	if handle(q) == nil {
		t.Fatal("duplicate")
	}
	q.New = false
	q.Action = "start"
	if handle(q) == nil {
		t.Fatal("EULA")
	}
	q.Config.Offline = true
	q.Eula = true
	if handle(q) == nil {
		t.Fatal("offline risk")
	}
	if !strings.Contains(q.Config.properties(), "online-mode=false") || !strings.Contains(c.properties(), "online-mode=true") {
		t.Fatal("account mode")
	}
	q.Config.Name = "../evil"
	if q.Config.valid() {
		t.Fatal("path traversal")
	}
	d := dirFor(c)
	os.Mkdir(filepath.Join(d, "world"), 0700)
	os.WriteFile(filepath.Join(d, "world", "level.dat"), []byte("fixture"), 0600)
	q.Config = c
	q.Action = "save"
	q.Config.Seed = "new"
	if handle(q) == nil {
		t.Fatal("generation lock")
	}
	if e := backup(d); e != nil {
		t.Fatal(e)
	}
	paths, _ := filepath.Glob(root + "/*.zip")
	z, e := zip.OpenReader(paths[0])
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 2 {
		t.Fatal("missing backup files")
	}
}
func TestArtifacts(t *testing.T) {
	if os.Getenv("CHECK_JARS") == "" {
		t.Skip()
	}
	d := t.TempDir()
	os.Mkdir(filepath.Join(d, "plugins"), 0700)
	for _, line := range strings.Split(strings.TrimSpace(assets), "\n") {
		n := strings.Fields(line)[0]
		p := filepath.Join(d, "plugins", n+".jar")
		if n == "paper" {
			p = filepath.Join(d, "paper.jar")
		}
		if e := os.Symlink("/tmp/"+n+".jar", p); e != nil {
			t.Fatal(e)
		}
	}
	if e := install(d, Config{Mobile: true}); e != nil {
		t.Fatal(e)
	}
}

func TestInventory(t *testing.T) {
	for _, s := range []string{"true", "false"} {
		var got strings.Builder
		if err := applyInventory(&got, s == "true"); err != nil {
			t.Fatal(err)
		}
		commands := strings.Split(strings.TrimSpace(got.String()), "\n")
		if len(commands) != 3 {
			t.Fatal(commands)
		}
		for i, dim := range []string{"minecraft:overworld", "minecraft:the_nether", "minecraft:the_end"} {
			if commands[i] != "minecraft:execute in "+dim+" run minecraft:gamerule minecraft:keep_inventory "+s {
				t.Fatal(commands[i])
			}
		}
	}
}
func TestChangeExistingWorld(t *testing.T) {
	root = t.TempDir()
	c := light("Home")
	if e := handle(Request{Action: "save", New: true, Config: c}); e != nil {
		t.Fatal(e)
	}
	d := filepath.Join(dirFor(c), "world")
	os.MkdirAll(d, 0700)
	os.WriteFile(filepath.Join(d, "level.dat"), []byte("fixture"), 0600)
	c.KeepInventory = true
	c.Offline = true
	if e := handle(Request{Action: "save", Config: c}); e != nil {
		t.Fatal(e)
	}
	if profiles()[0] != c || !strings.Contains(c.properties(), "online-mode=false") {
		t.Fatal("settings missing")
	}
	b, _ := os.ReadFile(filepath.Join(d, "level.dat"))
	if string(b) != "fixture" {
		t.Fatal("modified world")
	}
}

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsAPIs(t *testing.T) {
	root = t.TempDir()
	_, avail, e := windowsStatus()
	if e != nil || avail == 0 {
		t.Fatalf("memory %d, error %v", avail, e)
	}
	release, e := lockManager()
	if e != nil {
		t.Fatal(e)
	}
	if extra, e := lockManager(); e == nil {
		extra()
		t.Fatal("duplicate instance")
	}
	release()
	again, e := lockManager()
	if e != nil {
		t.Fatal(e)
	}
	again()
}

// Exercise the release binary with an isolated profile. Never launch Java.
func TestWindowsPreview(t *testing.T) {
	exe := os.Getenv("HEARTH_TEST_EXE")
	if exe == "" {
		t.Skip("requires CI build")
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe)
	cmd.Env = append(os.Environ(), "AppData="+dir)
	cmd.Stdin = strings.NewReader("n\r\nTest world\r\ns\r\n\r\nq\r\n")
	out, e := cmd.CombinedOutput()
	if e != nil || !strings.Contains(string(out), "Settings saved") || strings.Contains(string(out), "127.0.0.1") {
		t.Fatalf("unexpected launch %v %s", e, out)
	}
	if !exists(filepath.Join(dir, "HearthMC", "world-test world", "profile.json")) {
		t.Fatal("no saved profile")
	}
	if exists(filepath.Join(dir, "HearthMC", "runtime")) {
		t.Fatal("unexpected Java installation")
	}
}

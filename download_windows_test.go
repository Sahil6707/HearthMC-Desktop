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

// Check the same Windows runtime and plugin installation as first launch.
// Stop at the game's license gate. No server, account or world is created.
func TestWindowsFirstRun(t *testing.T) {
	if os.Getenv("HEARTH_DOWNLOAD_TEST") != "1" {
		t.Skip("optional network integration test")
	}
	root = t.TempDir()
	c := light("First Server")
	j, e := prepareServer(c)
	if e != nil {
		t.Fatal(e)
	}
	dir := dirFor(c)
	if e := write(filepath.Join(dir, "eula.txt"), []byte("eula=false\n")); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, j, "-Xms512M", "-Xmx3G", "-XX:+UseG1GC", "-XX:ActiveProcessorCount=3", "-Djava.awt.headless=true", "-jar", "paper.jar", "--nogui")
	cmd.Dir = dir
	hideChild(cmd)
	out, err := cmd.CombinedOutput()
	if !strings.Contains(strings.ToLower(string(out)), "agree to the eula") {
		t.Fatalf("Paper startup failed %v: %s", err, out)
	}
	t.Log("Java started Paper and reached the EULA prompt. All five managed downloads verified.")
}

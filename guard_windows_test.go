package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWindowsAPIs(t *testing.T) {
	root = t.TempDir()
	avail, e := availableRAM()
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

// Isolated fake process for exercising the real server manager pipes without
// any network, game files, credentials or agreement with a third party.
func TestStubProcess(t *testing.T) {
	if os.Getenv("HEARTH_STUB") != "yes" {
		t.Skip("helper")
	}
	fmt.Println("Done (1.0s)! For help, type help")
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "minecraft:execute ") {
			fmt.Println("Stub received " + sc.Text())
		}
		if sc.Text() == "stop" {
			fmt.Println("Saving chunks")
			return
		}
	}
	os.Exit(2)
}
func TestMockHost(t *testing.T) {
	if os.Getenv("HEARTH_MOCK_HOST") != "yes" {
		t.Skip("helper")
	}
	root = os.Getenv("HEARTH_MOCK_ROOT")
	readyCheck = func(c Config) error { return nil }
	prepareServer = func(c Config) (string, error) { return "fixture", nil }
	serverCommand = func(_ string, args ...string) *exec.Cmd {
		c := exec.Command(os.Args[0], "-test.run=^TestStubProcess$")
		c.Env = append(os.Environ(), "HEARTH_STUB=yes")
		return c
	}
	desktop()
}
func waitUntil(t *testing.T, msg string, f func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		if f() {
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Fatal(msg)
}
func TestWindowsPreview(t *testing.T) {
	exe := os.Getenv("HEARTH_TEST_EXE")
	if exe == "" {
		t.Skip("requires Windows build")
	}
	dir := t.TempDir()
	root = filepath.Join(dir, "HearthMC")
	for phase := 0; phase < 3; phase++ {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe)
		if phase == 2 {
			// Only the test harness sees this simulated server and its fixture.
			if e := os.WriteFile(filepath.Join(root, "world-alpine", "eula.txt"), []byte("eula=true"), 0600); e != nil {
				t.Fatal(e)
			}
			cmd = exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMockHost$")
			cmd.Env = append(os.Environ(), "HEARTH_MOCK_HOST=yes", "HEARTH_MOCK_ROOT="+root)
		} else {
			cmd.Env = append(os.Environ(), "AppData="+dir)
		}
		cmd.Stderr = os.Stderr
		if e := cmd.Start(); e != nil {
			t.Fatal(e)
		}
		var window uintptr
		cls := u("HearthDesktopWindow")
		waitUntil(t, "no desktop window", func() bool {
			window = call("FindWindowExW", 0, 0, ptr(cls), 0)
			runtime.KeepAlive(cls)
			if window == 0 || call("IsWindowVisible", window) == 0 {
				return false
			}
			var pid uint32
			var pin runtime.Pinner
			pin.Pin(&pid)
			defer pin.Unpin()
			call("GetWindowThreadProcessId", window, ptr(&pid))
			return pid == uint32(cmd.Process.Pid)
		})
		child := func(id int) uintptr {
			v := call("GetDlgItem", window, uintptr(id))
			if v == 0 {
				t.Fatalf("missing control %d", id)
			}
			return v
		}
		click := func(id int) { call("SendMessageW", child(id), 0xf5, 0, 0) }
		read := func(id int) string {
			var b [4096]uint16
			var pin runtime.Pinner
			pin.Pin(&b)
			defer pin.Unpin()
			call("SendMessageW", child(id), 0xd, 4096, ptr(&b[0]))
			return syscall.UTF16ToString(b[:])
		}
		fill := func(id int, s string) {
			p := u(s)
			call("SendMessageW", child(id), 0xc, 0, ptr(p))
			runtime.KeepAlive(p)
		}
		if phase == 0 {
			fill(nameID, "Alpine")
			fill(seedID, "13579")
			click(keepID)
			click(offlineID)
			if read(startID) != "Start server" || read(saveID) != "Save settings" {
				t.Fatal("missing action captions")
			}
			verifyButtons(t, window, "Hearth-preview.png", newID, tabWorld, tabOptions, tabLive, startID, saveID, stopID, backupID, folderID)
			click(offlineID)
			click(tabLive)
			verifyButtons(t, window, "", sendID, copyID)
			click(tabWorld)
			click(tabOptions)
			if call("IsWindowVisible", child(ramID)) == 0 {
				t.Fatal("advanced tab unavailable")
			}
			fill(ramID, "4")
			click(tabWorld)
			click(saveID)
			if !exists(filepath.Join(root, "world-alpine", "profile.json")) {
				t.Fatal("no profile saved")
			}
			click(backupID)
			waitUntil(t, "backup did not finish", func() bool {
				z, _ := filepath.Glob(filepath.Join(root, "world-alpine-*.zip"))
				return len(z) == 1 && call("IsWindowEnabled", child(newID)) != 0
			})
			click(newID)
			fill(nameID, "Bay")
			click(offlineID)
			click(saveID)
			if len(profiles()) != 2 {
				t.Fatal("expected two saved profiles")
			}
			if exists(filepath.Join(root, "runtime")) {
				t.Fatal("unexpected Java installation")
			}
		} else if phase == 1 {
			if read(nameID) != "Bay" || call("SendMessageW", child(offlineID), 0xf0, 0, 0) != 1 || call("SendMessageW", child(keepID), 0xf0, 0, 0) != 0 {
				t.Fatal("last profile not restored")
			}
			call("SendMessageW", child(listID), 0x186, 0, 0)
			call("SendMessageW", window, 0x111, uintptr(listID|1<<16), child(listID))
			if call("SendMessageW", child(keepID), 0xf0, 0, 0) != 1 || read(nameID) != "Alpine" || read(seedID) != "13579" || read(ramID) != "4" {
				t.Fatal("saved details missing")
			}
			click(saveID)
		} else {
			fill(playersID, "7")
			click(startID)
			waitUntil(t, "stub did not start", func() bool { return strings.Contains(read(logID), "Done (") })
			waitUntil(t, "missing inventory commands", func() bool { return strings.Count(read(logID), "Stub received minecraft:execute") == 3 })
			if profiles()[0].Players != 7 {
				t.Fatal("Start failed to persist settings")
			}
			verifyButtons(t, window, "", stopID, sendID)
			click(stopID)
			waitUntil(t, "stub failed to shut down", func() bool {
				return strings.Contains(read(logID), "Saving chunks") && call("IsWindowEnabled", child(startID)) != 0
			})
		}
		call("PostMessageW", window, 0x10, 0, 0)
		if e := cmd.Wait(); e != nil {
			t.Fatal(phase, e)
		}
		cancel()
	}
}

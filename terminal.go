package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

func resources(c Config, battery bool, available uint64) error {
	if battery {
		return fmt.Errorf("running on battery. Plug in before starting the server. You can still edit and save settings")
	}
	minimum := uint64(c.Ram+2) << 30
	if available < minimum {
		return fmt.Errorf("only %.1f GiB available. Free up RAM or reduce heap. Need %d GiB available including a 2 GiB reserve", float64(available)/(1<<30), c.Ram+2)
	}
	return nil
}
func light(name string) Config {
	return Config{Name: name, Mode: "survival", Difficulty: "normal", Terrain: "normal", Motd: "Welcome to Hearth", Ram: 3, Players: 4, View: 6, Sim: 4, Port: 25565, Mobile: true, Structures: true, Pvp: true}
}
func lanIPs() []string {
	ips := []string{}
	aa, _ := net.InterfaceAddrs()
	for _, a := range aa {
		ip, _, _ := net.ParseCIDR(a.String())
		if ip.To4() != nil && ip.IsPrivate() {
			ips = append(ips, ip.String())
		}
	}
	return ips
}

type terminal struct {
	*bufio.Scanner
	out io.Writer
}

func (t terminal) ask(label string) string {
	fmt.Fprint(t.out, label+" > ")
	if !t.Scan() {
		return ""
	}
	return strings.TrimSpace(t.Text())
}
func (t terminal) edit(c *Config) {
	fmt.Fprintln(t.out, "Enter keeps each current value. Use - to clear a seed.")
	for _, f := range []struct {
		label string
		v     *string
	}{
		{"Seed", &c.Seed}, {"Mode (survival/creative/adventure/spectator)", &c.Mode}, {"Difficulty (peaceful/easy/normal/hard)", &c.Difficulty}, {"Terrain (normal/flat/large_biomes/amplified)", &c.Terrain},
	} {
		s := t.ask(f.label + " [" + *f.v + "]")
		if s != "" {
			*f.v = s
		}
		if f.v == &c.Seed && s == "-" {
			c.Seed = ""
		}
	}
	for _, f := range []struct {
		label string
		v     *int
	}{
		{"Max heap GiB (2-12)", &c.Ram}, {"Players (1-100)", &c.Players}, {"View (3-24)", &c.View}, {"Simulation (3 to view distance)", &c.Sim}, {"Java port (1024-65535)", &c.Port},
	} {
		for {
			s := t.ask(fmt.Sprintf("%s [%d]", f.label, *f.v))
			if s == "" {
				break
			}
			if n, e := strconv.Atoi(s); e == nil {
				*f.v = n
				break
			}
			fmt.Fprintln(t.out, "Enter a number.")
		}
	}
	for _, f := range []struct {
		label string
		v     *bool
	}{
		{"Bedrock", &c.Mobile}, {"Whitelist", &c.Whitelist}, {"PvP", &c.Pvp}, {"Offline Java (unverified names, isolated LAN only)", &c.Offline},
	} {
		s := strings.ToLower(t.ask(fmt.Sprintf("%s (y/n) [%t]", f.label, *f.v)))
		if s == "y" || s == "n" {
			*f.v = s == "y"
		}
	}
}
func submit(q Request) error { mu.Lock(); defer mu.Unlock(); return handle(q) }
func status() string         { mu.Lock(); defer mu.Unlock(); return state }

func (t terminal) monitor() {
	fmt.Fprintln(t.out, "Use stop to save and shut down. Other input goes to the server console.")
	input := make(chan string)
	// Read one line per request so returning to the menu cannot race stdin.
	read := func() {
		go func() {
			fmt.Fprint(t.out, "Command > ")
			if !t.Scan() {
				input <- "stop"
				return
			}
			input <- strings.TrimSpace(t.Text())
		}()
	}
	reading := false
	for status() != "Stopped" {
		if !reading && (status() == "Online" || status() == "Starting") {
			reading = true
			read()
		}
		select {
		case s := <-input:
			reading = false
			if status() == "Stopped" {
				return
			}
			if s == "" {
				continue
			}
			if e := submit(Request{Action: "command", Command: s}); e != nil {
				fmt.Fprintln(t.out, e)
				continue
			}
			if status() == "Stopping" {
				for status() != "Stopped" {
					time.Sleep(200 * time.Millisecond)
				}
				return
			}
		case <-time.After(300 * time.Millisecond):
		}
	}
	if reading {
		fmt.Fprintln(t.out, "Server exited. Press Enter to return.")
		<-input
	}
}
func (t terminal) manage(c Config, fresh bool) {
	for {
		fmt.Fprintf(t.out, "\n%s | %s | %s | %d GiB | %d players | view %d / simulation %d | Bedrock %t | offline %t\n", c.Name, c.Mode, c.Difficulty, c.Ram, c.Players, c.View, c.Sim, c.Mobile, c.Offline)
		choice := strings.ToLower(t.ask("[E] Edit   [S] Save   [B] Back up saved world   [R] Run   [Enter] Back"))
		q := Request{Config: c, New: fresh}
		switch choice {
		case "":
			return
		case "e":
			t.edit(&c)
			continue
		case "b":
			if fresh {
				fmt.Fprintln(t.out, "Save the world first.")
				continue
			}
			q.Action = "backup"
		case "s":
			q.Action = "save"
		case "r":
			if e := preflight(c); e != nil {
				fmt.Fprintln(t.out, e)
				continue
			}
			if c.Offline {
				if t.ask("Unverified names allow impersonation. Only use an isolated trusted LAN. Type LAN to acknowledge") != "LAN" {
					continue
				}
				q.Acknowledge = true
			}
			if t.ask("Read https://www.minecraft.net/eula . Type AGREE to accept and start") != "AGREE" {
				continue
			}
			q.Action = "start"
			q.Eula = true
		default:
			continue
		}
		if e := submit(q); e != nil {
			fmt.Fprintln(t.out, e)
			continue
		}
		fresh = false
		switch q.Action {
		case "start":
			fmt.Fprintf(t.out, "When online join localhost:%d. LAN addresses: %v. Java TCP %d.\n", c.Port, lanIPs(), c.Port)
			if c.Mobile {
				fmt.Fprintln(t.out, "Bedrock uses UDP 19132 once Geyser is ready.")
			}
			t.monitor()
		case "backup":
			for status() != "Stopped" {
				time.Sleep(150 * time.Millisecond)
			}
		default:
			fmt.Fprintln(t.out, "Settings saved.")
		}
	}
}
func menu(in io.Reader, out io.Writer) bool {
	t := terminal{bufio.NewScanner(in), out}
	for {
		fmt.Fprintln(out, "\nHEARTH  v0.1.1  |  Terminal mode  |  No browser required")
		worlds := profiles()
		for i, c := range worlds {
			fmt.Fprintf(out, "  %d. %s\n", i+1, c.Name)
		}
		s := strings.ToLower(t.ask("[N] New world   [number] Open world   [W] Optional web dashboard   [Q] Quit"))
		switch s {
		case "", "q":
			return false
		case "w":
			return true
		case "n":
			name := t.ask("Name (letters, digits, spaces, _ or -)")
			c := light(name)
			if !c.valid() || exists(dirFor(c)) {
				fmt.Fprintln(out, "Use a unique name starting with a letter or digit, up to 32 characters.")
				continue
			}
			t.manage(c, true)
		default:
			i, e := strconv.Atoi(s)
			if e == nil && i > 0 && i <= len(worlds) {
				t.manage(worlds[i-1], false)
			}
		}
	}
}

package main

import (
	"fmt"
	"net"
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

func submit(q Request) error { mu.Lock(); defer mu.Unlock(); return handle(q) }
func status() string         { mu.Lock(); defer mu.Unlock(); return state }

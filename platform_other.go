//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func startupError(e error)    { fmt.Println(e) }
func desktop()                { fmt.Println("Hearth Desktop requires Windows x64.") }
func hideChild(cmd *exec.Cmd) {}

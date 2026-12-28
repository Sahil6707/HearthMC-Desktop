//go:build !windows

package main

func lockManager() (func(), error) { return func() {}, nil }
func preflight(c Config) error     { return nil }

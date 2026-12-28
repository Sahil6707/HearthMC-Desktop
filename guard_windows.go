package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Read-only system queries. No changes to power plans, graphics or drivers.
func availableRAM() (uint64, error) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var memory struct {
		Length, Load                                                               uint32
		Total, Available, TotalPage, FreePage, TotalVirtual, FreeVirtual, Extended uint64
	}
	memory.Length = uint32(unsafe.Sizeof(memory))
	if ok, _, err := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&memory))); ok == 0 {
		return 0, fmt.Errorf("cannot read free RAM: %v", err)
	}
	return memory.Available, nil
}
func preflight(c Config) error {
	free, e := availableRAM()
	if e != nil {
		return e
	}
	return resources(c, free)
}
func lockManager() (func(), error) {
	path, e := syscall.UTF16PtrFromString(root + "\\manager.lock")
	if e != nil {
		return nil, e
	}
	h, e := syscall.CreateFile(path, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		return nil, fmt.Errorf("Hearth may already be running. Cannot lock manager: %v", e)
	}
	return func() { syscall.CloseHandle(h) }, nil
}

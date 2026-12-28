package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Read-only system queries. No changes to power plans, graphics or drivers.
func windowsStatus() (bool, uint64, error) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var power struct {
		AC, Flag, Percent, Saver byte
		Life, Full               uint32
	}
	var memory struct {
		Length, Load                                                               uint32
		Total, Available, TotalPage, FreePage, TotalVirtual, FreeVirtual, Extended uint64
	}
	memory.Length = uint32(unsafe.Sizeof(memory))
	if ok, _, err := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&memory))); ok == 0 {
		return false, 0, fmt.Errorf("cannot read free RAM: %v", err)
	}
	if ok, _, err := kernel.NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&power))); ok == 0 {
		return false, 0, fmt.Errorf("cannot read power status: %v", err)
	}
	return power.AC == 0, memory.Available, nil
}
func preflight(c Config) error {
	battery, free, e := windowsStatus()
	if e != nil {
		return e
	}
	return resources(c, battery, free)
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

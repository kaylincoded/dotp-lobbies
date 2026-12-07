package characters

import (
	"context"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// New reads the game directly: on Windows another process's memory is
// readable by the same user with ReadProcessMemory.
func New() Source {
	return Local{}
}

// Local reads a game running on this Windows system, or in the same Wine
// prefix, where wineserver carries out the reads.
type Local struct{}

func (Local) Players(context.Context) ([]Player, error) {
	pid, err := findProcess(GameExe)
	if err != nil {
		return nil, err
	}

	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		return nil, fmt.Errorf("characters: opening the game process: %w", err)
	}
	defer windows.CloseHandle(process)

	base, err := moduleBase(pid, GameModule)
	if err != nil {
		return nil, err
	}

	return readPlayers(processMemory{process}, base)
}

type processMemory struct {
	process windows.Handle
}

func (m processMemory) Read(addr uint64, size int) ([]byte, error) {
	buf := make([]byte, size)
	if size == 0 {
		return buf, nil
	}
	var read uintptr
	if err := windows.ReadProcessMemory(m.process, uintptr(addr), &buf[0], uintptr(size), &read); err != nil {
		return nil, fmt.Errorf("reading %#x: %w", addr, err)
	}

	return buf[:read], nil
}

func findProcess(name string) (uint32, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, fmt.Errorf("characters: listing processes: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), name) {
			return entry.ProcessID, nil
		}
	}

	return 0, ErrNotRunning
}

func moduleBase(pid uint32, name string) (uint64, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPMODULE|windows.TH32CS_SNAPMODULE32, pid)
	if err != nil {
		return 0, fmt.Errorf("characters: listing the game's modules: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ModuleEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Module32First(snapshot, &entry); err == nil; err = windows.Module32Next(snapshot, &entry) {
		if strings.EqualFold(windows.UTF16ToString(entry.Module[:]), name) {
			return uint64(entry.ModBaseAddr), nil
		}
	}

	// The game loads GameAssembly.dll during startup.
	return 0, ErrNotRunning
}

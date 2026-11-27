package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	size uint32
	data *byte
}

var (
	crypt32ProcProtect    = syscall.NewLazyDLL("crypt32.dll").NewProc("CryptProtectData")
	crypt32ProcUnprotect  = syscall.NewLazyDLL("crypt32.dll").NewProc("CryptUnprotectData")
	kernel32ProcLocalFree = syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree")
)

func protectConfig(plain []byte) ([]byte, error) {
	return runDPAPI(crypt32ProcProtect, plain)
}

func unprotectConfig(protected []byte) ([]byte, error) {
	return runDPAPI(crypt32ProcUnprotect, protected)
}

func runDPAPI(proc *syscall.LazyProc, input []byte) ([]byte, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("data konfigurasi kosong")
	}
	in := dataBlob{size: uint32(len(input)), data: &input[0]}
	var out dataBlob
	result, _, callErr := proc.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0,
		1,
		uintptr(unsafe.Pointer(&out)),
	)
	if result == 0 {
		return nil, fmt.Errorf("%s gagal: %w", proc.Name, callErr)
	}
	defer kernel32ProcLocalFree.Call(uintptr(unsafe.Pointer(out.data)))
	return append([]byte(nil), unsafe.Slice(out.data, out.size)...), nil
}

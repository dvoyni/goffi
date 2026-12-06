// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build ((linux && !android) || darwin) && !cgo && !nofakecgo && !goffi_static && (amd64 || arm64)

package ffi

import (
	"os"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/go-webgpu/goffi/types"
)

// TestGoffiAndPuregoInOneProgram calls getpid through goffi and through purego
// in one CGO_ENABLED=0 test binary. Each library used to bring its own fakecgo,
// whose runtime symbols the linker refused to define twice (#22): this binary
// did not link without -tags nofakecgo.
func TestGoffiAndPuregoInOneProgram(t *testing.T) {
	want := int32(os.Getpid())
	libName := systemLibC(t)

	handle, err := LoadLibrary(libName)
	if err != nil {
		t.Fatalf("LoadLibrary(%q): %v", libName, err)
	}
	sym, err := GetSymbol(handle, "getpid")
	if err != nil {
		t.Fatalf("GetSymbol(getpid): %v", err)
	}
	cif := &types.CallInterface{}
	if err = PrepareCallInterface(cif, systemConvention(), types.SInt32TypeDescriptor, nil); err != nil {
		t.Fatalf("PrepareCallInterface: %v", err)
	}
	var got int32
	if _, err = CallFunction(cif, sym, unsafe.Pointer(&got), nil); err != nil {
		t.Fatalf("CallFunction(getpid): %v", err)
	}
	if got != want {
		t.Errorf("getpid through goffi = %d, want %d", got, want)
	}

	lib, err := purego.Dlopen(libName, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatalf("purego.Dlopen(%q): %v", libName, err)
	}
	var getpid func() int32
	purego.RegisterLibFunc(&getpid, lib, "getpid")
	if got := getpid(); got != want {
		t.Errorf("getpid through purego = %d, want %d", got, want)
	}
}

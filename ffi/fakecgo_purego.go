// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build ((linux && !android) || darwin) && !cgo && !nofakecgo && !goffi_static

package ffi

// On Linux and macOS without cgo, goffi runs on purego's fakecgo instead of
// its own internal/fakecgo. Both install the same runtime symbols (_cgo_init,
// _cgo_thread_start, runtime.iscgo, ...) as data, and the Go linker accepts
// one definition of each, so a program carrying both libraries failed to link
// with "duplicated definition of symbol _cgo_init" (#22). Importing purego
// links its fakecgo once, whichever of the two libraries a program uses.
//
// Build tag "nofakecgo" leaves the runtime to another package, as before.
import (
	_ "github.com/ebitengine/purego"
)

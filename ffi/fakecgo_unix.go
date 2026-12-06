//go:build (android || freebsd) && !cgo && !nofakecgo && !goffi_static

package ffi

// fakecgo enables runtime.cgocall without CGO_ENABLED=1.
// This allows goffi's FFI implementation to work safely on Unix-like systems.
//
// The fakecgo package injects runtime.iscgo=true and installs function pointers
// (_cgo_init, _cgo_thread_start, etc.) that the Go runtime requires for cgocall.
//
// Android and FreeBSD keep goffi's own fakecgo; Linux and macOS use purego's
// (fakecgo_purego.go). Here a program that also links purego needs build tag
// "nofakecgo", which leaves these symbols to purego's internal/fakecgo:
//   go build -tags nofakecgo ./...

import (
	_ "github.com/go-webgpu/goffi/internal/fakecgo"
)

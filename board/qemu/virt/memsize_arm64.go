// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkramsize

package virt

import (
	_ "unsafe"
)

// Applications can override ramSize with the `linkramsize` build tag.
//
// The default fits the 128MB of RAM of the QEMU `virt` machine when `-m` is
// not given (RAM_BASE to RAM_BASE + 128MB, minus the 2MB below RAM_START).
// Accessing beyond the RAM provided by QEMU hangs under TCG and aborts QEMU
// under hvf, the size must be raised, with the `linkramsize` tag, only
// together with `-m`.
//
//go:linkname ramSize runtime/goos.RamSize
var ramSize uint64 = 0x7e00000 // 126MB

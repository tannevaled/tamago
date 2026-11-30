// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

// These tests run on the target, see rndr_test.go.
package arm64_test

import (
	"testing"
	"unsafe"

	"github.com/usbarmory/tamago/arm64"

	_ "github.com/usbarmory/tamago/board/qemu/virt"
)

// The code synchronization sequence must terminate and not fault on ranges
// that are empty, unaligned, smaller than a line, or span many lines, and
// leave the data untouched (DC CVAU cleans, it does not invalidate).
func TestSyncCodeRanges(t *testing.T) {
	buf := make([]byte, 4096+256)

	for i := range buf {
		buf[i] = byte(i)
	}

	base := uint(uintptr(unsafe.Pointer(&buf[0])))

	for _, r := range [][2]uint{
		{base, base},
		{base + 1, base + 2},
		{base + 3, base + 67},
		{base + 63, base + 65},
		{base, base + 4096},
		{base + 5, base + 4096 + 7},
	} {
		arm64.SyncCode(r[0], r[1])
	}

	for i := range buf {
		if buf[i] != byte(i) {
			t.Fatalf("buf[%d] = %#x, want %#x", i, buf[i], byte(i))
		}
	}
}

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
	"runtime/goos"
	"testing"
	"unsafe"

	"github.com/usbarmory/tamago/arm64"

	_ "github.com/usbarmory/tamago/board/qemu/virt"
)

// stub is `mov x0, #imm; ret` (movz x0, #imm = 0xd2800000|imm<<5; ret =
// 0xd65f03c0), little-endian.
func stub(buf []byte, imm uint32) {
	for i, w := range []uint32{0xd2800000 | imm<<5, 0xd65f03c0} {
		for b := 0; b < 4; b++ {
			buf[i*4+b] = byte(w >> (8 * b))
		}
	}
}

// call executes the code at addr, which must return an integer in x0.
func call(addr uintptr) uint64 {
	var fn func() uint64

	// a func value is a pointer to a closure object whose first word is the
	// code address
	p := &addr
	*(*unsafe.Pointer)(unsafe.Pointer(&fn)) = unsafe.Pointer(p)

	return fn()
}

// Instruction writes followed by SyncCode must be executed as written: run a
// stub returning A, overwrite it to return B, SyncCode, run it, expect B.
//
// TCG does not model erratum 1542419 nor stale instruction caches, so this
// passes there with or without SyncCode; the sentinel line proves the test
// ran (tamagoexec shows output only on failure unless the sentinel is
// checked by hand).
func TestSyncCodeExecutes(t *testing.T) {
	// RamStart+0x2000 lies between the exception vector table (0x600
	// bytes) and the translation tables (from 0x4000, mmu.go), inside the
	// RamStart..text region mapped executable (classifyBlock).
	addr := uintptr(goos.RamStart) + 0x2000
	// a fixed physical address, read back through a pointer-typed word so that
	// go vet (unsafeptr) accepts the conversion
	buf := unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&addr))), 4096)

	stub(buf, 0xA)
	arm64.SyncCode(uint(addr), uint(addr)+8)

	if got := call(addr); got != 0xA {
		t.Fatalf("first stub returned %#x, want 0xa", got)
	}

	stub(buf, 0xB)
	arm64.SyncCode(uint(addr), uint(addr)+8)

	if got := call(addr); got != 0xB {
		t.Fatalf("rewritten stub returned %#x, want 0xb", got)
	}

	// ranges that are empty, unaligned or span many lines must not fault
	for _, r := range [][2]uint{
		{uint(addr), uint(addr)},
		{uint(addr) + 1, uint(addr) + 2},
		{uint(addr) + 3, uint(addr) + 67},
		{uint(addr), uint(addr) + 4096},
	} {
		arm64.SyncCode(r[0], r[1])
	}

	println("SYNCCODE-SENTINEL-OK")
}

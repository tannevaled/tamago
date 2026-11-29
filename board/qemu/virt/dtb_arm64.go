// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package virt

import (
	"github.com/usbarmory/tamago/internal/reg"
)

// Flattened Device Tree structure
// (Devicetree Specification, 5. Flattened Devicetree (DTB) Format).
const (
	fdtMagic = 0xd00dfeed

	fdtBeginNode = 1
	fdtEndNode   = 2
	fdtProp      = 3
	fdtNop       = 4
	fdtEnd       = 9

	// bound on the blob accepted, QEMU virt blobs are a few KB
	fdtMaxSize = 0x100000
)

// The blob lies in memory mapped as Device-nGnRnE, only aligned accesses are
// allowed, therefore it is read through 32-bit big endian words and bytes.
func fdtWord(addr uint32) uint32 {
	v := reg.Read(addr)
	return v>>24 | (v>>8)&0xff00 | (v<<8)&0xff0000 | v<<24
}

// fdtString compares the NUL-terminated string at addr with s.
func fdtString(addr uint32, s string) bool {
	for i := 0; i < len(s); i++ {
		if reg.Read8(addr+uint32(i)) != s[i] {
			return false
		}
	}

	return reg.Read8(addr+uint32(len(s))) == 0
}

// fdtStrlen returns the length of the NUL-terminated string at addr, bounded.
func fdtStrlen(addr uint32, max uint32) (n uint32) {
	for n < max && reg.Read8(addr+n) != 0 {
		n++
	}

	return
}

// dtbRNGSeed copies the `rng-seed` property of the `/chosen` node of the
// device tree blob QEMU places at the start of RAM, it returns the number of
// bytes copied.
func dtbRNGSeed(base uint32, buf []byte) (n int) {
	if fdtWord(base) != fdtMagic {
		return
	}

	size := fdtWord(base + 4)
	offStruct := fdtWord(base + 8)
	offStrings := fdtWord(base + 12)

	if size > fdtMaxSize || offStruct >= size || offStrings >= size {
		return
	}

	end := base + size
	depth := 0
	inChosen := false

	for p := base + offStruct; p+4 <= end; {
		tag := fdtWord(p)
		p += 4

		switch tag {
		case fdtBeginNode:
			depth++
			inChosen = depth == 2 && fdtString(p, "chosen")
			p += (fdtStrlen(p, end-p) + 1 + 3) &^ 3
		case fdtEndNode:
			depth--
			inChosen = false
		case fdtProp:
			if p+8 > end {
				return
			}

			length := fdtWord(p)
			nameOff := fdtWord(p + 4)
			p += 8

			if length > end-p {
				return
			}

			if inChosen && offStrings+nameOff < size && fdtString(base+offStrings+nameOff, "rng-seed") {
				for n < len(buf) && uint32(n) < length {
					buf[n] = reg.Read8(p + uint32(n))
					n++
				}

				return
			}

			p += (length + 3) &^ 3
		case fdtNop:
		default:
			// fdtEnd or invalid
			return
		}
	}

	return
}

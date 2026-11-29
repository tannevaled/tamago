// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package fdt implements a minimal, bounds checked, allocation free reader of
// the Flattened Device Tree format
// (Devicetree Specification, 5. Flattened Devicetree (DTB) Format).
//
// The blob is accessed through a [Reader] rather than a Go slice, so that it
// can be read from memory that only supports aligned accesses (such as memory
// mapped as device memory) and tested on a host with an in-memory blob.
//
// The blob is untrusted input: every header field is validated against the
// bounds of the blob before any read at the offsets it describes.
package fdt

const (
	magic = 0xd00dfeed

	// header size for version 17
	headerSize = 40

	tagBeginNode = 1
	tagEndNode   = 2
	tagProp      = 3
	tagNop       = 4
	tagEnd       = 9

	// MaxSize is the bound on the blob size accepted, QEMU virt blobs are a
	// few KB.
	MaxSize = 0x100000
)

// Reader gives access to a blob, all offsets are relative to the blob start.
type Reader struct {
	// Read32 returns the 32-bit word, as stored in memory (little endian
	// on the targets of this package), at the given offset, which is
	// always a multiple of 4.
	Read32 func(off uint32) uint32
	// Read8 returns the byte at the given offset.
	Read8 func(off uint32) byte
}

func (r Reader) word(off uint32) uint32 {
	v := r.Read32(off)
	return v>>24 | (v>>8)&0xff00 | (v<<8)&0xff0000 | v<<24
}

// strEq reports whether the NUL-terminated string at off, terminator included,
// lies within [off, limit) and equals s.
func (r Reader) strEq(off, limit uint32, s string) bool {
	if off >= limit || uint32(len(s)) >= limit-off {
		return false
	}

	for i := 0; i < len(s); i++ {
		if r.Read8(off+uint32(i)) != s[i] {
			return false
		}
	}

	return r.Read8(off+uint32(len(s))) == 0
}

// strLen returns the length of the NUL-terminated string at off, without
// reading at or beyond limit: an unterminated string is as long as the room
// left, so that skipping it leaves the caller past the end of its block.
func (r Reader) strLen(off, limit uint32) (n uint32) {
	for off+n < limit && r.Read8(off+n) != 0 {
		n++
	}

	return
}

// ChosenProperty looks up the property with the given name in the `/chosen`
// node, it copies up to len(buf) bytes of its value into buf and returns the
// full length of the value. The boolean is false if the blob is invalid or the
// property is not found.
func ChosenProperty(r Reader, name string, buf []byte) (length int, found bool) {
	if r.word(0) != magic {
		return
	}

	total := r.word(4)
	offStruct := r.word(8)
	offStrings := r.word(12)
	version := r.word(20)
	sizeStrings := r.word(32)
	sizeStruct := r.word(36)

	if total < headerSize || total > MaxSize || version < 17 {
		return
	}

	// the structure block is read in 32-bit words
	if offStruct%4 != 0 || sizeStruct%4 != 0 {
		return
	}

	if offStruct > total || sizeStruct > total-offStruct ||
		offStrings > total || sizeStrings > total-offStrings {
		return
	}

	endStruct := offStruct + sizeStruct
	depth := 0
	inChosen := false

	for p := offStruct; p+4 <= endStruct; {
		tag := r.word(p)
		p += 4

		switch tag {
		case tagBeginNode:
			n := r.strLen(p, endStruct)
			depth++

			// only a child of the root can be /chosen
			if depth == 2 {
				inChosen = r.strEq(p, endStruct, "chosen")
			}

			p += (n + 1 + 3) &^ 3
		case tagEndNode:
			if depth == 0 {
				return
			}

			// leaving /chosen itself, not one of its subnodes
			if depth == 2 {
				inChosen = false
			}

			depth--
		case tagProp:
			if endStruct-p < 8 {
				return
			}

			vlen := r.word(p)
			nameOff := r.word(p + 4)
			p += 8

			if vlen > endStruct-p {
				return
			}

			// properties of /chosen subnodes are at a greater depth
			if inChosen && depth == 2 && nameOff < sizeStrings &&
				r.strEq(offStrings+nameOff, offStrings+sizeStrings, name) {
				for i := 0; i < len(buf) && uint32(i) < vlen; i++ {
					buf[i] = r.Read8(p + uint32(i))
				}

				return int(vlen), true
			}

			p += (vlen + 3) &^ 3
		case tagNop:
		default:
			// tagEnd or invalid
			return
		}
	}

	return
}

// RNGSeed copies the `rng-seed` property of the `/chosen` node into buf, it
// returns true only if the property holds at least len(buf) bytes, a shorter
// seed is refused rather than padded.
func RNGSeed(r Reader, buf []byte) bool {
	n, ok := ChosenProperty(r, "rng-seed", buf)
	return ok && n >= len(buf)
}

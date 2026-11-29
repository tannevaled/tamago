// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

package arm64

// FillRNDR exports fillRNDR to the external test package.
func FillRNDR(buf []byte, read func() (uint64, bool)) bool {
	return fillRNDR(buf, read)
}

// ReadISAR0 exports read_isar0 to the external test package, which cannot be
// internal as the board package it needs imports this one.
func ReadISAR0() uint64 {
	return read_isar0()
}

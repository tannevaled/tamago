// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

// ID_AA64ISAR0_EL1.RNDR, bits [63:60]
const isar0RNDR = 60

// Features represents the processor capabilities detected through the
// processor feature registers.
type Features struct {
	// RNDR indicates whether the random number instructions (FEAT_RNG)
	// are implemented.
	RNDR bool
}

// defined in features.s
func read_isar0() (val uint64)

// Features returns the processor capabilities.
//
// The feature registers are read on each call, rather than once in
// [CPU.Init], so that the result is valid before Init: runtime/goos.InitRNG
// runs before hwinit1 and needs [Features.RNDR] to seed its DRBG. Nothing is
// stored in the CPU, concurrent callers do not race.
func (cpu *CPU) Features() (features Features) {
	features.RNDR = (read_isar0()>>isar0RNDR)&0xf != 0

	return
}

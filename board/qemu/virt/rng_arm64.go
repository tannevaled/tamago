// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package virt

import (
	"encoding/binary"
	_ "unsafe"

	"github.com/usbarmory/tamago/internal/rng"
)

// defined in rng_arm64.s
func read_isar0() uint64
func read_rndr() (uint64, bool)

const (
	// ID_AA64ISAR0_EL1.RNDR, bits [63:60]
	isar0RNDR = 60
	rndrTries = 16
)

// seedRNDR fills the argument buffer with FEAT_RNG random numbers.
func seedRNDR(buf []byte) bool {
	if (read_isar0()>>isar0RNDR)&0xf == 0 {
		return false
	}

	for i := 0; i < len(buf); i += 8 {
		var ok bool
		var r uint64

		for j := 0; j < rndrTries && !ok; j++ {
			r, ok = read_rndr()
		}

		if !ok {
			return false
		}

		binary.LittleEndian.PutUint64(buf[i:], r)
	}

	return true
}

// initRNG seeds the DRBG, it is invoked by the runtime in schedinit, before
// [Init] and therefore before the generic timer is initialized.
//
// The seed is, in order of preference, FEAT_RNG (RNDR) when the CPU implements
// it, otherwise the `/chosen/rng-seed` property of the device tree blob that
// QEMU fills with host entropy. The raw physical counter (CNTPCT) is always
// mixed in, and is the only input if neither source is available.
//
//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	drbg := &rng.DRBG{}

	if !seedRNDR(drbg.Seed[:]) {
		dtbRNGSeed(RAM_BASE, drbg.Seed[:])
	}

	// CNTPCT is read directly, as nanotime is not usable at this stage
	c := ARM64.Counter()
	binary.LittleEndian.PutUint64(drbg.Seed[24:], c^binary.LittleEndian.Uint64(drbg.Seed[24:]))

	rng.GetRandomDataFn = drbg.GetRandomData
}

// SetRNG allows to override the internal random number generator function used
// by TamaGo on the QEMU virt machine.
//
// At runtime initialization this package seeds a DRBG with FEAT_RNG or the
// device tree `rng-seed` provided by QEMU, falling back on the CPU timer only
// when neither is available. The fallback is unsuitable for secure random
// number generation and must therefore be overridden to ensure secure operation
// of Go crypto.
func SetRNG(getRandomData func([]byte)) {
	rng.GetRandomDataFn = getRandomData
}

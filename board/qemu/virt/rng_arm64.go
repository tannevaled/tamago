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

	"github.com/usbarmory/tamago/arm64"
	"github.com/usbarmory/tamago/internal/fdt"
	"github.com/usbarmory/tamago/internal/reg"
	"github.com/usbarmory/tamago/internal/rng"
)

// The device tree blob lies in memory mapped as Device-nGnRnE, only aligned
// accesses are allowed, therefore it is read through 32-bit words and bytes.
var dtb = fdt.Reader{
	Read32: func(off uint32) uint32 { return reg.Read(RAM_BASE + off) },
	Read8:  func(off uint32) byte { return reg.Read8(RAM_BASE + off) },
}

const weakRNG = "tamago/arm64 virt: WARNING: no RNDR and no DTB rng-seed, " +
	"crypto/rand is only seeded by the CPU counter and is NOT secure, " +
	"see virt.SetRNG\n"

// initRNG seeds the DRBG, it is invoked by the runtime in schedinit, before
// [Init] and therefore before the generic timer is initialized.
//
// The seed is, in order of preference, FEAT_RNG (RNDR) when the CPU implements
// it, otherwise the 32 bytes of the `/chosen/rng-seed` property of the device
// tree blob that QEMU fills with host entropy (a shorter property is refused).
// The raw physical counter (CNTPCT) is always mixed in, and is the only input
// if neither source is available, in which case a warning is printed on the
// console.
//
//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	drbg := &rng.DRBG{}

	if !arm64.RNDR(drbg.Seed[:]) && !fdt.RNGSeed(dtb, drbg.Seed[:]) {
		// reset any partial RNDR output so that only the counter remains
		clear(drbg.Seed[:])

		UART0.Write([]byte(weakRNG))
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
// device tree `rng-seed` provided by QEMU (see `-machine
// virt,dtb-randomness`), falling back on the CPU timer only when neither is
// available. The fallback is unsuitable for secure random number generation
// and must therefore be overridden to ensure secure operation of Go crypto.
func SetRNG(getRandomData func([]byte)) {
	rng.GetRandomDataFn = getRandomData
}

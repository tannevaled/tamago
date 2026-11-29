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

// the DTB is mapped Device-nGnRnE, only aligned accesses are allowed
var dtb = fdt.Reader{
	Read32: func(off uint32) uint32 { return reg.Read(RAM_BASE + off) },
	Read8:  func(off uint32) byte { return reg.Read8(RAM_BASE + off) },
}

const weakRNG = "tamago/arm64 virt: WARNING: no RNDR and no DTB rng-seed, " +
	"crypto/rand is only seeded by the CPU counter and is NOT secure, " +
	"see virt.SetRNG\n"

// initRNG seeds the DRBG (before [Init]) with RNDR or the DTB `/chosen/rng-seed`
// property, always mixed with the counter, a warning is printed if only the
// counter remains.
//
//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	drbg := &rng.DRBG{}

	if !arm64.RNDR(drbg.Seed[:]) && !fdt.RNGSeed(dtb, drbg.Seed[:]) {
		// drop partial RNDR output
		clear(drbg.Seed[:])

		UART0.Write([]byte(weakRNG))
	}

	// nanotime is not usable yet
	c := ARM64.Counter()
	binary.LittleEndian.PutUint64(drbg.Seed[24:], c^binary.LittleEndian.Uint64(drbg.Seed[24:]))

	rng.GetRandomDataFn = drbg.GetRandomData
}

// SetRNG allows to override the internal random number generator function used
// by TamaGo on the QEMU virt machine.
//
// The counter-only fallback (see [initRNG]) is not secure and must be
// overridden to ensure secure operation of Go crypto.
func SetRNG(getRandomData func([]byte)) {
	rng.GetRandomDataFn = getRandomData
}

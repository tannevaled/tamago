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
	"github.com/usbarmory/tamago/internal/rng"
)

//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	drbg := &rng.DRBG{}

	if ARM64.Features().RNDR {
		// GetRandomData retries RNDR 10 times per word and panics if
		// all fail: InitRNG runs before goos.Exit is set, the panic
		// message goes to UART0 (polled, usable at this point) and
		// the boot then halts. Refusing to boot is deliberate, a
		// counter-only seed is not a secure fallback.
		arm64.GetRandomData(drbg.Seed[:])
		rndrSeeded = true
	}

	// nanotime is not usable yet
	c := ARM64.Counter()
	binary.LittleEndian.PutUint64(drbg.Seed[24:], c^binary.LittleEndian.Uint64(drbg.Seed[24:]))

	rng.GetRandomDataFn = drbg.GetRandomData
}

// SetRNG allows to override the internal random number generator function used
// by TamaGo on the QEMU virt machine.
//
// At runtime initialization this package seeds a DRBG with the FEAT_RNG
// `RNDR` register when available (e.g. QEMU `-cpu max`), otherwise only with
// the CPU counter, which is unsuitable for secure random number generation and
// must therefore be overridden to ensure secure operation of Go crypto.
func SetRNG(getRandomData func([]byte)) {
	rng.GetRandomDataFn = getRandomData
}

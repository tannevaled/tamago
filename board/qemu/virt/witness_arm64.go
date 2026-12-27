// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package virt

// rndrSeeded records that initRNG, which runs before Hwinit1 and therefore
// before CPU.Init, drew its DRBG seed from the RNDR register.
//
// Fork-only test witness, not part of the upstream submission.
var rndrSeeded bool

// SeededFromRNDR reports whether the runtime entropy source was seeded from
// the FEAT_RNG RNDR register at InitRNG time.
func SeededFromRNDR() bool {
	return rndrSeeded
}

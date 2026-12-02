// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

import (
	"github.com/usbarmory/tamago/internal/rng"
)

// FEAT_RNG RNDR may transiently report failure (NZCV.Z set), the Arm
// Architecture Reference Manual leaves the retry policy to software.
const rndrRetries = 10

// defined in rng.s
func read_rndr() (val uint64, ok bool)

func rndrWord() uint64 {
	return retryRNDR(read_rndr)
}

// retryRNDR returns the first value read reports as valid, it panics after
// rndrRetries failures.
func retryRNDR(read func() (uint64, bool)) uint64 {
	for i := 0; i < rndrRetries; i++ {
		if val, ok := read(); ok {
			return val
		}
	}

	panic("arm64: FEAT_RNG RNDR failed after retries, halting")
}

// GetRandomData returns len(b) random bytes gathered from the FEAT_RNG RNDR
// register, it must only be called if [Features.RNDR] is set. It panics if
// RNDR keeps failing (10 attempts per word), which halts the boot when called
// from the runtime initialization, before goos.Exit is set. Whether the panic
// message is visible then depends on the board: on QEMU virt the PL011
// transmits although UART0 is only initialized in Hwinit1, as
// pl011_write_txdata in QEMU hw/char/pl011.c still transmits while UARTEN is
// clear, logging a guest error once, on hardware the console may not be ready
// yet.
func GetRandomData(b []byte) {
	read := 0
	need := len(b)

	for read < need {
		val := rndrWord()
		read = rng.Fill(b, read, uint32(val))
		read = rng.Fill(b, read, uint32(val>>32))
	}
}

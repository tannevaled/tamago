// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

// These tests run on the target, for instance on QEMU virt:
//
//	GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm64 \
//		go test -ldflags '-T 0x40210000 -R 0x1000' \
//		-exec 'tamagoexec --cpu max,cortex-a72' ./arm64/
//
// The CPU model decides the outcome, `-cpu max` implements FEAT_RNG while
// cortex-a72 does not: TestGetRandomData runs under the former,
// TestFeaturesRNDRAbsent under the latter, and the binary runs under both.
package arm64_test

import (
	"bytes"
	"testing"

	"github.com/usbarmory/tamago/arm64"
	"github.com/usbarmory/tamago/board/qemu/virt"
)

func rndrField() uint64 {
	return (arm64.ReadISAR0() >> 60) & 0xf
}

func TestFeaturesRNDR(t *testing.T) {
	if got, want := virt.ARM64.Features().RNDR, rndrField() != 0; got != want {
		t.Fatalf("Features().RNDR = %v, ID_AA64ISAR0_EL1.RNDR = %#x", got, rndrField())
	}
}

func TestGetRandomData(t *testing.T) {
	if !virt.ARM64.Features().RNDR {
		t.Skip("FEAT_RNG not implemented, see TestFeaturesRNDRAbsent")
	}

	// lengths on and off the 4 and 8 byte granules, the byte after the
	// buffer is never written
	for _, n := range []int{0, 1, 3, 4, 7, 8, 9, 16, 33} {
		buf := make([]byte, n+1)
		arm64.GetRandomData(buf[:n])

		if buf[n] != 0 {
			t.Fatalf("length %d: wrote past the buffer", n)
		}
	}

	a, b := make([]byte, 33), make([]byte, 33)

	arm64.GetRandomData(a)
	arm64.GetRandomData(b)

	if bytes.Equal(a, b) || bytes.Equal(a, make([]byte, len(a))) {
		t.Fatalf("RNDR output is not random: %x %x", a, b)
	}

	// the tail beyond the last full word is filled too
	zeros := 0

	for i := 0; i < 64; i++ {
		tail := make([]byte, 9)
		arm64.GetRandomData(tail)

		if tail[8] == 0 {
			zeros++
		}
	}

	if zeros > 8 {
		t.Fatalf("last byte of a 9 byte buffer is zero %d/64 times", zeros)
	}

	// the CI requires this line on the max leg: a skip must not pass there
	println("RNDR-EXERCISED")
}

// TestRNDRSeedsDRBG fails if InitRNG, which runs before CPU.Init, does not see
// FEAT_RNG: the seed is then only the counter.
func TestRNDRSeedsDRBG(t *testing.T) {
	if rndrField() == 0 {
		if virt.SeededFromRNDR() {
			t.Fatal("seeded from RNDR on a CPU without FEAT_RNG")
		}

		t.Skip("FEAT_RNG not implemented")
	}

	if !virt.SeededFromRNDR() {
		t.Fatal("FEAT_RNG implemented but InitRNG did not seed from RNDR")
	}

	// the CI requires this line on the max leg: a skip must not pass there
	println("RNDR-SEEDED")
}

// TestRetryRNDR pins the retry bound: the last allowed attempt succeeds, one
// more failure panics after exactly RNDRRetries reads.
func TestRetryRNDR(t *testing.T) {
	calls := 0
	failUntil := func(n int) func() (uint64, bool) {
		calls = 0
		return func() (uint64, bool) {
			calls++
			return 42, calls >= n
		}
	}

	if got := arm64.RetryRNDR(failUntil(arm64.RNDRRetries)); got != 42 || calls != arm64.RNDRRetries {
		t.Fatalf("got %d after %d reads, want 42 after %d", got, calls, arm64.RNDRRetries)
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("no panic after RNDRRetries failures")
			}
		}()

		arm64.RetryRNDR(failUntil(arm64.RNDRRetries + 1))
	}()

	if calls != arm64.RNDRRetries {
		t.Fatalf("%d reads before the panic, want %d", calls, arm64.RNDRRetries)
	}
}

func TestFeaturesRNDRAbsent(t *testing.T) {
	if virt.ARM64.Features().RNDR {
		t.Skip("FEAT_RNG implemented, see TestGetRandomData")
	}

	if rndrField() != 0 {
		t.Fatalf("Features().RNDR = false, ID_AA64ISAR0_EL1.RNDR = %#x", rndrField())
	}
}

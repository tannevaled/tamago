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
// cortex-a72 does not: TestRNDR runs under the former, TestRNDRAbsent under
// the latter, and the binary runs under both.
package arm64_test

import (
	"bytes"
	"testing"

	"github.com/usbarmory/tamago/arm64"

	_ "github.com/usbarmory/tamago/board/qemu/virt"
)

func rndrField() uint64 {
	return (arm64.ReadISAR0() >> 60) & 0xf
}

func TestHasRNDR(t *testing.T) {
	if got, want := arm64.HasRNDR(), rndrField() != 0; got != want {
		t.Fatalf("HasRNDR() = %v, ID_AA64ISAR0_EL1.RNDR = %#x", got, rndrField())
	}
}

func TestRNDR(t *testing.T) {
	if !arm64.HasRNDR() {
		t.Skip("FEAT_RNG not implemented, see TestRNDRAbsent")
	}

	// lengths on and off the 8 byte granule
	for _, n := range []int{0, 1, 7, 8, 9, 16, 33} {
		buf := make([]byte, n)

		if !arm64.RNDR(buf) {
			t.Fatalf("RNDR(%d bytes) = false", n)
		}
	}

	a, b := make([]byte, 33), make([]byte, 33)

	if !arm64.RNDR(a) || !arm64.RNDR(b) {
		t.Fatal("RNDR failed")
	}

	if bytes.Equal(a, b) || bytes.Equal(a, make([]byte, len(a))) {
		t.Fatalf("RNDR output is not random: %x %x", a, b)
	}

	// the tail beyond the last full word is filled too
	zeros := 0

	for i := 0; i < 64; i++ {
		tail := make([]byte, 9)

		if !arm64.RNDR(tail) {
			t.Fatal("RNDR failed")
		}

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

// failing returns a read that fails n times, then succeeds with increasing
// words, and the number of calls made.
func failing(n int) (func() (uint64, bool), *int) {
	calls := 0

	return func() (uint64, bool) {
		calls++

		if calls <= n {
			return 0, false
		}

		return uint64(calls), true
	}, &calls
}

func TestFillRNDRRetries(t *testing.T) {
	read, _ := failing(1 << 30)

	if arm64.FillRNDR(make([]byte, 8), read) {
		t.Fatal("fillRNDR succeeded with a read that always fails")
	}

	// 15 failures then success: within the 16 tries
	read, calls := failing(15)
	buf := make([]byte, 8)

	if !arm64.FillRNDR(buf, read) || *calls != 16 || buf[0] != 16 {
		t.Fatalf("15 failures: calls %d, buf %x", *calls, buf)
	}

	// 16 failures: out of tries
	read, calls = failing(16)

	if arm64.FillRNDR(make([]byte, 8), read) || *calls != 16 {
		t.Fatalf("16 failures: calls %d", *calls)
	}

	// each word has its own tries
	calls2 := 0

	if !arm64.FillRNDR(make([]byte, 24), func() (uint64, bool) {
		calls2++

		return 1, calls2%16 == 0
	}) || calls2 != 48 {
		t.Fatalf("per word retries: %d calls", calls2)
	}
}

func TestFillRNDRLength(t *testing.T) {
	for _, n := range []int{0, 1, 7, 9, 17} {
		read, _ := failing(0)
		buf := make([]byte, n+1)

		if !arm64.FillRNDR(buf[:n], read) {
			t.Fatalf("length %d failed", n)
		}

		// word k is k+1 little endian, the byte after buf[:n] is untouched
		for i := 0; i < n; i++ {
			want := byte(0)

			if i%8 == 0 {
				want = byte(i/8 + 1)
			}

			if buf[i] != want {
				t.Fatalf("length %d: buf[%d] = %d, want %d", n, i, buf[i], want)
			}
		}

		if buf[n] != 0 {
			t.Fatalf("length %d: wrote past the buffer", n)
		}
	}
}

func TestRNDRAbsent(t *testing.T) {
	if arm64.HasRNDR() {
		t.Skip("FEAT_RNG implemented, see TestRNDR")
	}

	buf := []byte{1, 2, 3}

	if arm64.RNDR(buf) {
		t.Fatal("RNDR() = true without FEAT_RNG")
	}
}

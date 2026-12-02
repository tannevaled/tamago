// ARM PrimeCell UART (PL011) driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64 && pl011hooks

// These tests need a runner that plays the host side of the receive path: the
// guest prints a marker on the console and the runner answers on the same
// serial line. Without one they fail after a timeout, hence the build tag, a
// default `go test` does not compile them.
//
// The host must answer each marker as it appears on the console: send the
// character 'A' after RXREADY, send a serial break after BREAKREADY. In the
// default order, i.e. without -shuffle, Go runs TestRx before TestRxBreak
// (source order), so a runner that handles markers in sequence must be given
// them in that order, for instance with tamagoexec:
//
//	GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm64 \
//		go test -tags pl011hooks -ldflags '-T 0x40210000 -R 0x1000' \
//		-exec 'tamagoexec --on RXREADY=send:A --on BREAKREADY=break' \
//		./soc/arm/pl011/
//
// Each test initializes the UART and prints its own marker, a runner that
// only answers one marker only passes its test.
package pl011_test

import (
	"testing"
	"time"

	"github.com/usbarmory/tamago/board/qemu/virt"
	"github.com/usbarmory/tamago/internal/reg"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

func waitRx(t *testing.T) {
	t.Helper()

	start := time.Now()

	for reg.Get(virt.UART0.Base+pl011.UARTFR, pl011.UARTFR_RXFE) {
		if time.Since(start) > 10*time.Second {
			t.Fatal("nothing received from the host")
		}
	}
}

func TestRx(t *testing.T) {
	virt.UART0.Init()
	virt.UART0.Write([]byte("RXREADY\n"))

	waitRx(t)

	c, valid := virt.UART0.Rx()

	if !valid || c != 'A' {
		t.Fatalf("Rx() = %#x, %v, want 'A', true", c, valid)
	}

	if c, valid = virt.UART0.Rx(); valid {
		t.Fatalf("Rx() = %#x, true once drained", c)
	}
}

func TestRxBreak(t *testing.T) {
	virt.UART0.Init()
	virt.UART0.Write([]byte("BREAKREADY\n"))

	waitRx(t)

	// a break is received as a character with the BE error bit set, it
	// must be dropped
	if c, valid := virt.UART0.Rx(); valid {
		t.Fatalf("Rx() = %#x, true for a break", c)
	}

	if !reg.Get(virt.UART0.Base+pl011.UARTFR, pl011.UARTFR_RXFE) {
		// the break may be followed by a null character
		virt.UART0.Rx()
	}
}

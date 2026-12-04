// ARM PrimeCell UART (PL011) driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

// These tests run on the target, on the QEMU virt PL011, the host side of the
// receive tests is played by the runner through the markers the guest prints:
//
//	GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm64 \
//		go test -ldflags '-T 0x40210000 -R 0x1000' \
//		-exec 'tamagoexec --on RXREADY=send:A --on BREAKREADY=break' \
//		./soc/arm/pl011/
package pl011_test

import (
	"testing"
	"time"

	"github.com/usbarmory/tamago/board/qemu/virt"
	"github.com/usbarmory/tamago/internal/reg"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

// the receive tests depend on each other's marker order, which is the order of
// the runner flags: the console is the test's only channel to the host.
func waitRx(t *testing.T) {
	t.Helper()

	start := time.Now()

	for reg.Get(virt.UART0.Base+pl011.UARTFR, pl011.UARTFR_RXFE) {
		if time.Since(start) > 10*time.Second {
			t.Fatal("nothing received from the host")
		}
	}
}

func TestRxEmpty(t *testing.T) {
	virt.UART0.Init()

	if !reg.Get(virt.UART0.Base+pl011.UARTFR, pl011.UARTFR_RXFE) {
		t.Fatal("receive FIFO not empty")
	}

	// reading the data register of an empty FIFO returns zero, which must
	// not be taken for a received NUL
	if c, valid := virt.UART0.Rx(); valid {
		t.Fatalf("Rx() = %#x, true on an empty FIFO", c)
	}
}

// TestReadBounds: an empty buffer must never be indexed, and nothing is read
// from an empty FIFO.
func TestReadBounds(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Read indexed past its buffer: %v", r)
		}
	}()

	if n, err := virt.UART0.Read(nil); n != 0 || err != nil {
		t.Fatalf("Read(nil) = %d, %v", n, err)
	}

	if n, err := virt.UART0.Read(make([]byte, 4)); n != 0 || err != nil {
		t.Fatalf("Read on an empty FIFO = %d, %v", n, err)
	}
}

func TestRx(t *testing.T) {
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

func TestTx(t *testing.T) {
	// the runner reads the console, the test binary's own output goes
	// through the same path
	n, err := virt.UART0.Write([]byte("tx ok\n"))

	if n != 6 || err != nil {
		t.Fatalf("Write() = %d, %v", n, err)
	}
}

func TestInitZeroBase(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Init on an instance without Base did not panic")
		}
	}()

	(&pl011.PL011{}).Init()
}

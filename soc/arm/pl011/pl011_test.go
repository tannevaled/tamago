// ARM PrimeCell UART (PL011) driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

// These tests run on the target, on the QEMU virt PL011, through any runner
// able to boot a GOOS=tamago test binary and report its result:
//
//	GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm64 \
//		go test -c -ldflags '-T 0x40210000 -R 0x1000' ./soc/arm/pl011/
//
// None of them needs input from the host, the tests that do are in
// pl011_hooks_test.go behind the pl011hooks build tag. Each test initializes
// the UART itself, they can run alone and in any order.
package pl011_test

import (
	"testing"

	"github.com/usbarmory/tamago/board/qemu/virt"
	"github.com/usbarmory/tamago/internal/reg"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

func TestRxEmpty(t *testing.T) {
	virt.UART0.Init()

	if !reg.Get(virt.UART0.Base+pl011.UARTFR, pl011.UARTFR_RXFE) {
		t.Fatal("receive FIFO not empty")
	}

	// an empty FIFO has nothing valid to return, Rx reports it without
	// reading the data register
	if c, valid := virt.UART0.Rx(); valid {
		t.Fatalf("Rx() = %#x, true on an empty FIFO", c)
	}
}

// TestReadBounds: an empty buffer must never be indexed, and nothing is read
// from an empty FIFO.
func TestReadBounds(t *testing.T) {
	virt.UART0.Init()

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

func TestTx(t *testing.T) {
	virt.UART0.Init()

	// the test binary's own output goes through the same path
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

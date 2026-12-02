// ARM PrimeCell UART (PL011) driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

package pl011_test

import (
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/usbarmory/tamago/board/qemu/virt"
	"github.com/usbarmory/tamago/internal/reg"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

const (
	uartcrLBE = 7 // Loopback enable

	wantCR  = 1<<pl011.UARTCR_UARTEN | 1<<pl011.UARTCR_TXE | 1<<pl011.UARTCR_RXE
	wantLCR = 0b11<<pl011.UARTLCR_H_WLEN | 1<<pl011.UARTLCR_H_FEN
)

// TestInitFlushesFIFOs: a character received before Init must not survive it.
// Without the FEN toggle in Init it would stay in the receive FIFO.
func TestInitFlushesFIFOs(t *testing.T) {
	virt.UART0.Init()
	reg.Set(virt.UART0.Base+pl011.UARTCR, uartcrLBE)

	defer virt.UART0.Init()

	virt.UART0.Tx('x')

	if reg.Get(virt.UART0.Base+pl011.UARTFR, pl011.UARTFR_RXFE) {
		t.Fatal("loopback did not fill the receive FIFO")
	}

	virt.UART0.Init()

	if c, valid := virt.UART0.Rx(); valid {
		t.Fatalf("Rx() = %#x, true after Init, FIFO not flushed", c)
	}

	if reg.Get(virt.UART0.Base+pl011.UARTCR, uartcrLBE) {
		t.Fatal("loopback still enabled after Init")
	}
}

// fakeUART returns a UART instance on a register block in guest RAM, QEMU
// never sets BUSY so its wait cannot be exercised on the real model.
func fakeUART(t *testing.T) (hw *pl011.PL011, keep *[16]uint32) {
	t.Helper()

	keep = new([16]uint32)
	addr := uintptr(unsafe.Pointer(keep))

	if uintptr(uint32(addr)) != addr {
		t.Skipf("register block at %#x does not fit in 32 bits", addr)
	}

	return &pl011.PL011{Base: uint32(addr)}, keep
}

// TestInitWaitsForBusy: an enabled transmitter must be drained before Init
// disables the UART.
func TestInitWaitsForBusy(t *testing.T) {
	hw, keep := fakeUART(t)
	defer runtime.KeepAlive(keep)

	reg.Write(hw.Base+pl011.UARTCR, 1<<pl011.UARTCR_UARTEN|1<<pl011.UARTCR_TXE)
	reg.Set(hw.Base+pl011.UARTFR, pl011.UARTFR_BUSY)

	done := make(chan struct{})

	go func() {
		hw.Init()
		close(done)
	}()

	for i := 0; i < 100; i++ {
		runtime.Gosched()

		select {
		case <-done:
			t.Fatal("Init returned while the UART was busy")
		default:
		}
	}

	reg.Clear(hw.Base+pl011.UARTFR, pl011.UARTFR_BUSY)
	<-done

	checkInit(t, hw)
}

// TestInitDrainTimeout: BUSY may never clear (CTS deasserted), Init must give
// up after DrainTimeout and still program the UART.
func TestInitDrainTimeout(t *testing.T) {
	hw, keep := fakeUART(t)
	defer runtime.KeepAlive(keep)

	reg.Write(hw.Base+pl011.UARTCR, 1<<pl011.UARTCR_UARTEN|1<<pl011.UARTCR_TXE)
	reg.Set(hw.Base+pl011.UARTFR, pl011.UARTFR_BUSY)

	returned := make(chan time.Duration, 1)
	start := time.Now()

	go func() {
		hw.Init()
		returned <- time.Since(start)
	}()

	select {
	case d := <-returned:
		if d < pl011.DrainTimeout {
			t.Fatalf("Init returned after %v, before DrainTimeout", d)
		}
	case <-time.After(10 * pl011.DrainTimeout):
		reg.Clear(hw.Base+pl011.UARTFR, pl011.UARTFR_BUSY)
		<-returned
		t.Fatal("Init still waiting on BUSY after 10 * DrainTimeout")
	}

	checkInit(t, hw)
}

// TestInitDisabledDoesNotWait: with the UART disabled BUSY never clears if the
// transmit FIFO is not empty, Init must not wait for it.
func TestInitDisabledDoesNotWait(t *testing.T) {
	hw, keep := fakeUART(t)
	defer runtime.KeepAlive(keep)

	for _, cr := range []uint32{
		0,
		1 << pl011.UARTCR_UARTEN, // no transmitter
		1 << pl011.UARTCR_TXE,    // UART disabled
		1<<pl011.UARTCR_TXE | 1<<pl011.UARTCR_RXE, // UART disabled
	} {
		reg.Write(hw.Base+pl011.UARTCR, cr)
		reg.Set(hw.Base+pl011.UARTFR, pl011.UARTFR_BUSY)

		done := make(chan struct{})

		go func() {
			hw.Init()
			close(done)
		}()

		for i := 0; i < 100; i++ {
			runtime.Gosched()
		}

		select {
		case <-done:
		default:
			reg.Clear(hw.Base+pl011.UARTFR, pl011.UARTFR_BUSY)
			<-done
			t.Fatalf("Init waited on BUSY with UARTCR %#x", cr)
		}

		checkInit(t, hw)
	}
}

func checkInit(t *testing.T, hw *pl011.PL011) {
	t.Helper()

	if cr := reg.Read(hw.Base + pl011.UARTCR); cr != wantCR {
		t.Fatalf("UARTCR = %#x, want %#x", cr, uint32(wantCR))
	}

	if lcr := reg.Read(hw.Base + pl011.UARTLCR_H); lcr != wantLCR {
		t.Fatalf("UARTLCR_H = %#x, want %#x", lcr, uint32(wantLCR))
	}
}

// Arm PrimeCell PL011 UART driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package pl011 implements a polled driver for the Arm PrimeCell UART (PL011),
// such as the console found on the QEMU ARM64 `virt` machine.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm64` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package pl011

import (
	"runtime"

	"github.com/usbarmory/tamago/internal/reg"
)

// PL011 registers
// (Arm PrimeCell UART (PL011) Technical Reference Manual, 3.3 Register
// summary).
const (
	// Data Register
	UARTDR = 0x000
	// Flag Register
	UARTFR = 0x018

	UARTFR_TXFF = 5 // Transmit FIFO full
	UARTFR_RXFE = 4 // Receive FIFO empty
)

// PL011 represents a UART instance.
type PL011 struct {
	// Base register address
	Base uint32
}

// Tx transmits a single character to the serial port.
//
// The PL011 emulated by QEMU is usable out of reset, no baud rate or line
// control configuration is performed by this driver.
func (hw *PL011) Tx(c byte) {
	for reg.Get(hw.Base+UARTFR, UARTFR_TXFF) {
		// wait for room in the transmit FIFO
	}

	reg.Write(hw.Base+UARTDR, uint32(c))
}

// Rx receives a single character from the serial port, the second return value
// indicates whether a character was available.
func (hw *PL011) Rx() (c byte, valid bool) {
	if reg.Get(hw.Base+UARTFR, UARTFR_RXFE) {
		return
	}

	return byte(reg.Read(hw.Base + UARTDR)), true
}

// Write transmits the argument buffer to the serial port.
func (hw *PL011) Write(buf []byte) (n int, _ error) {
	for _, c := range buf {
		hw.Tx(c)
	}

	return len(buf), nil
}

// Read receives the available bytes from the serial port into the argument
// buffer.
func (hw *PL011) Read(buf []byte) (n int, _ error) {
	var valid bool

	for n < len(buf) {
		buf[n], valid = hw.Rx()

		if !valid {
			if n == 0 {
				runtime.Gosched()
			}

			break
		}

		n++
	}

	return
}

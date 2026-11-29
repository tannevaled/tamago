// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkprintk

package virt

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/internal/reg"
)

// Arm PL011 UART registers
// (Arm PrimeCell UART (PL011) Technical Reference Manual, 3.3 Register summary).
const (
	// Data Register
	UARTDR = UART0_BASE + 0x000
	// Flag Register
	UARTFR = UART0_BASE + 0x018

	// UARTFR transmit FIFO full
	UARTFR_TXFF = 5
)

// The PL011 emulated by QEMU is usable out of reset, no baud rate or line
// control configuration is needed for transmission.
//
//go:linkname printk runtime/goos.Printk
func printk(c byte) {
	for reg.Get(UARTFR, UARTFR_TXFF) {
	}

	reg.Write(UARTDR, uint32(c))
}

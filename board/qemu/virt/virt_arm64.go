// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package virt provides hardware initialization, automatically on import, for
// the QEMU ARM64 `virt` machine.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm64` as
// supported by the TamaGo framework for bare metal Go on ARM64 SoCs, see
// https://github.com/usbarmory/tamago.
package virt

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/arm64"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

// QEMU `virt` memory map
// (QEMU hw/arm/virt.c, base_memmap).
const (
	// RAM base address, QEMU places the device tree blob at its start
	// when booting a kernel image.
	RAM_BASE = 0x40000000

	// RAM start as seen by tamago, the first 2MB (one MMU block) are left
	// out as tamago writes its exception vector table and page tables at
	// the start of its RAM region, which would overwrite the device tree
	// blob.
	RAM_START = RAM_BASE + 0x200000

	// PL011 UART0 base address
	UART0_BASE = 0x09000000
)

//go:linkname ramStackOffset runtime/goos.RamStackOffset
var ramStackOffset uint64 = 0x100

// Peripheral instances
var (
	// ARM64 core
	ARM64 = &arm64.CPU{
		// required before Init()
		TimerOffset: 1,
	}

	// UART0 is the PL011 serial console
	UART0 = &pl011.PL011{
		Base: UART0_BASE,
	}
)

// Init takes care of the lower level initialization triggered early in runtime
// setup (post World start).
//
//go:linkname Init runtime/goos.Hwinit1
func Init() {
	ARM64.Init()
	ARM64.EnableCache()
	UART0.Init()

	// The generic timer frequency is already set by QEMU in CNTFRQ_EL0,
	// there is no system counter to configure.
	ARM64.InitGenericTimers(0, 0)
}

//go:linkname nanotime runtime/goos.Nanotime
func nanotime() int64 {
	// The runtime calls nanotime before Hwinit1 ([Init]), when the timer
	// multiplier is not yet set, so the timers are initialized lazily here
	// (same approach as the ls3a5000 SoC package, see ls3a5000.go).
	if ARM64.TimerMultiplier == 0 {
		ARM64.InitGenericTimers(0, 0)
	}

	return ARM64.GetTime()
}

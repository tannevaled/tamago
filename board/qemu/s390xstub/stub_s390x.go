// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package s390xstub

import (
	"encoding/binary"
	"runtime/goos"
	_ "unsafe"

	"github.com/usbarmory/tamago/internal/rng"
)

// tod0 is the TOD clock value captured by hwinit0.
var tod0 uint64

// Memory layout: the guest has RAM at physical address 0, the image is loaded
// by the s390-ccw-virtio IPL at 0x10000.
//
//go:linkname ramStart runtime/goos.RamStart
var ramStart uint = 0

// ramSize is stored by cpuinit, from SCLP Read SCP Info, before the runtime
// starts.
//
//go:linkname ramSize runtime/goos.RamSize
var ramSize uint

//go:linkname ramStackOffset runtime/goos.RamStackOffset
var ramStackOffset uint = 0x100

// defined in stub_s390x.s
func stck() uint64
func sclpWrite(c byte)
func shutdown(code int32)

// hwinit0 captures the TOD clock and installs goos.Exit, so that any exit,
// including a runtime throw or CPU check before hwinit1, stops the machine
// instead of spinning. Nothing may allocate before World start.
//
//go:linkname hwinit0 runtime/goos.Hwinit0
//go:nosplit
func hwinit0() {
	tod0 = stck()
	goos.Exit = shutdown
}

// nanotime returns the time since hwinit0 in nanoseconds: TOD bit 51 is 1us,
// so ns = d * 1000 / 4096 = d * 125 >> 9.
//
//go:linkname nanotime runtime/goos.Nanotime
//go:nosplit
func nanotime() int64 {
	return int64(((stck() - tod0) * 125) >> 9)
}

// printk writes one character to the SCLP ASCII console.
//
//go:linkname printk runtime/goos.Printk
//go:nosplit
func printk(c byte) {
	sclpWrite(c)
}

//go:linkname hwinit1 runtime/goos.Hwinit1
func hwinit1() {
}

// initRNG seeds a DRBG with the TOD clock: no entropy source is wired in this
// stub, the output is unsuitable for secure random number generation.
//
//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	drbg := &rng.DRBG{}
	// tod0 goes through a local: a direct byte-reversed load of a global
	// (MOVDBR sym(SB)) is not encodable by the s390x assembler.
	seed := uint64(nanotime())
	seed ^= tod0 + 1
	binary.LittleEndian.PutUint64(drbg.Seed[:], seed)
	rng.GetRandomDataFn = drbg.GetRandomData
}

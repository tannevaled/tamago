// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

// entryEL is the exception level (CurrentEL[3:2]) the core was at when
// cpuinit started, before any ERET, it is written by init.s. The initial
// value is not zero so that the variable lives in initialized data and a
// build that does not run init.s (linkcpuinit) reads as unrecorded.
var entryEL uint64 = 0xff

// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build keepmmu

package arm64

// SCTLR_EL1 bits cleared on entry: A
const sctlrClear = 1 << 1

// keepMMU is non-zero when the firmware MMU is kept, in which case cpuinit
// only supports entry at EL1 (see init.s).
const keepMMU = 1

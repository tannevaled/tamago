// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !keepmmu

package arm64

// SCTLR_EL1 bits cleared on entry: A, M
const sctlrClear = 1<<1 | 1<<0

// keepMMU is non-zero when the firmware MMU is kept, see init_keepmmu.go.
const keepMMU = 0

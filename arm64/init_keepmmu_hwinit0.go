// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build keepmmu && !linkhwinit0

package arm64

import (
	_ "unsafe"
)

// Init takes care of the lower level initialization triggered before runtime
// setup (pre World start), the MMU and translation tables set up by firmware
// are retained.
//
//go:linkname Init runtime/goos.Hwinit0
func Init() {
	fp_enable()
}

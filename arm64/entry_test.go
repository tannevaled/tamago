// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

package arm64_test

import (
	"testing"

	"github.com/usbarmory/tamago/arm64"

	_ "github.com/usbarmory/tamago/board/qemu/virt"
)

// TestEntryEL prints the exception level the guest was entered at, as
// recorded by init.s before any ERET. CI requires ENTRY-EL1 on the legs that
// run at EL1 and ENTRY-EL2 on those that run with virtualization=on (tamagoexec
// --el2), so that an EL2 leg that silently boots at EL1 goes red.
func TestEntryEL(t *testing.T) {
	el := arm64.EntryEL()

	if el < 1 || el > 3 {
		t.Fatalf("entry exception level %#x was not recorded by init.s", el)
	}

	println("ENTRY-EL" + string(rune('0'+el)))
}

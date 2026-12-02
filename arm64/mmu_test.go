// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago && arm64

// These tests run on the target, see rndr_test.go.
package arm64_test

import (
	"strings"
	"testing"

	"github.com/usbarmory/tamago/arm64"

	_ "github.com/usbarmory/tamago/board/qemu/virt"
)

func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()

	defer func() {
		r := recover()

		if r == nil {
			t.Fatalf("%s: no panic on translation tables not set up by this package", name)
		}

		msg, ok := r.(string)

		if !ok || !strings.Contains(msg, name) || !strings.Contains(msg, "keepmmu") {
			t.Fatalf("%s: unexpected panic value %v", name, r)
		}
	}()

	fn()
}

// A zero-value mmu (keepmmu build tag) must be refused, rather than computing
// descriptor addresses from a zero RAM start and writing to them.
func TestMMUZeroValueRefused(t *testing.T) {
	for _, cpu := range []*arm64.CPU{arm64.NewCPUZeroMMU(), arm64.NewCPUNilMMU()} {
		mustPanic(t, "ConfigureMMU", func() {
			cpu.ConfigureMMU(0x40000000, 0x40200000, 0, 0)
		})

		mustPanic(t, "SetAttributes", func() {
			cpu.SetAttributes(0x40000000, 0x40200000, 0)
		})
	}
}

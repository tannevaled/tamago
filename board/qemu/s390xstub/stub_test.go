// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package s390xstub_test

import (
	"bytes"
	"context"
	"debug/elf"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	linuxEntryA = 0x10000 // QEMU hw/s390x/ipl.c:221-239 treats these entries as
	linuxEntryB = 0x800   // a Linux kernel and patches the image
	sccbEnd     = 0x9000  // SCCB scratch page 0x8000-0x8fff, see stub_s390x.s
)

// build compiles board/qemu/s390xstub/hello with the tamago-go fork named by
// TAMAGO_GO (its bin/go), for GOOS=tamago GOARCH=s390x. The tests skip
// without it.
func build(t *testing.T, mode string) string {
	t.Helper()

	goBin := os.Getenv("TAMAGO_GO")
	if goBin == "" {
		t.Skip("TAMAGO_GO (the tamago-go fork's bin/go) is not set")
	}

	out := filepath.Join(t.TempDir(), "hello-"+mode+".elf")
	ldflags := "-E _rt0_s390x_tamago"
	if mode != "" {
		ldflags += " -X main.mode=" + mode
	}

	cmd := exec.Command(goBin, "build", "-ldflags", ldflags, "-o", out, "./board/qemu/s390xstub/hello")
	cmd.Dir = filepath.Join("..", "..", "..")
	// go test exports its own GOROOT, which would shadow the fork's.
	cmd.Env = append(cmd.Environ(),
		"GOROOT="+filepath.Dir(filepath.Dir(goBin)),
		"GOOS=tamago", "GOARCH=s390x", "GOOSPKG=github.com/usbarmory/tamago",
		"GOFLAGS=-mod=mod", "CGO_ENABLED=0")

	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}

	return out
}

// TestLinkLayout checks that the entry is none of the two addresses at which
// QEMU patches the image and that no segment touches the lowcore or the SCCB.
func TestLinkLayout(t *testing.T) {
	f, err := elf.Open(build(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if f.Machine != elf.EM_S390 || f.Class != elf.ELFCLASS64 {
		t.Fatalf("not an s390x ELF64: %v %v", f.Machine, f.Class)
	}
	if f.Entry == linuxEntryA || f.Entry == linuxEntryB {
		t.Fatalf("entry %#x is a QEMU Linux-kernel magic address", f.Entry)
	}
	if f.Entry < sccbEnd {
		t.Fatalf("entry %#x below the SCCB page", f.Entry)
	}
	t.Logf("entry %#x", f.Entry)

	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD {
			continue
		}
		t.Logf("PT_LOAD paddr %#x-%#x", p.Paddr, p.Paddr+p.Memsz)
		if p.Paddr < sccbEnd {
			t.Errorf("segment at %#x overlaps the lowcore or the SCCB", p.Paddr)
		}
	}
}

// TestBoot runs the image under QEMU TCG with -action panic=exit-failure and
// checks QEMU's own exit status, which is the only verdict a runner that
// does not parse the output sees.
func TestBoot(t *testing.T) {
	qemu, err := exec.LookPath("qemu-system-s390x")
	if err != nil {
		t.Skip("qemu-system-s390x not installed")
	}

	for _, tc := range []struct {
		name string
		mode string
		args []string // appended to the default arguments, overriding -cpu/-m
		wait string   // disabled-wait address QEMU reports; "" = clean exit 0
		line string   // must be on the console
	}{
		{"exit0", "", nil, "", "PASS\n"},
		{"signal", "signal", nil, "", "SIGNAL-RECEIVED\n"},
		{"exit3", "exit3", nil, "0x1003", "exiting with code 3\n"},
		{"panic", "panic", nil, "0x1002", "assignment to entry in nil map"},
		{"vx-off", "", []string{"-cpu", "qemu,vx=off"}, "0x1001", "no vector facility"},
		{"ram-64M", "", []string{"-m", "64M"}, "", "PASS\n"},
		{"ram-8M", "", []string{"-m", "8M"}, "0xbad7", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			elfPath := build(t, tc.mode)

			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			args := []string{"-M", "s390-ccw-virtio", "-cpu", "qemu", "-m", "128M",
				"-display", "none", "-monitor", "none", "-serial", "stdio",
				"-action", "panic=exit-failure",
				"-d", "guest_errors"} // reports the disabled-wait PSW on stderr
			args = append(args, tc.args...)
			args = append(args, "-kernel", elfPath)

			var out, stderr bytes.Buffer
			cmd := exec.CommandContext(ctx, qemu, args...)
			cmd.Stdout = &out
			cmd.Stderr = &stderr
			err := cmd.Run()

			if ctx.Err() != nil {
				t.Fatalf("timeout (the guest spins)\n%s", out.String())
			}

			code := 0
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				code = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}

			t.Logf("qemu exit status %d", code)

			if tc.wait == "" {
				if code != 0 || strings.Contains(stderr.String(), "disabled-wait") {
					t.Errorf("exit status %d, want a clean 0\n%s%s", code, out.String(), stderr.String())
				}
			} else {
				if code == 0 {
					t.Errorf("exit status 0 for a failure\n%s", out.String())
				}
				// the PSW line ends with the 64-bit address, zero-padded
				want := "PSW: 0x0002000180000000 0x" + strings.Repeat("0", 16-len(tc.wait[2:])) + tc.wait[2:]
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr lacks %q:\n%s", want, stderr.String())
				}
			}
			if !strings.Contains(out.String(), tc.line) {
				t.Errorf("console lacks %q:\n%s", tc.line, out.String())
			}
		})
	}
}

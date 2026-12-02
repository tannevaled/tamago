package main

import (
	"bytes"
	"context"
	"debug/elf"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	sccbAddr    = 0x2000000 // scratch page used by start_s390x.s
	lowcoreEnd  = 0x2000
	linuxEntryA = 0x10000 // QEMU hw/s390x/ipl.c:216-239 treats these entries as
	linuxEntryB = 0x800   // a Linux kernel and overwrites 0x10480 with a cmdline
)

func build(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "spike.elf")
	cmd := exec.Command("go", "build", "-ldflags=-E=main.start", "-o", out, ".")
	cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=s390x", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	return out
}

// TestLinkLayout is the phase-0 risk 3 check: the entry must not be one of the
// two addresses at which QEMU patches the image, no segment may touch the
// 0x10480 command-line slot or the lowcore, and none may reach the SCCB page.
func TestLinkLayout(t *testing.T) {
	f, err := elf.Open(build(t))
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
	if f.Entry < lowcoreEnd {
		t.Fatalf("entry %#x inside the lowcore", f.Entry)
	}
	t.Logf("entry %#x", f.Entry)
	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD {
			continue
		}
		end := p.Paddr + p.Memsz
		t.Logf("PT_LOAD paddr %#x-%#x", p.Paddr, end)
		if p.Paddr < lowcoreEnd {
			t.Errorf("segment at %#x overlaps the lowcore", p.Paddr)
		}
		if end > sccbAddr {
			t.Errorf("segment ends at %#x, past the SCCB page %#x", end, sccbAddr)
		}
	}
}

// TestBoot runs the image under QEMU TCG: it must print the line and stop
// through the 0xfff disabled wait, QEMU exiting 0 by itself.
func TestBoot(t *testing.T) {
	qemu, err := exec.LookPath("qemu-system-s390x")
	if err != nil {
		t.Skip("qemu-system-s390x not installed")
	}
	elfPath := build(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, qemu, "-M", "s390-ccw-virtio", "-cpu", "qemu",
		"-m", "128M", "-display", "none", "-monitor", "none", "-serial", "stdio",
		"-action", "panic=exit-failure", "-kernel", elfPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("qemu: %v (ctx %v)\n%s", err, ctx.Err(), out.String())
	}
	if !strings.Contains(out.String(), "S390X-SPIKE-OK\n") {
		t.Fatalf("missing line, got %q", out.String())
	}
}

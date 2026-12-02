package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBuildFailureIsReported(t *testing.T) {
	if _, err := build(t.TempDir(), t.TempDir(), 0); err == nil {
		t.Fatal("build of a directory with no Go package succeeded")
	}
}

func TestBuildAndRun(t *testing.T) {
	if _, err := exec.LookPath("qemu-system-s390x"); err != nil {
		t.Skip("qemu-system-s390x not installed")
	}
	path, err := build("../..", t.TempDir(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	first, total, out, err := run(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "S390X-SPIKE-OK\n") {
		t.Fatalf("output %q", out)
	}
	if first <= 0 || total < first {
		t.Fatalf("first %v total %v", first, total)
	}
}

func TestRunWithoutQemu(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, _, _, err := run("x"); err == nil {
		t.Fatal("run succeeded without qemu")
	}
}

func TestStamperFirstByte(t *testing.T) {
	s := &stamper{start: time.Now().Add(-time.Hour)}
	if _, err := s.Write(nil); err != nil || s.first != 0 {
		t.Fatalf("empty write stamped: %v %v", err, s.first)
	}
	s.Write([]byte("a"))
	f := s.first
	if f < time.Hour {
		t.Fatalf("first byte not stamped: %v", f)
	}
	s.Write([]byte("b"))
	if s.first != f || s.buf.String() != "ab" {
		t.Fatalf("restamped or lost: %v %q", s.first, s.buf.String())
	}
}

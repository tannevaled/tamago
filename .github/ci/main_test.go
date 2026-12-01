package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTestArgs(t *testing.T) {
	a, err := testArgs("/x/tamagoexec", 1, "max")
	if err != nil || strings.Join(a, " ") != "test -ldflags -T 0x40210000 -R 0x1000 -exec /x/tamagoexec --cpu max ./arm64/" {
		t.Fatalf("EL1: %q, %v", a, err)
	}

	a, err = testArgs("/x/tamagoexec", 2, "neoverse-n1")
	if err != nil || a[4] != "/x/tamagoexec --cpu neoverse-n1 --el2" {
		t.Fatalf("EL2: %q, %v", a, err)
	}

	for _, bad := range []struct {
		el  int
		cpu string
	}{{0, "max"}, {3, "max"}, {1, ""}, {1, "a,b"}, {1, "a b"}} {
		if _, err := testArgs("x", bad.el, bad.cpu); err == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
}

func TestFmtCheck(t *testing.T) {
	if _, err := exec.LookPath("gofmt"); err != nil {
		t.Skip(err)
	}

	dir := t.TempDir()
	f := filepath.Join(dir, "a.go")

	if err := os.WriteFile(f, []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := fmtCheck(&bytes.Buffer{}, dir); err != nil {
		t.Fatalf("formatted: %v", err)
	}

	if err := os.WriteFile(f, []byte("package a\nvar   x = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := fmtCheck(&bytes.Buffer{}, dir); err == nil || !strings.Contains(err.Error(), "a.go") {
		t.Fatalf("unformatted: %v", err)
	}
}

func TestFmtCheckGofmtFails(t *testing.T) {
	if _, err := exec.LookPath("gofmt"); err != nil {
		t.Skip(err)
	}

	if err := fmtCheck(&bytes.Buffer{}, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("a gofmt that cannot run is a pass")
	}
}

// fakeGo puts a go on the PATH that records its arguments in the returned
// file: it exits RC (default 0), `go tool` prints a path and exits TOOLRC.
func fakeGo(t *testing.T) string {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("shell script")
	}

	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\n" +
		"case \"$*\" in\n" +
		"tool*) echo /x/tamagoexec; exit ${TOOLRC:-0};;\n" +
		"esac\nexit ${RC:-0}\n"

	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	return log
}

func TestCommandsThroughGo(t *testing.T) {
	log := fakeGo(t)
	repo := t.TempDir()
	var out bytes.Buffer

	// a flag the command does not know is an error, whatever go says
	if err := realMain(&out, repo, []string{"test", "-bad"}); err == nil {
		t.Fatal("bad flag accepted")
	}

	for _, args := range [][]string{
		{"test"}, {"test", "-el", "2", "-cpu", "max"},
	} {
		if err := realMain(&out, repo, args); err != nil {
			t.Fatalf("%q: %v", args, err)
		}
	}

	b, _ := os.ReadFile(log)
	for _, want := range []string{"tool -n tamagoexec", "--cpu max --el2", "--cpu cortex-a72 ./arm64/"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no %q in go's calls:\n%s", want, b)
		}
	}
}

func TestGoFailuresAreErrors(t *testing.T) {
	fakeGo(t)

	repo := t.TempDir()

	for _, tc := range []struct {
		env  string
		args []string
	}{
		{"RC", []string{"test"}},
		{"TOOLRC", []string{"test"}},
	} {
		t.Run(tc.env+" "+tc.args[0], func(t *testing.T) {
			t.Setenv(tc.env, "1")

			if err := realMain(&bytes.Buffer{}, repo, tc.args); err == nil {
				t.Fatal("a failing go is a pass")
			}
		})
	}
}

func TestBadELStopsBeforeGoTest(t *testing.T) {
	log := fakeGo(t)

	err := realMain(&bytes.Buffer{}, t.TempDir(), []string{"test", "-el", "9"})
	if err == nil || !strings.Contains(err.Error(), "-el 9") {
		t.Fatalf("err %v", err)
	}

	if b, _ := os.ReadFile(log); strings.Contains(string(b), "-exec") {
		t.Fatalf("go test ran:\n%s", b)
	}
}

func TestExitCode(t *testing.T) {
	fakeGo(t)

	var out, errw bytes.Buffer

	if c := exitCode(&out, &errw, t.TempDir(), []string{"test"}); c != 0 || errw.Len() != 0 {
		t.Fatalf("exit %d, stderr %q", c, errw.String())
	}

	if c := exitCode(&out, &errw, t.TempDir(), []string{"nope"}); c != 1 || !strings.Contains(errw.String(), `ci: unknown command "nope"`) {
		t.Fatalf("exit %d, stderr %q", c, errw.String())
	}

	errw.Reset()

	if c := exitCode(&out, &errw, t.TempDir(), nil); c != 1 || !strings.Contains(errw.String(), "usage: ci") {
		t.Fatalf("exit %d, stderr %q", c, errw.String())
	}
}

func TestRealMainUsage(t *testing.T) {
	var out bytes.Buffer

	for _, a := range [][]string{nil, {"nope"}, {"test", "-el", "9"}, {"test", "-bad"}} {
		if err := realMain(&out, t.TempDir(), a); err == nil {
			t.Errorf("%q accepted", a)
		}
	}
}

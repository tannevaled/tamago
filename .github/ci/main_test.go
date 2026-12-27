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
	a, err := testArgs("/x/tamagoexec", 1, "max", "")
	if err != nil || strings.Join(a, " ") != "test -ldflags -T 0x40210000 -R 0x1000 -exec /x/tamagoexec --cpu max ./arm64/" {
		t.Fatalf("EL1: %q, %v", a, err)
	}

	a, err = testArgs("/x/tamagoexec", 2, "neoverse-n1", "")
	if err != nil || a[4] != "/x/tamagoexec --cpu neoverse-n1 --el2" {
		t.Fatalf("EL2: %q, %v", a, err)
	}

	a, err = testArgs("/x/tamagoexec", 1, "max", "RNDR-EXERCISED")
	if err != nil || a[4] != "/x/tamagoexec --cpu max --require-line RNDR-EXERCISED" {
		t.Fatalf("require: %q, %v", a, err)
	}

	a, err = testArgs("/x/tamagoexec", 2, "max", "A-OK,B-OK")
	if err != nil || a[4] != "/x/tamagoexec --cpu max --el2 --require-line A-OK --require-line B-OK" {
		t.Fatalf("two requires: %q, %v", a, err)
	}

	if _, err = testArgs("x", 1, "max", "a,,b"); err == nil {
		t.Error("empty require word accepted")
	}

	if _, err = testArgs("x", 1, "max", "a b"); err == nil {
		t.Error("require with a space accepted")
	}

	for _, bad := range []struct {
		el  int
		cpu string
	}{{0, "max"}, {3, "max"}, {1, ""}, {1, "a,b"}, {1, "a b"}} {
		if _, err := testArgs("x", bad.el, bad.cpu, ""); err == nil {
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

func TestVerifyRev(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip(err)
	}

	dir := t.TempDir()

	for _, a := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, a...)...)

		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}

	var head bytes.Buffer

	cmd := exec.Command("git", "-C", dir, "rev-parse", "HEAD")
	cmd.Stdout = &head

	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	sha := strings.TrimSpace(head.String())

	if err := verifyRev(&bytes.Buffer{}, dir, sha); err != nil {
		t.Fatalf("the right commit: %v", err)
	}

	other := strings.Repeat("0", 40)

	if err := verifyRev(&bytes.Buffer{}, dir, other); err == nil || !strings.Contains(err.Error(), sha) {
		t.Fatalf("another commit: %v", err)
	}

	// the message says which check refused, not only that one did
	for _, bad := range []string{"", sha[:39], strings.ToUpper(sha), sha[:39] + "g"} {
		if err := verifyRev(&bytes.Buffer{}, dir, bad); err == nil || !strings.Contains(err.Error(), "full lowercase") {
			t.Errorf("-want %q: %v", bad, err)
		}
	}

	if err := verifyRev(&bytes.Buffer{}, "", sha); err == nil || !strings.Contains(err.Error(), "-dir is required") {
		t.Errorf("no -dir: %v", err)
	}

	if err := verifyRev(&bytes.Buffer{}, filepath.Join(dir, "missing"), sha); err == nil || !strings.Contains(err.Error(), "rev-parse") {
		t.Errorf("a missing clone: %v", err)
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

// TestDispatch drives verify-rev and fmt through realMain: each must reach
// its own check, never fall through to "unknown command".
func TestDispatch(t *testing.T) {
	for _, tool := range []string{"git", "gofmt"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(err)
		}
	}

	dir := t.TempDir()

	for _, a := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}

	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}

	sha := strings.TrimSpace(string(head))

	var out bytes.Buffer

	if err := realMain(&out, t.TempDir(), []string{"verify-rev", "-dir", dir, "-want", sha}); err != nil {
		t.Fatalf("verify-rev, the right commit: %v", err)
	}

	if !strings.Contains(out.String(), dir+" is at "+sha) {
		t.Errorf("verify-rev output: %q", out.String())
	}

	if err := realMain(&out, t.TempDir(), []string{"verify-rev", "-dir", dir, "-want", strings.Repeat("0", 40)}); err == nil || !strings.Contains(err.Error(), sha) {
		t.Errorf("verify-rev, another commit: %v", err)
	}

	repo := t.TempDir()
	f := filepath.Join(repo, "a.go")

	if err := os.WriteFile(f, []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := realMain(&out, repo, []string{"fmt"}); err != nil {
		t.Fatalf("fmt, formatted: %v", err)
	}

	if err := os.WriteFile(f, []byte("package a\nvar   x = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := realMain(&out, repo, []string{"fmt"}); err == nil || !strings.Contains(err.Error(), "gofmt -l lists") {
		t.Errorf("fmt, unformatted: %v", err)
	}
}

func TestRealMainUsage(t *testing.T) {
	var out bytes.Buffer

	if err := realMain(&out, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Errorf("no arguments: %v", err)
	}

	for _, a := range [][]string{{"nope"}, {"test", "-el", "9"}, {"test", "-bad"}} {
		if err := realMain(&out, t.TempDir(), a); err == nil {
			t.Errorf("%q accepted", a)
		}
	}
}

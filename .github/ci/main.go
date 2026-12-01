// Command ci runs the two checks of the arm64-virt workflow that are more than
// one go command. It lives in a module of its own (.github/ci) so that the
// fork's go.mod stays the upstream one.
//
//	sh .github/ci/run.sh fmt
//	sh .github/ci/run.sh test -el 2 -cpu neoverse-n1
//
// The go and gofmt commands are the ones on the PATH, the tamago-go toolchain.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const (
	goosPkg = "github.com/usbarmory/tamago"
	// the load address of the QEMU virt board, see board/qemu/virt/README.md
	ldflags = "-T 0x40210000 -R 0x1000"
)

func tamagoEnv() []string {
	return append(os.Environ(), "GOOS=tamago", "GOARCH=arm64", "GOOSPKG="+goosPkg)
}

// run executes name in dir, its output goes to out.
func run(out io.Writer, dir string, env []string, name string, args ...string) error {
	fmt.Fprintf(out, "+ %s %s\n", name, strings.Join(args, " "))

	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = dir, env, out, out

	return cmd.Run()
}

// fmtCheck fails when gofmt lists a file.
func fmtCheck(out io.Writer, repo string) error {
	var buf bytes.Buffer

	cmd := exec.Command("gofmt", "-l", ".")
	cmd.Dir, cmd.Stdout, cmd.Stderr = repo, &buf, out

	if err := cmd.Run(); err != nil {
		return err
	}

	if buf.Len() > 0 {
		return fmt.Errorf("gofmt -l lists:\n%s", buf.String())
	}

	return nil
}

// testArgs is the go test command line: the guest runs at EL el on cpu.
func testArgs(exe string, el int, cpu string) ([]string, error) {
	if el != 1 && el != 2 {
		return nil, fmt.Errorf("-el %d: want 1 or 2", el)
	}

	if cpu == "" || strings.ContainsAny(cpu, ", ") {
		return nil, fmt.Errorf("-cpu %q: want one CPU model", cpu)
	}

	runner := exe + " --cpu " + cpu

	if el == 2 {
		runner += " --el2"
	}

	return []string{"test", "-ldflags", ldflags, "-exec", runner, "./arm64/"}, nil
}

func realMain(out io.Writer, repo string, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: ci fmt|test [flags]")
	}

	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(out)

	el := fs.Int("el", 1, "exception level of the guest, 1 or 2 (test)")
	cpu := fs.String("cpu", "cortex-a72", "QEMU CPU model (test)")

	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	switch args[0] {
	case "fmt":
		return fmtCheck(out, repo)
	case "test":
		// the runner is built for the host: the side module's tool directive
		// pins it, the build must not see GOOS=tamago
		var exe bytes.Buffer

		cmd := exec.Command("go", "tool", "-n", "tamagoexec")
		cmd.Dir, cmd.Stdout, cmd.Stderr = ".", &exe, out

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go tool -n tamagoexec: %w", err)
		}

		a, err := testArgs(strings.TrimSpace(exe.String()), *el, *cpu)
		if err != nil {
			return err
		}

		return run(out, repo, tamagoEnv(), "go", a...)
	}

	return fmt.Errorf("unknown command %q", args[0])
}

// exitCode runs the command and returns the exit status.
func exitCode(out, errw io.Writer, repo string, args []string) int {
	if err := realMain(out, repo, args); err != nil {
		fmt.Fprintln(errw, "ci:", err)

		return 1
	}

	return 0
}

func main() {
	os.Exit(exitCode(os.Stdout, os.Stderr, "../..", os.Args[1:]))
}

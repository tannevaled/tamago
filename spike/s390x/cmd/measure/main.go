// Command measure times the spike image under QEMU TCG: wall time from the
// QEMU start to the first output byte and to exit, for a baseline image and
// for images that first run a tight two-instruction loop (SUB $1 ; CMPBNE) N
// times. Rounds are interleaved. Usage:
//
//	measure -pkg <spike package dir> -out <dir> -rounds 3 -n 200000000,1000000000
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type image struct {
	n    int64
	path string
}

func build(pkg, out string, n int64) (string, error) {
	path := filepath.Join(out, fmt.Sprintf("spike-%d.elf", n))
	args := []string{"build", "-ldflags=-E=main.start", "-o", path}
	if n > 0 {
		args = append(args, "-asmflags=-D=LOOPN="+strconv.FormatInt(n, 10))
	}
	cmd := exec.Command("go", append(args, ".")...)
	cmd.Dir = pkg
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=s390x", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build: %v\n%s", err, b)
	}
	return path, nil
}

// run returns the time to the first output byte and to exit.
func run(path string) (first, total time.Duration, out string, err error) {
	cmd := exec.Command("qemu-system-s390x", "-M", "s390-ccw-virtio", "-cpu", "qemu",
		"-m", "128M", "-display", "none", "-monitor", "none", "-serial", "stdio",
		"-action", "panic=exit-failure", "-kernel", path)
	w := &stamper{start: time.Now()}
	cmd.Stdout = w
	err = cmd.Run()
	return w.first, time.Since(w.start), w.buf.String(), err
}

// stamper records the time of the first byte written to it.
type stamper struct {
	start time.Time
	first time.Duration
	buf   bytes.Buffer
}

func (s *stamper) Write(p []byte) (int, error) {
	if s.buf.Len() == 0 && len(p) > 0 {
		s.first = time.Since(s.start)
	}
	return s.buf.Write(p)
}

func main() {
	pkg := flag.String("pkg", ".", "spike package directory")
	out := flag.String("out", ".", "directory for the built images")
	rounds := flag.Int("rounds", 3, "interleaved rounds")
	list := flag.String("n", "200000000,1000000000", "loop iteration counts")
	flag.Parse()

	counts := []int64{0}
	for _, s := range strings.Split(*list, ",") {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		counts = append(counts, n)
	}
	var imgs []image
	for _, n := range counts {
		p, err := build(*pkg, *out, n)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		imgs = append(imgs, image{n, p})
	}
	fmt.Println("n_iterations round first_byte_ms total_ms")
	for r := 1; r <= *rounds; r++ {
		for _, im := range imgs {
			first, total, got, err := run(im.path)
			if err != nil || !strings.HasPrefix(got, "S390X-SPIKE-OK\n") {
				fmt.Fprintf(os.Stderr, "n=%d round %d: err=%v out=%q\n", im.n, r, err, got)
				os.Exit(1)
			}
			fmt.Printf("%d %d %.1f %.1f\n", im.n, r, float64(first.Microseconds())/1000, float64(total.Microseconds())/1000)
		}
	}
}

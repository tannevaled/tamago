// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Command hello is the proof program of the GOOS=tamago GOARCH=s390x port.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	_ "github.com/usbarmory/tamago/board/qemu/s390xstub"
)

// mode selects the outcome, set at link time with -ldflags '-X main.mode=...'
// by the tests: "" (pass, exit 0), "exit3" (os.Exit(3)), "panic" (nil map
// write), "signal" (signal.Notify + signal.Relay must deliver SIGTERM).
var mode string

func main() {
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		fmt.Println("hello from a goroutine on tamago/s390x")
	}()

	wg.Wait()

	switch mode {
	case "signal":
		// Guard for the big-endian argument hand-off of signal.Relay
		// (int64 syscall.Signal to runtime.sigRelay's uint32).
		// 33 is a raw syscall.Signal (the fork defines no constant that
		// high): it lands in the second word of sigPending (sig/32).
		for _, sig := range []syscall.Signal{syscall.SIGTERM, 33} {
			ch := make(chan os.Signal, 1)
			signal.Notify(ch, sig)
			signal.Relay(sig)

			select {
			case s := <-ch:
				if s != sig {
					fmt.Println("SIGNAL-WRONG", s)
					os.Exit(1)
				}
			case <-time.After(5 * time.Second):
				fmt.Println("SIGNAL-TIMEOUT", int(sig))
				os.Exit(1)
			}
			signal.Stop(ch)
		}
		fmt.Println("SIGNAL-RECEIVED")
	case "exit3":
		fmt.Println("exiting with code 3")
		os.Exit(3)
	case "panic":
		var m map[string]int
		m["x"] = 1
	}

	fmt.Println("PASS")
	os.Exit(0)
}

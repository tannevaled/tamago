// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Command hello is the proof program of the GOOS=tamago GOARCH=s390x port.
package main

import (
	"fmt"
	"os"
	"sync"

	_ "github.com/usbarmory/tamago/board/qemu/s390xstub"
)

// mode selects the outcome, set at link time with -ldflags '-X main.mode=...'
// by the tests: "" (pass, exit 0), "exit3" (os.Exit(3)), "panic" (nil map
// write).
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

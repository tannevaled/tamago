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

func main() {
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		fmt.Println("hello from a goroutine on tamago/s390x")
	}()

	wg.Wait()
	fmt.Println("PASS")
	os.Exit(0)
}

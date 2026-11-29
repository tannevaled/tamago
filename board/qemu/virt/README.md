TamaGo - bare metal Go - QEMU virt support
==========================================

tamago | https://github.com/usbarmory/tamago  

Copyright (c) The TamaGo Authors. All Rights Reserved.  

![TamaGo gopher](https://github.com/usbarmory/tamago/wiki/images/tamago.svg?sanitize=true)

Authors
=======

tannevaled  
https://github.com/tannevaled  

Introduction
============

TamaGo is a framework that enables compilation and execution of unencumbered Go
applications on bare metal processors.

The `virt` package provides support for the QEMU `virt` machine, currently
targeting [LoongArch](https://www.qemu.org/docs/master/system/loongarch/virt.html)
(`GOARCH=loong64`) and [ARM64](https://www.qemu.org/docs/master/system/arm/virt.html)
(`GOARCH=arm64`), both configured with a single core.

The ARM64 target provides a polled PL011 console and the ARM generic timer
only, interrupt controller (GIC), PSCI and virtio/PCI support are not yet
available.

Documentation
=============

[![Go Reference](https://pkg.go.dev/badge/github.com/usbarmory/tamago.svg)](https://pkg.go.dev/github.com/usbarmory/tamago)

For more information about TamaGo see its
[repository](https://github.com/usbarmory/tamago) and
[project wiki](https://github.com/usbarmory/tamago/wiki).

For the underlying driver support for this board see package
[ls3a5000](https://github.com/usbarmory/tamago/tree/master/soc/loongson/ls3a5000)
(LoongArch) and, for ARM64, packages
[arm64](https://github.com/usbarmory/tamago/tree/master/arm64) and
[pl011](https://github.com/usbarmory/tamago/tree/master/soc/arm/pl011).

The package API documentation can be found on
[pkg.go.dev](https://pkg.go.dev/github.com/usbarmory/tamago).

Supported hardware
==================

| SoC               | Board                                                                          | SoC package                                                                        | Board package                                                                |
|-------------------|--------------------------------------------------------------------------------|------------------------------------------------------------------------------------|------------------------------------------------------------------------------|
| Loongson 3A5000   | [QEMU virt](https://www.qemu.org/docs/master/system/loongarch/virt.html)       | [ls3a5000](https://github.com/usbarmory/tamago/tree/master/soc/loongson/ls3a5000)  | [qemu/virt](https://github.com/usbarmory/tamago/tree/master/board/qemu/virt) |
| ARM Cortex-A72    | [QEMU virt](https://www.qemu.org/docs/master/system/arm/virt.html)             | [arm64](https://github.com/usbarmory/tamago/tree/master/arm64)                     | [qemu/virt](https://github.com/usbarmory/tamago/tree/master/board/qemu/virt) |

Compiling
=========

Go applications are required to set `GOOSPKG` to the desired
[runtime/goos](https://github.com/usbarmory/tamago-go/tree/latest/src/runtime/goos)
overlay and import the relevant board package to ensure that hardware
initialization and runtime support take place:

```golang
import (
	_ "github.com/usbarmory/tamago/board/qemu/virt"
)
```

Go applications can be compiled as usual, using the compiler built for the
TamaGo framework, but with the addition of the following flags/variables:

```sh
GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=loong64 \
	${TAMAGO} build -ldflags "-T 0x1000000 -R 0x1000" main.go
```

The QEMU `virt` machine reserves the low 2 MiB of RAM for boot information and
the device tree, therefore the text segment must be linked above that region
(the example above links at 16 MiB).

For `GOARCH=arm64` the QEMU `virt` machine maps RAM at `0x40000000` and places
the device tree blob at its start when booting a kernel image. The package
therefore starts the tamago RAM region at `0x40200000` (`RAM_START`), as tamago
writes its exception vector table and page tables at the start of its RAM
region, and the text segment must be linked above it:

```sh
GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm64 \
	${TAMAGO} build -ldflags "-T 0x40210000 -R 0x1000" main.go
```

The default `ramSize` (256MB, shared with the loong64 target) requires `-m` of
at least 258M (`RAM_START` is 2MB above the RAM base). With the QEMU default
of 128MB the guest hangs silently, as it touches RAM that does not exist. The
`linkramsize` tag and an application defined `ramSize` allow a smaller value,
`-m` larger than 258M does not need it unless the extra RAM is to be used.

The `arm64` entry point (`arm64/init.s`) handles entry at EL1 and EL3 only. The
default machine starts at EL1 which is the only configuration tested (TCG and
hvf); entry at EL2 (`-machine virt,virtualization=on`) hangs silently, as
`init.s` sends it down the EL3 path where `msr scr_el3` faults. This is a
limitation of the arm64 core, not of this package.

Entropy for `crypto/rand` is taken, in order, from the `RNDR` instruction (when
`ID_AA64ISAR0_EL1` advertises it), from the `/chosen/rng-seed` property of the
device tree blob (QEMU fills it with host randomness), and is always mixed with
the generic counter. The seed must be the full 32 bytes. When neither source is
available (e.g. `-machine virt,dtb-randomness=off` on a CPU without `RNDR`)
only the counter remains, which is weak and not suitable for cryptographic use:
a warning is printed on the console at boot and applications must call
`SetRNG` to install a hardware source.

Build tags
==========

The following build tags allow applications to override the package own
definition for the `runtime/goos` overlay:

* `linkramsize`: exclude `ramSize` from `mem.go`
* `linkramstart`: exclude `ramStart` from `mem_arm64.go`
* `linkprintk`: exclude `printk` from `console_loong64.go`/`console_arm64.go`

Executing and debugging
=======================

The target can be executed under emulation as follows:

```sh
qemu-system-loongarch64 \
	-machine virt -m 256M \
	-nographic -monitor none -serial stdio -net none \
	-kernel main
```

Unlike the riscv64 `qemu` targets no BIOS is required, as the QEMU LoongArch
`virt` machine loads the ELF image and jumps to its entry point directly.

The ARM64 target can be executed as follows (`-accel hvf -cpu host` on Apple
silicon; only TCG and hvf have been tested):

```sh
qemu-system-aarch64 \
	-machine virt -cpu cortex-a72 -accel tcg -m 258M \
	-nographic -monitor none -serial stdio -net none \
	-kernel main
```

The emulated target can be debugged with GDB by adding the `-S -s` flags to the
previous execution command, this will make qemu wait for a GDB connection that
can be launched as follows:

```sh
loongarch64-unknown-linux-gnu-gdb -ex "target remote 127.0.0.1:1234" main
```

or, for the ARM64 target:

```sh
aarch64-none-elf-gdb -ex "target remote 127.0.0.1:1234" main
```

License
=======

tamago | https://github.com/usbarmory/tamago  
Copyright (c) The TamaGo Authors. All Rights Reserved.

These source files are distributed under the BSD-style license found in the
[LICENSE](https://github.com/usbarmory/tamago/blob/master/LICENSE) file.

The TamaGo logo is adapted from the Go gopher designed by Renee French and
licensed under the Creative Commons 3.0 Attributions license. Go Gopher vector
illustration by Hugo Arganda.

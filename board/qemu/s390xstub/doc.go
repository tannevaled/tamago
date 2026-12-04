// Package s390xstub is a minimal board stub for the QEMU s390-ccw-virtio
// machine, used to prove the GOOS=tamago GOARCH=s390x toolchain port.
//
// It is only meant to be used with `GOOS=tamago GOARCH=s390x`, see
// https://github.com/usbarmory/tamago. It provides the runtime/goos hooks on
// top of the SCLP ASCII console and the TOD clock, nothing more: the tamago
// core s390x package is not part of it.
//
// # Running
//
// Always run the image with `-action panic=exit-failure`: a guest failure
// stops the CPU in a disabled wait whose address is not 0xfff, which QEMU
// reports as a guest panic, and by default QEMU then exits 0.
//
//	qemu-system-s390x -M s390-ccw-virtio -cpu qemu -m 128M -display none \
//	    -monitor none -serial stdio -action panic=exit-failure -kernel image.elf
//
// With that flag QEMU exits 0 only for os.Exit(0) (disabled wait at 0xfff);
// os.Exit(n) stops at address 0x1000|(n&0xff), and a boot failure at one of the
// 0xbad1-0xbad8 addresses below. QEMU prints the address with `-d
// guest_errors` ("Guest crashed on cpu 0: disabled-wait", then the PSW).
//
//	0xbad1 external, 0xbad2 SVC, 0xbad3 program, 0xbad4 machine-check,
//	0xbad5 I/O, 0xbad6 restart new PSW (an exception nothing handles)
//	0xbad7 RAM smaller than 16 MiB (SCLP Read SCP Info)
//	0xbad8 SCLP error (condition code or response code)
//
// # Memory
//
// RAM starts at 0 and its size is read from SCLP Read SCP Info, so any -m of
// at least 16 MiB works. The IPL code of QEMU loads its unused s390-ccw BIOS
// at the end of RAM minus 2 MiB (hw/s390x/ipl.c), inside the stack and heap;
// it never runs.
//
// # Limitation: nil dereferences
//
// There is no DAT (address translation), so page 0 is plain memory. Low-address
// protection (CR0 bit 35) only traps stores to 0-511 and 4096-4607. A nil
// read, and a nil store above 0x200 (for example to a field at offset 0x800),
// do not fault: they read and write the lowcore silently, and tests expecting
// a nil-pointer panic do not get it. Running with DAT and page 0 invalid is
// core-package work, not part of this stub.
//
// # Random numbers
//
// The DRBG is seeded from the TOD clock only: it is not suitable for secure
// random number generation.
package s390xstub

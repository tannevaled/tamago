// Package s390xstub is a minimal board stub for the QEMU s390-ccw-virtio
// machine, used to prove the GOOS=tamago GOARCH=s390x toolchain port.
//
// It is only meant to be used with `GOOS=tamago GOARCH=s390x`, see
// https://github.com/usbarmory/tamago. It provides the runtime/goos hooks on
// top of the SCLP ASCII console, the TOD clock and the PRNO TRNG, nothing
// more: the tamago core s390x package is not part of it.
package s390xstub

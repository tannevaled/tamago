// Command s390x is the phase-0 spike: a minimal s390x kernel written in Go
// assembly (see start_s390x.s). It is built for GOOS=linux GOARCH=s390x only
// to get an ELF out of the Go toolchain; the Go runtime in it never runs
// because the entry point is forced to main.start.
package main

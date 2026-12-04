//go:build !s390x

package main

// Only the s390x build carries the kernel; this keeps the test driver
// buildable on the host.
func main() {}

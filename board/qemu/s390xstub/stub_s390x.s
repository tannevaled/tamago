// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

#include "textflag.h"

// Privileged instructions unknown to the Go assembler, opcodes from the
// z/Architecture Principles of Operation (SA22-7832).
#define SERVC_R1_R2 BYTE $0xB2; BYTE $0x20; BYTE $0x00; BYTE $0x12
#define LPSWE_0_R4 BYTE $0xB2; BYTE $0xB2; BYTE $0x40; BYTE $0x00
#define LCTLG_CR0_0_R4 BYTE $0xEB; BYTE $0x00; BYTE $0x40; BYTE $0x00; BYTE $0x00; BYTE $0x2F

// SCCB scratch area, below the image (0x10000) and below 2GB.
#define SCCB 0x8000

// entered by IPL through _rt0_s390x_tamago -> runtime/goos.CPUInit
TEXT cpuinit(SB),NOSPLIT|NOFRAME,$0
	XOR	R0, R0

	// stack pointer = RamStart + RamSize - RamStackOffset
	MOVD	runtime∕goos·RamStart(SB), R15
	MOVD	runtime∕goos·RamSize(SB), R5
	MOVD	runtime∕goos·RamStackOffset(SB), R6
	ADD	R5, R15
	SUB	R6, R15

	// program-check new PSW: disabled wait, code 0xdead
	MOVD	$pgmpsw<>(SB), R4
	MOVD	$0x1D0, R5
	MVC	$16, 0(R4), 0(R5)

	// CR0: low-address protection (35), AFP (45), vector (46)
	MOVD	$cr0val<>(SB), R4
	LCTLG_CR0_0_R4

	// SCLP write event mask, enabling the ASCII console (event type 0x1A)
	MOVD	$SCCB, R2
	MOVD	$evmask<>(SB), R4
	MVC	$32, 0(R4), 0(R2)
	MOVD	$0x00780005, R1
	SERVC_R1_R2

	BR	_rt0_tamago_start(SB)

// func stck() uint64
TEXT ·stck(SB),NOSPLIT,$0-8
	STCK	ret+0(FP)
	RET

// func sclpWrite(c byte): one SCLP ASCII event buffer per character
TEXT ·sclpWrite(SB),NOSPLIT,$0-1
	MOVD	$SCCB, R2
	MOVD	$0x000F000000000000, R3
	MOVD	R3, 0(R2)
	MOVBZ	c+0(FP), R5
	SLD	$8, R5
	MOVD	$0x00071A0000000000, R3
	OR	R5, R3
	MOVD	R3, 8(R2)
	MOVD	$0x00760005, R1
	SERVC_R1_R2
	RET

// func shutdown(code int32)
TEXT ·shutdown(SB),NOSPLIT,$0-4
	MOVW	code+0(FP), R2
	CMPBNE	R2, $0, fail
	// disabled wait, address 0xfff: QEMU shuts down cleanly
	MOVD	$exitpsw<>(SB), R4
	LPSWE_0_R4
fail:
	// disabled wait, address 0xbad: QEMU reports a guest panic
	MOVD	$failpsw<>(SB), R4
	LPSWE_0_R4

// PSW mask 0x0002000180000000: wait (bit 14), EA (31), BA (32), interrupts off
DATA pgmpsw<>+0(SB)/8, $0x0002000180000000
DATA pgmpsw<>+8(SB)/8, $0x000000000000dead
GLOBL pgmpsw<>(SB), RODATA|NOPTR, $16

DATA failpsw<>+0(SB)/8, $0x0002000180000000
DATA failpsw<>+8(SB)/8, $0x0000000000000bad
GLOBL failpsw<>(SB), RODATA|NOPTR, $16

DATA exitpsw<>+0(SB)/8, $0x0002000180000000
DATA exitpsw<>+8(SB)/8, $0x0000000000000fff
GLOBL exitpsw<>(SB), RODATA|NOPTR, $16

DATA cr0val<>+0(SB)/8, $0x00000000100600E0
GLOBL cr0val<>(SB), RODATA|NOPTR, $8

// WriteEventMask SCCB: length 0x20, mask length 4, cp_receive = cp_send =
// event type 0x1A.
DATA evmask<>+0(SB)/8, $0x0020000000000000
DATA evmask<>+8(SB)/8, $0x0000000400000040
DATA evmask<>+16(SB)/8, $0x0000004000000000
DATA evmask<>+24(SB)/8, $0x0000000000000000
GLOBL evmask<>(SB), RODATA|NOPTR, $32

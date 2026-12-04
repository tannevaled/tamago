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

// SERVC followed by a check of its condition code (0 = accepted), branching
// to fail otherwise. IPM must directly follow SERVC: it reads the condition
// code.
#define SERVC_OK(fail) \
	SERVC_R1_R2; \
	IPM	R5; \
	SRD	$28, R5; \
	MOVD	$3, R6; \
	AND	R6, R5; \
	CMPBNE	R5, $0, fail

// SCCB scratch area, below the image (0x10000) and below 2GB.
#define SCCB 0x8000

// Disabled-wait addresses (the low 12 bits must not be 0xfff, which QEMU
// takes for a clean shutdown): see doc.go.
#define WAIT_RAM  0xbad7
#define WAIT_SCLP 0xbad8

// entered by IPL through _rt0_s390x_tamago -> runtime/goos.CPUInit
TEXT cpuinit(SB),NOSPLIT|NOFRAME,$0
	XOR	R0, R0

	// New PSWs of restart, external, SVC, program, machine-check and I/O
	// (lowcore 0x1A0-0x1FF): all disabled waits with their own address. This
	// precedes CR0 below, which turns low-address protection on.
	MOVD	$newpsws<>(SB), R4
	MOVD	$0x1A0, R5
	MVC	$96, 0(R4), 0(R5)

	// CR0: low-address protection (35), AFP (45), vector (46)
	MOVD	$cr0val<>(SB), R4
	LCTLG_CR0_0_R4

	// SCLP Read SCP Info: storage size = rnmax * rnsize MB (rnmax2 when
	// rnmax is 0, see hw/s390x/sclp.c read_SCP_info)
	MOVD	$SCCB, R2
	MOVD	$0x1000000000000000, R3	// SCCB length 0x1000
	MOVD	R3, 0(R2)
	MOVD	$0x00020001, R1
	SERVC_OK(sclpfail)
	MOVHZ	6(R2), R5		// response code: 0x0010 = normal
	CMPBNE	R5, $0x10, sclpfail
	MOVHZ	8(R2), R5		// rnmax
	CMPBNE	R5, $0, havemax
	MOVD	104(R2), R5		// rnmax2
havemax:
	MOVBZ	10(R2), R6		// rnsize
	MULLD	R6, R5
	SLD	$20, R5, R5		// bytes

	// refuse to boot below 16MiB
	MOVD	$0x1000000, R6
	CMPUBLT	R5, R6, ramfail
	MOVD	R5, runtime∕goos·RamSize(SB)

	// stack pointer = RamStart + RamSize - RamStackOffset
	MOVD	runtime∕goos·RamStart(SB), R15
	MOVD	runtime∕goos·RamStackOffset(SB), R6
	ADD	R5, R15
	SUB	R6, R15

	// SCLP write event mask, enabling the ASCII console (event type 0x1A)
	MOVD	$SCCB, R2
	MOVD	$evmask<>(SB), R4
	MVC	$32, 0(R4), 0(R2)
	MOVD	$0x00780005, R1
	SERVC_OK(sclpfail)
	MOVHZ	6(R2), R5		// response code: 0x0020 = normal
	CMPBNE	R5, $0x20, sclpfail

	BR	_rt0_tamago_start(SB)

ramfail:
	MOVD	$WAIT_RAM, R3
	BR	·dwait(SB)

sclpfail:
	MOVD	$WAIT_SCLP, R3
	BR	·dwait(SB)

// dwait loads a disabled-wait PSW whose address is R3.
TEXT ·dwait(SB),NOSPLIT|NOFRAME,$0
	// PSW mask 0x0002000180000000: wait (bit 14), EA (31), BA (32)
	MOVD	$0x0002000180000000, R6
	MOVD	$waitpsw<>(SB), R4
	MOVD	R6, 0(R4)
	MOVD	R3, 8(R4)
	LPSWE_0_R4

// func stck() uint64
TEXT ·stck(SB),NOSPLIT,$0-8
	STCK	ret+0(FP)
	RET

// func sclpWrite(c byte): one SCLP ASCII event buffer per character; a failed
// SERVC or a response other than 0x0020 stops the machine.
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
	SERVC_OK(wfail)
	MOVHZ	6(R2), R5
	CMPBNE	R5, $0x20, wfail
	RET
wfail:
	MOVD	$WAIT_SCLP, R3
	BR	·dwait(SB)

// func shutdown(code int32): code 0 is a disabled wait at 0xfff, which QEMU
// takes for a clean shutdown; any other code stops at 0x1000|(code&0xff),
// which QEMU reports as a guest panic (exit status 1 with
// -action panic=exit-failure).
TEXT ·shutdown(SB),NOSPLIT|NOFRAME,$0-4
	MOVW	code+0(FP), R3
	CMPBNE	R3, $0, fail
	MOVD	$0xfff, R3
	BR	·dwait(SB)
fail:
	MOVBZ	R3, R3
	MOVD	$0x1000, R6
	OR	R6, R3
	BR	·dwait(SB)

// New PSWs, in lowcore order from 0x1A0; mask as in dwait.
DATA newpsws<>+0(SB)/8, $0x0002000180000000
DATA newpsws<>+8(SB)/8, $0x000000000000bad6	// restart
DATA newpsws<>+16(SB)/8, $0x0002000180000000
DATA newpsws<>+24(SB)/8, $0x000000000000bad1	// external
DATA newpsws<>+32(SB)/8, $0x0002000180000000
DATA newpsws<>+40(SB)/8, $0x000000000000bad2	// SVC
DATA newpsws<>+48(SB)/8, $0x0002000180000000
DATA newpsws<>+56(SB)/8, $0x000000000000bad3	// program
DATA newpsws<>+64(SB)/8, $0x0002000180000000
DATA newpsws<>+72(SB)/8, $0x000000000000bad4	// machine-check
DATA newpsws<>+80(SB)/8, $0x0002000180000000
DATA newpsws<>+88(SB)/8, $0x000000000000bad5	// I/O
GLOBL newpsws<>(SB), RODATA|NOPTR, $96

// scratch PSW for dwait, written before use
GLOBL waitpsw<>(SB), NOPTR, $16

DATA cr0val<>+0(SB)/8, $0x00000000100600E0
GLOBL cr0val<>(SB), RODATA|NOPTR, $8

// WriteEventMask SCCB: length 0x20, mask length 4, cp_receive = cp_send =
// event type 0x1A.
DATA evmask<>+0(SB)/8, $0x0020000000000000
DATA evmask<>+8(SB)/8, $0x0000000400000040
DATA evmask<>+16(SB)/8, $0x0000004000000000
DATA evmask<>+24(SB)/8, $0x0000000000000000
GLOBL evmask<>(SB), RODATA|NOPTR, $32

// s390x bare-metal spike: IPL under QEMU s390-ccw-virtio, print through the
// SCLP ASCII (VT220) console, stop with a disabled wait at 0xfff.
//
// Assembled with the Go assembler (GOOS=linux GOARCH=s390x), entry forced with
// -ldflags=-E=main.start. Privileged instructions that the Go assembler does
// not know are emitted as raw bytes (opcodes from the z/Architecture POP,
// SA22-7832-13): SERVC B220, LPSWE B2B2, LCTLG EB..2F.

#include "textflag.h"

// SERVC R1,R2 (RRE): command word in R1, SCCB address in R2.
#define SERVC_R1_R2 BYTE $0xB2; BYTE $0x20; BYTE $0x00; BYTE $0x12

// LPSWE 0(R4) (S): load the 16-byte PSW addressed by R4.
#define LPSWE_0_R4 BYTE $0xB2; BYTE $0xB2; BYTE $0x40; BYTE $0x00

// LCTLG R0,R0,0(R4) (RSY): load CR0 from the 8 bytes addressed by R4.
#define LCTLG_CR0_0_R4 BYTE $0xEB; BYTE $0x00; BYTE $0x40; BYTE $0x00; BYTE $0x00; BYTE $0x2F

// SCCB scratch page, below 2 GiB, 4 KiB aligned, clear of the image.
#define SCCB 0x2000000

TEXT main·start(SB), NOSPLIT|NOFRAME, $0
	XOR	R0, R0

	// Lowcore: program-check new PSW (0x1D0) -> disabled wait, code 0xdead,
	// so a stray program check ends QEMU deterministically instead of looping.
	MOVD	$pgmpsw<>(SB), R4
	MOVD	$0x1D0, R5
	MVC	$16, 0(R4), 0(R5)

	// CR0 = reset value 0xE0 | low-address protection (bit 35) | AFP (45) | VX (46).
	MOVD	$cr0val<>(SB), R4
	LCTLG_CR0_0_R4

#ifdef LOOPN
	MOVD	$LOOPN, R5
loop:
	SUB	$1, R5
	CMPBNE	R5, $0, loop
#endif

	// SCLP: write event mask, enabling the ASCII console (event type 0x1A).
	MOVD	$SCCB, R2
	MOVD	$evmask<>(SB), R4
	MVC	$32, 0(R4), 0(R2)
	MOVD	$0x00780005, R1
	SERVC_R1_R2
	MOVHZ	6(R2), R6
	CMPBNE	R6, $0x20, fail

	// SCLP: write event data, one VT220 event buffer.
	MOVD	$evwrite<>(SB), R4
	MVC	$40, 0(R4), 0(R2)
	MOVD	$0x00760005, R1
	SERVC_R1_R2
	MOVHZ	6(R2), R6
	CMPBNE	R6, $0x20, fail

	// Clean stop: disabled wait, PSW address 0xfff (QEMU: shutdown, exit 0).
	MOVD	$exitpsw<>(SB), R4
	LPSWE_0_R4

fail:
	// Disabled wait, address 0xbad: QEMU reports a guest panic.
	MOVD	$failpsw<>(SB), R4
	LPSWE_0_R4

// PSWs: mask 0x0002000180000000 = wait (bit 14) | EA (31) | BA (32), all
// interrupts off, then the 64-bit address.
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

// WriteEventMask SCCB: length 0x20, mask_length 4, cp_receive = cp_send =
// event type 0x1A (bit 64-26 of the 64-bit mask, 0x40 in byte 3).
DATA evmask<>+0(SB)/8, $0x0020000000000000
DATA evmask<>+8(SB)/8, $0x0000000400000040
DATA evmask<>+16(SB)/8, $0x0000004000000000
DATA evmask<>+24(SB)/8, $0x0000000000000000
GLOBL evmask<>(SB), RODATA|NOPTR, $32

// WriteEventData SCCB: length 34, one event buffer (length 26, type 0x1A)
// carrying "S390X-SPIKE-OK\nPASS\n".
DATA evwrite<>+0(SB)/8, $0x0022000000000000
DATA evwrite<>+8(SB)/8, $0x001A1A0000005333
DATA evwrite<>+16(SB)/8, $0x3930582D5350494B
DATA evwrite<>+24(SB)/8, $0x452D4F4B0A504153
DATA evwrite<>+32(SB)/8, $0x530A000000000000
GLOBL evwrite<>(SB), RODATA|NOPTR, $40

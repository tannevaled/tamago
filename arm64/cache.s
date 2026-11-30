// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

#include "arm64.h"
#include "textflag.h"

// ARM Architecture Reference Manual ARMv8, for ARMv8-A architecture profile
// D12.2.100 SCTLR_EL1, System Control Register (EL1)

// func cache_disable()
TEXT ·cache_disable(SB),$0
	MRS	SCTLR_EL1, R0
	BIC	$1<<12, R0	// disable I-cache
	BIC	$1<<2, R0	// disable D-cache
	MSR	R0, SCTLR_EL1
	ISB	SY
	RET

// func cache_enable()
TEXT ·cache_enable(SB),$0
	MRS	SCTLR_EL1, R0
	ORR	$1<<12, R0	// enable I-cache
	ORR	$1<<2, R0	// enable D-cache
	MSR	R0, SCTLR_EL1
	ISB	SY
	RET

// func cache_flush_data()
TEXT ·cache_flush_data(SB),$0
	DMB	SY
	MRS	CLIDR_EL1, R0			// read CLIDR
	LSR	$23, R0, R3			// move LoC into position
	ANDS	$(7<<1), R3, R3			// extract LoC*2 from CLIDR
	BEQ	finished			// if LoC is 0, nothing to invalidate
start_invalidate_levels:
	MOVD	$0, R10				// start at cache level 0
invalidate_levels:
	ADD	R10>>1, R10, R2			// work out 3x current cache level
	LSR	R2, R0, R1			// extract cache type bits from CLIDR
	AND	$7, R1, R1			// mask the bits for current cache only
	CMP	$2, R1				// see what cache we have at this level
	BLT	skip				// skip if no cache, or just I-cache
	MSR	R10, CSSELR_EL1			// select current cache level in CSSELR
	ISB	SY				// sync the new CSSELR and CCSIDR
	MRS	CCSIDR_EL1, R1			// read the new CCSIDR
	AND	$7, R1, R2			// extract the length of the cache lines
	ADD	$4, R2, R2			// add 4 (line length offset)
	MOVD	$0x3ff, R4
	AND	R1>>3, R4, R4			// find maximum way number
	CLZW	R4, R5				// find bit position of way size increment
	MOVD	$0x7fff, R7
	AND	R1>>13, R7, R7			// extract maximum set number
loop_ways:
	MOVD	R7, R9				// create working copy of max set
loop_sets:
	LSL	R5, R4, R6
	ORR	R6, R10, R11			// factor way and cache level into R11
	LSL	R2, R9, R6
	ORR	R6, R11, R11			// factor set number into R11
	DC	ISW, R11			// invalidate by set/way
	SUBS	$1, R9, R9			// decrement the set
	BGE	loop_sets
	SUBS	$1, R4, R4			// decrement the way
	BGE	loop_ways
skip:
	ADD	$2, R10, R10			// increment cache level
	CMP	R10, R3
	BGT	invalidate_levels
finished:
	MOVD	$0, R10				// switch back to cache level 0
	MSR	R10, CSSELR_EL1			// select current cache level in CSSELR
	DSB	SY
	ISB	SY
	RET

// func cache_line_size() uint64
TEXT ·cache_line_size(SB),$0-8
	MRS	CTR_EL0, R0
	UBFX	$16, R0, $4, R0
	MOVD	$4, R1
	LSL	R0, R1, R0
	MOVD	R0, ret+0(FP)
	RET

// func cache_clean_data(start, end, line uint64)
TEXT ·cache_clean_data(SB),$0-24
	MOVD	start+0(FP), R0
	MOVD	end+8(FP), R1
	MOVD	line+16(FP), R2
clean:
	DC	CVAC, R0
	ADD	R2, R0, R0
	CMP	R1, R0
	BLO	clean
	DSB	SY
	RET

// func cache_sync_code(start, end uint)
//
// Makes instructions written to [start, end) visible to instruction fetch by
// the usual sequence for instruction writes: clean the data cache to the PoU,
// DSB ISH, invalidate the instruction cache to the PoU, DSB ISH, ISB.
//
// The sequence is issued unconditionally, even if CTR_EL0.IDC/DIC allow
// skipping it, because of Neoverse N1 erratum 1542419 (affected cores report
// DIC=1; Linux treats such a core as affected, cpu_errata.c
// has_neoverse_n1_erratum_1542419, and traps CTR_EL0 reads for it). Line sizes
// come from CTR_EL0.DminLine [19:16] and IminLine [3:0], the smallest line of
// any cache.
//
// Scope: this covers instruction writes made by this package only. Linux
// describes its own handling as the "kernel portion" and states "we depend on
// the firmware portion for correctness" (cpu_errata.c:645): the complete
// workaround also needs firmware, which is out of reach of this code.
TEXT ·cache_sync_code(SB),NOSPLIT,$0-16
	MOVD	start+0(FP), R0
	MOVD	end+8(FP), R1
	MRS	CTR_EL0, R4

	MOVD	$4, R3
	UBFX	$16, R4, $4, R2
	LSL	R2, R3, R2			// D-cache line size in bytes
	AND	$0xf, R4, R4
	LSL	R4, R3, R4			// I-cache line size in bytes

	SUB	$1, R2, R5
	BIC	R5, R0, R7			// align start down to D line
dc_loop:
	DC	CVAU, R7
	ADD	R2, R7, R7
	CMP	R1, R7
	BLO	dc_loop
	DSB	ISH

	SUB	$1, R4, R5
	BIC	R5, R0, R7			// align start down to I line
ic_loop:
	WORD	$0xd50b7527			// ic ivau, x7
	ADD	R4, R7, R7
	CMP	R1, R7
	BLO	ic_loop
	DSB	ISH
	ISB	SY
	RET

// func cache_invalidate_data(start, end, line uint64)
TEXT ·cache_invalidate_data(SB),$0-24
	MOVD	start+0(FP), R0
	MOVD	end+8(FP), R1
	MOVD	line+16(FP), R2
invalidate:
	DC	IVAC, R0
	ADD	R2, R0, R0
	CMP	R1, R0
	BLO	invalidate
	DSB	SY
	RET

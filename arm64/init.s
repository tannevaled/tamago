// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkcpuinit

#include "arm64.h"
#include "go_asm.h"
#include "textflag.h"

TEXT cpuinit(SB),NOSPLIT|NOFRAME,$0
	MRS	CurrentEL, R0
	LSR	$2, R0, R0
	AND	$0b11, R0, R0

	// record the entry level, before any ERET, for the ENTRY-EL<n> witness
	// of the tests (entry_test.go); an initialized word, the image is not
	// zeroed here and the MMU is still off
	MOVD	$·entryEL(SB), R1
	MOVD	R0, (R1)

	// already at EL1
	CMP	$1, R0
	BEQ	init

	// keepmmu keeps the EL1 MMU state set up by firmware, which only exists
	// when firmware hands over at EL1: from EL2 or EL3 the firmware MMU
	// belongs to that level (SCTLR_EL2/TTBR0_EL2), while the EL1 translation
	// regime we would ERET to is in an unknown state, with no tables of ours
	// (keepmmu skips their setup). Refuse by parking the core: nothing, not
	// even a console, is available at this point to report it.
	MOVD	$const_keepMMU, R1
	CBNZ	R1, park

	// at EL2 (UEFI AArch64, hypervisors) SCR_EL3 is UNDEFINED
	CMP	$2, R0
	BEQ	el2

	// While tamago has been tested in EL3, we drop to EL1 to ease chain
	// loading from TF-A or bootloaders, as on AArch64 the OS is expected
	// to run at this level.
	//
	// Future tamago unikernels for TF-A replacement or Secure monitors can
	// branch here to remain in EL3 provided that EL1 register access is
	// replaced with EL3.

	// ARM Architecture Reference Manual ARMv8, for ARMv8-A architecture
	// profile.

	// D12.2.99 SCR_EL3, Secure Configuration Register
	MOVD	$0, R0

	// set Non-secure state according to build tag
	ORR	$(const_scrNS)<<0, R0

	ORR	$1<<10, R0	// set lower levels as AArch64
	ORR	$1<<5, R0	// set reserved bit
	ORR	$1<<4, R0	// set reserved bit
	WORD	$0xd51e1100	// msr scr_el3, x0

	// D12.2.44 HCR_EL2, Hypervisor Configuration Register
	MOVD	$1<<31, R0	// set EL1 level as AArch64
	WORD	$0xd51c1100	// msr HCR_EL2, x0

	// C5.2.19 SPSR_EL3, Saved Program Status Register (EL3)
	MOVD	$0, R0
	ORR	$0b1111<<6, R0	// mask exceptions/interrupts
	ORR	$0b0101<<0, R0	// set EL1h
	WORD	$0xd51e4000	// msr SPSR_EL3, x0

	// drop to EL1
	MOVD	$·cpuinit_el1(SB), R0
	WORD	$0xd51e4020	// msr ELR_EL3, x0
	ISB	SY
	ERET
el2:
	// D12.2.44 HCR_EL2, set EL1 level as AArch64
	MOVD	$1<<31, R0
	WORD	$0xd51c1100	// msr HCR_EL2, x0
	ISB	SY		// HCR_EL2 changes are only guaranteed visible after a context synchronization event

	// CPTR_EL2 (E2H=0 layout, HCR_EL2 written above): TFP=0 (no trap of
	// FP/SIMD), TTA=0, TCPAC=0. Its reset value is UNKNOWN (Neoverse N1
	// TRM 13.26), a set TFP would trap the FP/SIMD enable done by
	// CPACR_EL1 in fp.s.
	//
	// Same as Linux v6.12 arch/arm64/include/asm/el2_setup.h (:153 writes
	// 0x33ff): bits 13, 12, 9 and [7:0] are RES1 and TFP (bit 10) is
	// clear. Bit 8 is TZ when SVE exists and bit 12 is TSM when SME
	// exists, otherwise both are RES1 and must stay set (Neoverse N1 has
	// neither). Where the feature exists they are cleared so that SVE/SME
	// at EL1 does not trap to EL2, which has no vectors (el2_setup.h:296-298
	// clears TZ only if SVE is present, :317-319 TSM only if SME is).
	MOVD	$0x33ff, R0
	WORD	$0xd5380401	// mrs x1, ID_AA64PFR0_EL1
	LSR	$32, R1, R1
	ANDS	$0xf, R1, R1	// SVE, bits 35:32
	BEQ	nosve
	BIC	$(1<<8), R0, R0	// TZ
nosve:
	WORD	$0xd5380421	// mrs x1, ID_AA64PFR1_EL1
	LSR	$24, R1, R1
	ANDS	$0xf, R1, R1	// SME, bits 27:24
	BEQ	nosme
	BIC	$(1<<12), R0, R0	// TSM
nosme:
	WORD	$0xd51c1140	// msr CPTR_EL2, x0

	// D12.2.35 CNTHCTL_EL2, EL1PCTEN|EL1PCEN: no trap of EL1 timer access
	MOVD	$0b11, R0
	WORD	$0xd51ce100	// msr CNTHCTL_EL2, x0

	// VPIDR_EL2/VMPIDR_EL2 are what EL1 reads from MIDR_EL1/MPIDR_EL1;
	// their reset value is the real register (Neoverse N1 TRM, VPIDR_EL2
	// and VMPIDR_EL2 reset values) but a hypervisor may have changed it.
	MRS	MIDR_EL1, R0
	WORD	$0xd51c0000	// msr VPIDR_EL2, x0
	MRS	MPIDR_EL1, R0
	WORD	$0xd51c00a0	// msr VMPIDR_EL2, x0

	// HSTR_EL2 = 0: no trap of EL1/EL0 CP15 (AArch32) accesses;
	// CNTVOFF_EL2 = 0: virtual counter equals physical counter.
	// Encodings: N1 TRM register summary (HSTR_EL2 3,c1,4,c1,3;
	// CNTVOFF_EL2 3,c14,4,c0,3).
	MOVD	$0, R0
	WORD	$0xd51c1160	// msr HSTR_EL2, x0
	WORD	$0xd51ce060	// msr CNTVOFF_EL2, x0

	// MDCR_EL2 (3,c1,4,c1,1): all trap bits clear (no trap of debug, PMU
	// or trace accesses), HPMN = PMCR_EL0.N so that EL1 owns every
	// event counter (HPMN reserves counters for EL2 use, N1 TRM PMU
	// section). Without a PMU (ID_AA64DFR0_EL1.PMUVer 0 or 0xf) the
	// register is written as 0 and PMCR_EL0 is not touched.
	MOVD	$0, R0
	MRS	ID_AA64DFR0_EL1, R1
	UBFX	$8, R1, $4, R1
	CBZ	R1, mdcr
	CMP	$0xf, R1
	BEQ	mdcr
	MRS	PMCR_EL0, R1
	UBFX	$11, R1, $5, R0
mdcr:
	// E2PB [13:12] = 0b11 when statistical profiling is implemented
	// (ID_AA64DFR0_EL1.PMSVer [35:32] != 0): with E2PB = 0 EL1 accesses
	// to the profiling buffer trap to EL2, which has no vectors. Same
	// choice as Linux v6.12 el2_setup.h:72-84 (__init_el2_debug), with
	// MDCR_EL2_E2PB_MASK 0x3 and SHIFT 12 (kvm_arm.h:326-327).
	MRS	ID_AA64DFR0_EL1, R1
	UBFX	$32, R1, $4, R1
	CBZ	R1, nospe
	ORR	$(0b11<<12), R0, R0
nospe:
	WORD	$0xd51c1120	// msr MDCR_EL2, x0

	// ICC_SRE_EL2 (3,c12,4,c9,5) = Enable|SRE: with Enable clear, EL1
	// accesses to ICC_SRE_EL1 trap to EL2 (GIC architecture specification
	// IHI 0069, ICC_SRE_EL1 access conditions: "If ICC_SRE_EL2.Enable ==
	// 0, then accesses to ICC_SRE_EL1(NS) are trapped to EL2"), and
	// Enable is RAO only on some cores (it is on the N1). Only accessed
	// when the core has the GIC system register interface
	// (ID_AA64PFR0_EL1.GIC != 0), else the access is UNDEFINED. Read,
	// modify, write as Linux v6.12 el2_setup.h:123-126 does: DIB and DFB
	// (bits 2:1) keep the value the firmware left.
	MRS	ID_AA64PFR0_EL1, R1
	UBFX	$24, R1, $4, R1
	CBZ	R1, nogic
	WORD	$0xd53cc9a0	// mrs x0, ICC_SRE_EL2
	ORR	$1<<0, R0	// SRE
	ORR	$1<<3, R0	// Enable
	WORD	$0xd51cc9a0	// msr ICC_SRE_EL2, x0
nogic:

	// D12.2.100 SCTLR_EL1: the value left by firmware/hypervisor is
	// UNKNOWN, write a known one: RES1 bits only (29, 28, 23, 22, 20, 11),
	// i.e. MMU, caches, alignment and SP alignment checks off,
	// little-endian EL1/EL0, WXN clear. cpuinit_el1 then clears A and M.
	MOVD	$0x30d00800, R0
	MSR	R0, SCTLR_EL1

	// C5.2.18 SPSR_EL2, mask exceptions/interrupts, EL1h
	MOVD	$(0b1111<<6 | 0b0101), R0
	WORD	$0xd51c4000	// msr SPSR_EL2, x0

	MOVD	$·cpuinit_el1(SB), R0
	WORD	$0xd51c4020	// msr ELR_EL2, x0
	ISB	SY
	ERET
park:
	WFE
	B	park
init:
	B	·cpuinit_el1(SB)

TEXT ·cpuinit_el1(SB),NOSPLIT|NOFRAME,$0
	// D12.2.100 SCTLR_EL1, System Control Register (EL1)
	MRS	SCTLR_EL1, R0
	BIC	$const_sctlrClear, R0	// clear A, M unless keepmmu
	MSR	R0, SCTLR_EL1
	ISB	SY

	// set stack pointer
	MOVD	runtime∕goos·RamStart(SB), R1
	MOVD	R1, RSP
	MOVD	runtime∕goos·RamSize(SB), R1
	MOVD	runtime∕goos·RamStackOffset(SB), R2
	ADD	R1, RSP
	SUB	R2, RSP

	B	_rt0_tamago_start(SB)

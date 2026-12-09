// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Note: some of these functions are semantically inlined
// by the compiler (in src/cmd/compile/internal/gc/ssa.go).

#include "textflag.h" // TODO: can compile without it?

// func Load16(ptr *uint16) uint16
TEXT ·Load16(SB), NOSPLIT, $0-12
    MOVQ   ptr+0(FP), BX
    XORQ   AX, AX
    MOVW   0(BX), AX
    MOVW   AX, ret+8(FP)
    RET

// func Loadint16(ptr *int16) int16
TEXT ·Loadint16(SB), NOSPLIT, $0-12
    MOVQ   ptr+0(FP), BX
    XORQ   AX, AX
    MOVW   0(BX), AX
    SHLQ   $48, AX
    SARQ   $48, AX
    MOVW   AX, ret+8(FP)
    RET

// uint16 Xadd16(uint16 volatile *val, int16 delta)
// Atomically:
//     *val += delta;
//     return *val;
TEXT ·Xadd16(SB), NOSPLIT, $0-12
    MOVQ    ptr+0(FP), BX
    MOVW    delta+8(FP), AX
    MOVW    AX, CX
    LOCK
    XADDW   AX, 0(BX)
    ADDW    CX, AX
    MOVW    AX, ret+10(FP)
    RET

// func Store16(ptr *uint16, val uint16)
TEXT ·Store16(SB), NOSPLIT, $0-10
    MOVQ   ptr+0(FP), BX
    MOVW   val+8(FP), AX
    XCHGW  AX, 0(BX)
    RET

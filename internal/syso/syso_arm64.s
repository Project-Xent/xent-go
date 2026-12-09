//go:build windows && arm64 && !dev && !hot

#include "textflag.h"

TEXT ·CallPtr(SB),NOSPLIT,$0-8
	MOVD	$gx_call(SB), R0
	MOVD	R0, ret+0(FP)
	RET

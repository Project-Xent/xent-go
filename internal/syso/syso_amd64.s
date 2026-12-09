//go:build windows && amd64 && !dev && !hot

#include "textflag.h"

TEXT ·CallPtr(SB),NOSPLIT,$0-8
	LEAQ	gx_call(SB), AX
	MOVQ	AX, ret+0(FP)
	RET

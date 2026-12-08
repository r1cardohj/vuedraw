//go:build windows && arm64

#include "textflag.h"

TEXT ·windowsUiaFromPointThunk(SB), NOSPLIT|NOFRAME, $0-0
	MOVD R1, R3
	FMOVD F0, R1
	FMOVD F1, R2
	MOVD $·windowsUiaFromPointCallback(SB), R9
	MOVD (R9), R9
	B (R9)

TEXT ·windowsUiaThunks(SB), NOSPLIT, $0-8
	MOVD $·windowsUiaFromPointThunk(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·windowsUiaTextFromPointThunk(SB), NOSPLIT|NOFRAME, $0-0
	MOVD R1, R3
	FMOVD F0, R1
	FMOVD F1, R2
	MOVD $·windowsUiaTextFromPointCallback(SB), R9
	MOVD (R9), R9
	B (R9)

TEXT ·windowsUiaTextFromPointAddress(SB), NOSPLIT, $0-8
	MOVD $·windowsUiaTextFromPointThunk(SB), R0
	MOVD R0, ret+0(FP)
	RET

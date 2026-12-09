//go:build windows && amd64

#include "textflag.h"

// ElementProviderFromPoint receives x/y in XMM registers; Go callbacks
// receive their bit patterns in the corresponding integer argument registers.
TEXT ·windowsUiaFromPointThunk(SB), NOSPLIT|NOFRAME, $0-0
	MOVQ X1, DX
	MOVQ X2, R8
	MOVQ ·windowsUiaFromPointCallback(SB), AX
	JMP AX

TEXT ·windowsUiaThunks(SB), NOSPLIT, $0-8
	LEAQ ·windowsUiaFromPointThunk(SB), AX
	MOVQ AX, ret+0(FP)
	RET

TEXT ·windowsUiaTextFromPointThunk(SB), NOSPLIT|NOFRAME, $0-0
	MOVQ X1, DX
	MOVQ X2, R8
	MOVQ ·windowsUiaTextFromPointCallback(SB), AX
	JMP AX

TEXT ·windowsUiaTextFromPointAddress(SB), NOSPLIT, $0-8
	LEAQ ·windowsUiaTextFromPointThunk(SB), AX
	MOVQ AX, ret+0(FP)
	RET

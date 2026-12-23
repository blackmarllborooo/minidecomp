package decomp

import (
	"fmt"

	"golang.org/x/arch/arm64/arm64asm"
)

func disassembleARM64(baseAddr uint64, data []byte) ([]Instruction, error) {
	if len(data)%4 != 0 {
		return nil, fmt.Errorf("ARM64 text size %d is not a multiple of 4", len(data))
	}

	instructions := make([]Instruction, 0, len(data)/4)
	for pos := 0; pos < len(data); pos += 4 {
		pc := baseAddr + uint64(pos)
		inst, err := arm64asm.Decode(data[pos : pos+4])
		if err != nil {
			return nil, fmt.Errorf("decode instruction at %#x: %w", pc, err)
		}

		instructions = append(instructions, Instruction{
			PC:   pc,
			Inst: inst,
		})
	}

	return instructions, nil
}

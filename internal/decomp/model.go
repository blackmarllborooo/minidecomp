package decomp

import "golang.org/x/arch/arm64/arm64asm"

type Function struct {
	Name   string
	Start  uint64
	End    uint64
	Type   uint8
	Blocks []BaseBlock
}

func (f Function) InstructionCount() uint64 {
	return (f.End - f.Start) / 4
}

type BaseBlock struct {
	Start  uint64
	LastPC uint64

	// NextAddr contains zero, one, or two possible successor addresses.
	NextAddr []uint64

	Instructions []Instruction
}

type Instruction struct {
	PC uint64
	arm64asm.Inst
}

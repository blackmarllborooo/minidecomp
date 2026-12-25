package decomp

import (
	"fmt"

	"golang.org/x/arch/arm64/arm64asm"
)

type opType arm64asm.Op
type ops []arm64asm.Arg

// IR - intermediate representation
type IR struct {
	OpType   opType
	Operands ops
}

func getIrFromInst(inst Instruction) (ir IR, err error) {
	hasArgs := false
	for _, arg := range inst.Args {
		if arg != nil {
			hasArgs = true
			break
		}
	}
	if !hasArgs {
		return ir, fmt.Errorf("getIrFromInst: the instruction has no arguments")
	}

	switch inst.Op {
	case arm64asm.RET: // save only op
	case arm64asm.ADD, arm64asm.MOV:
		ir.Operands, err = irArgs(inst.Args)
		if err != nil {
			return IR{}, err
		}
	default:
		return IR{}, fmt.Errorf("getIrFromInst: unsupported op type: %v", inst.Op)
	}

	ir.OpType = opType(inst.Op)

	return
}

func irArgs(args arm64asm.Args) (ops, error) {
	res := make(ops, 0, len(args))
	for _, a := range args {
		switch a := a.(type) {
		case arm64asm.Reg, arm64asm.RegSP, arm64asm.Imm:
			res = append(res, a)
		default:
			if a == nil {
				continue
			}
			return nil, fmt.Errorf("irArgs: unknown operation argument: %T", a)
		}
	}
	return res, nil
}

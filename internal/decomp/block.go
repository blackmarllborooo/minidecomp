package decomp

import (
	"cmp"
	"fmt"
	"slices"

	"golang.org/x/arch/arm64/arm64asm"
)

func fillFunBlocks(allInst []Instruction, fns []Function) (err error) {
	for i := range fns {
		fn := &fns[i]
		fni := make([]Instruction, 0, fn.InstructionCount())

		for _, inst := range allInst {
			// need to check whether the inst is include in the start-end range fn
			if inst.PC >= fn.Start && inst.PC < fn.End {
				fni = append(fni, inst)
			}
		}

		if !(len(fni) > 0) {
			return fmt.Errorf("fillFunBlocks: function %s a does not have an insts", fn.Name)
		}

		slices.SortFunc(fni, func(a, b Instruction) int {
			return cmp.Compare(a.PC, b.PC)
		})
		fn.Blocks, err = classifyArm64(fni)
		if err != nil {
			return
		}
	}
	return nil
}

func classifyArm64(insts []Instruction) ([]BaseBlock, error) {
	var bbs []BaseBlock
	startIdx := 0

	for i, inst := range insts {
		switch inst.Op {
		case arm64asm.CBNZ, arm64asm.CBZ, arm64asm.B:
			argIndex := 0
			var nextAddr []uint64

			if inst.Op == arm64asm.CBNZ || inst.Op == arm64asm.CBZ {
				argIndex = 1
				nextAddr = append(nextAddr, inst.PC+4)
			}

			if target, ok := inst.Args[argIndex].(arm64asm.PCRel); ok {
				nextAddr = append(nextAddr, uint64(int64(inst.PC)+int64(target)))
			} else {
				return nil, fmt.Errorf("classifyArm64: unsupported type of jump transition")
			}

			bbs = append(bbs, BaseBlock{
				Start:        insts[startIdx].PC,
				LastPC:       inst.PC,
				Instructions: insts[startIdx : i+1],
				NextAddr:     nextAddr,
			})
			startIdx = i + 1

		case arm64asm.RET:
			bbs = append(bbs, BaseBlock{
				Start:        insts[startIdx].PC,
				LastPC:       inst.PC,
				Instructions: insts[startIdx : i+1],
				NextAddr:     nil,
			})
			startIdx = i + 1
		}
	}

	if startIdx < len(insts) {
		bbs = append(bbs, BaseBlock{
			Start:        insts[startIdx].PC,
			LastPC:       insts[len(insts)-1].PC,
			Instructions: insts[startIdx:],
		})
	}

	return bbs, nil
}

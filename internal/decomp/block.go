package decomp

import "fmt"

func fillFunBlocks(allInst []Instruction, fns []Function) error {
	for i := range fns {
		fn := &fns[i]

		block := BaseBlock{
			Start:    fn.Start,
			NextAddr: []uint64{},
		}

		for _, inst := range allInst {
			// need to check whether the inst is include in the start-end range fn
			if inst.PC >= fn.Start && inst.PC < fn.End {
				block.Instructions = append(block.Instructions, inst)
			}
		}

		if !(len(block.Instructions) > 0) {
			return fmt.Errorf("fillFunBlocks: function %s a does not have an insts", fn.Name)
		}

		block.LastPC = block.Instructions[len(block.Instructions)-1].PC
		fn.Blocks = append(fn.Blocks, block)
	}
	return nil
}

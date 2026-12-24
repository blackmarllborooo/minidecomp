package decomp

import "debug/macho"

type Result struct {
	CPU          macho.Cpu
	Instructions []Instruction
	Functions    []Function
}

func Analyze(path string) (Result, error) {
	img, err := loadImage(path)
	if err != nil {
		return Result{}, err
	}

	instructions, err := disassembleARM64(img.Text.Addr, img.Text.Data)
	if err != nil {
		return Result{}, err
	}

	functions := recoverFunctions(img.Symbols, img.Text.Addr, img.Text.Size)
	if err := fillFunBlocks(instructions, functions); err != nil {
		return Result{}, err
	}

	return Result{
		CPU:          img.CPU,
		Instructions: instructions,
		Functions:    functions,
	}, nil
}

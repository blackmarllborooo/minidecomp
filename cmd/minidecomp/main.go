package main

import (
	"fmt"
	"os"

	"minidecomp/internal/decomp"
)

func main() {
	result, err := decomp.Analyze("bin-layout/add")
	if err != nil {
		fmt.Fprintln(os.Stderr, "minidecomp:", err)
		os.Exit(1)
	}

	// fmt.Printf("CPU arch - %v\n", result.CPU)
	// for _, instruction := range result.Instructions {
	// 	fmt.Println(instruction.Args, instruction.Enc, instruction.Op)
	// }

	// fmt.Println("\n")

	for _, function := range result.Functions {
		fmt.Printf(
			"name: %-10q | start: %-#12x | end: %-#12x |"+
				"quantity ins: %-5d | type: %-#5x\nBblocks: %-12v\n\n",
			function.Name,
			function.Start,
			function.End,
			function.InstructionCount(),
			function.Type,
			function.Blocks,
		)
	}

}

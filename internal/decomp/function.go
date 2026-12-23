package decomp

import (
	"cmp"
	"debug/macho"
	"slices"
)

const (
	nStab = 0xe0
	nType = 0x0e
	nSect = 0x0e
)

func recoverFunctions(symbols []macho.Symbol, textStart, textSize uint64) []Function {
	textEnd := textStart + textSize
	selected := make([]macho.Symbol, 0)

	for _, symbol := range symbols {
		if symbol.Value < textStart || symbol.Value >= textEnd {
			continue
		}
		// Skip a record if it is STABS or if it is not
		// a regular character defined in the section.
		if symbol.Type&nStab != 0 || symbol.Type&nType != nSect {
			continue
		}

		selected = append(selected, symbol)
	}

	slices.SortFunc(selected, func(a, b macho.Symbol) int {
		return cmp.Compare(a.Value, b.Value)
	})

	functions := make([]Function, 0, len(selected))
	for i, symbol := range selected {
		functionEnd := textEnd
		if i+1 < len(selected) {
			functionEnd = selected[i+1].Value
		}

		functions = append(functions, Function{
			Name:  symbol.Name,
			Start: symbol.Value,
			End:   functionEnd,
			Type:  symbol.Type,
		})
	}

	return functions
}

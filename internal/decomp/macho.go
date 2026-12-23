package decomp

import (
	"debug/macho"
	"fmt"
)

type image struct {
	CPU     macho.Cpu
	Text    textSection
	Symbols []macho.Symbol
}

type textSection struct {
	Addr uint64
	Size uint64
	Data []byte
}

const (
	machCodeSec = "__text"
	machCodeSeg = "__TEXT"
)

func loadImage(path string) (img image, err error) {
	file, err := macho.Open(path)
	if err != nil {
		return image{}, fmt.Errorf("open Mach-O %q: %w", path, err)
	}
	defer func() {
		if closeErr := file.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close Mach-O %q: %w", path, closeErr)
		}
	}()

	if file.Cpu != macho.CpuArm64 {
		return image{}, fmt.Errorf("unsupported CPU %s: expected ARM64", file.Cpu)
	}

	section := file.Section(machCodeSec)
	if section == nil {
		return image{}, fmt.Errorf("section %s not found", machCodeSec)
	}
	if section.Seg != machCodeSeg {
		return image{}, fmt.Errorf(
			"section %s belongs to %s instead of %s",
			machCodeSec,
			section.Seg,
			machCodeSeg,
		)
	}

	data, err := section.Data()
	if err != nil {
		return image{}, fmt.Errorf("read %s,%s: %w", machCodeSeg, machCodeSec, err)
	}

	img = image{
		CPU: file.Cpu,
		Text: textSection{
			Addr: section.Addr,
			Size: section.Size,
			Data: data,
		},
	}
	if file.Symtab != nil {
		img.Symbols = file.Symtab.Syms
	}

	return img, nil
}

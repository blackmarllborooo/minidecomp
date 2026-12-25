package decomp

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/arch/arm64/arm64asm"
)

func TestGetIrFromInst(t *testing.T) {
	tests := []struct {
		name    string
		inst    Instruction
		wantIR  IR
		wantErr string
	}{
		{
			name:    "instruction has no arguments",
			inst:    Instruction{},
			wantErr: "getIrFromInst: the instruction has no arguments",
		},
		{
			name: "instruction has only nil arguments",
			inst: Instruction{Inst: arm64asm.Inst{
				Op:   arm64asm.RET,
				Args: arm64asm.Args{nil, nil},
			}},
			wantErr: "getIrFromInst: the instruction has no arguments",
		},
		{
			name: "unsupported operation",
			inst: Instruction{Inst: arm64asm.Inst{
				Op:   arm64asm.SUB,
				Args: arm64asm.Args{arm64asm.X0},
			}},
			wantErr: "getIrFromInst: unsupported op type:",
		},
		{
			name: "ret saves only operation",
			inst: Instruction{Inst: arm64asm.Inst{
				Op:   arm64asm.RET,
				Args: arm64asm.Args{arm64asm.X30},
			}},
			wantIR: IR{OpType: opType(arm64asm.RET)},
		},
		{
			name: "add keeps register and immediate operands",
			inst: Instruction{Inst: arm64asm.Inst{
				Op: arm64asm.ADD,
				Args: arm64asm.Args{
					arm64asm.X0,
					arm64asm.RegSP(arm64asm.SP),
					arm64asm.Imm{Imm: 4, Decimal: true},
					nil,
				},
			}},
			wantIR: IR{
				OpType: opType(arm64asm.ADD),
				Operands: ops{
					arm64asm.X0,
					arm64asm.RegSP(arm64asm.SP),
					arm64asm.Imm{Imm: 4, Decimal: true},
				},
			},
		},
		{
			name: "mov keeps operands",
			inst: Instruction{Inst: arm64asm.Inst{
				Op:   arm64asm.MOV,
				Args: arm64asm.Args{arm64asm.X1, arm64asm.Imm{Imm: 8}},
			}},
			wantIR: IR{
				OpType: opType(arm64asm.MOV),
				Operands: ops{
					arm64asm.X1,
					arm64asm.Imm{Imm: 8},
				},
			},
		},
		{
			name: "unknown operation argument",
			inst: Instruction{Inst: arm64asm.Inst{
				Op:   arm64asm.MOV,
				Args: arm64asm.Args{arm64asm.Imm64{Imm: 1}},
			}},
			wantErr: "irArgs: unknown operation argument:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getIrFromInst(tt.inst)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("getIrFromInst() unexpected error = %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("getIrFromInst() error = nil, want error containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("getIrFromInst() error = %q, want containing %q", err, tt.wantErr)
				}
			}

			if !reflect.DeepEqual(got, tt.wantIR) {
				t.Errorf("getIrFromInst() IR = %#v, want %#v", got, tt.wantIR)
			}
		})
	}
}

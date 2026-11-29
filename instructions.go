package main

import (
	"math"
)

type ArithmeticTarget int

const (
	A ArithmeticTarget = iota
	B
	C
	D
	E
	H
	L
)

type Instruction int

const (
	ADD Instruction = iota
	ADDHL
	ADC
	SUB
	SBC
	AND
	OR
	XOR
	CP
	INC
	DEC
	CCF
	SCF
	RRA
	RLA
	RRCA
	RRLA
	CPL
	BIT
	RESET
	SET
	SRL
	RR
	RL
	RRC
	RLC
	SRA
	SLA
	SWAP
)

func InstructionFunction(I Instruction) {

}

type CPU struct {
}

func (cpu *CPU) execute(instruct Instruction, value ArithmeticTarget, reg Registers) {
	switch instruct {
	case ADD:
		switch value {
		case C:
			value := reg.c
			newValue := cpu.add(value, reg)
			reg.a = newValue

		}
		//more cases to come

	}
}
func add8(a, b uint8) (uint8, bool) {
	var ov bool = false
	if a > math.MaxUint8-b {
		ov = true
	}
	return a + b, ov
}

func (cpu *CPU) add(value uint8, reg Registers) uint8 {
	newValue, overflow := add8(value, reg.a)
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = false
	reg.f.Carry = overflow
	reg.f.HalfCarry = (reg.a&0xF)+(value&0xF) > 0xF // recheck this line TODO and write 10 implementations tonight
	return newValue
}

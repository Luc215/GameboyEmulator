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
	ADD   Instruction = iota // done
	ADDHL                    // done
	ADC                      // done
	SUB                      // done
	SBC                      // done
	AND                      // done
	OR                       // done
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
			newValue := cpu.add(value, &reg)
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
func sub8(a, b uint8) (uint8, bool) {
	var ov bool = false
	if a < b {
		ov = true
	}
	return a - b, ov
}

func (cpu *CPU) add(value uint8, reg *Registers) uint8 {
	newValue, overflow := add8(value, reg.a)
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = false
	reg.f.Carry = overflow
	reg.f.HalfCarry = (reg.a&0xF)+(value&0xF) > 0xF
	return newValue
}

func (cpu *CPU) addHL(value uint8, reg *Registers) {
	newValue := uint16(value) + reg.getHL()
	reg.f.Subtraction = false
	reg.f.Carry = uint16(value) > math.MaxUint16-reg.getHL()
	reg.f.HalfCarry = (reg.getHL()&0xF)+(uint16(value)&0xF) > 0xF
	reg.setHL(uint16(newValue))
}
func (cpu *CPU) adc(value uint8, reg *Registers) uint8 {
	newValue, overflow := add8(value, reg.a)
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = false
	reg.f.Carry = overflow
	reg.f.HalfCarry = (reg.a&0xF)+(value&0xF) > 0xF
	if overflow {
		return newValue + 1
	}
	return newValue
}
func (cpu *CPU) sub(value uint8, reg *Registers) uint8 {
	newValue, overflow := sub8(value, reg.a)
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = true
	reg.f.Carry = overflow
	reg.f.HalfCarry = (reg.a&0xF)+(value&0xF) > 0xF
	return newValue
}
func (cpu *CPU) sbc(value uint8, reg *Registers) uint8 {
	newValue, overflow := sub8(value, reg.a)
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = true
	reg.f.Carry = overflow
	reg.f.HalfCarry = (reg.a&0xF)+(value&0xF) > 0xF
	if overflow {
		return newValue + 1
	}
	return newValue
}
func (cpu *CPU) and(value uint8, reg *Registers) uint8 {
	newValue := value & reg.a
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = false
	reg.f.Carry = false
	reg.f.HalfCarry = false
	return newValue
}
func (cpu *CPU) or(value uint8, reg *Registers) uint8 {
	newValue := value | reg.a
	reg.f.Zero = newValue == 0
	reg.f.Subtraction = false
	reg.f.Carry = false
	reg.f.HalfCarry = false
	return newValue
}

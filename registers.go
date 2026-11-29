package main

type Registers struct {
	a uint8
	b uint8
	c uint8
	d uint8
	e uint8
	f FlagRegisters
	h uint8
	l uint8
}
type FlagRegisters struct {
	Zero        bool // bit 7
	Subtraction bool // bit 6
	HalfCarry   bool // bit 5
	Carry       bool // bit 4
}

func (r *Registers) getBC() uint16 {
	return uint16(r.b)<<8 | uint16(r.c)
}
func (r *Registers) setBC(value uint16) {
	r.b = uint8((value & 0xFF00) >> 8) // gets top
	r.c = uint8((value & 0xFF))        // gets bottom
}
func (r *Registers) getAF() uint16 {
	return uint16(r.a)<<8 | uint16(r.f.convertuint8())
}
func (r *Registers) setAF(value uint16) {
	r.a = uint8((value & 0xFF00) >> 8)
	r.f.convertFlagRegister(uint8(value & 0xFF))
}
func (r *Registers) getDE() uint16 {
	return uint16(r.d)<<8 | uint16(r.e)
}
func (r *Registers) setDE(value uint16) {
	r.d = uint8((value & 0xFF00) >> 8)
	r.e = uint8((value & 0xFF))

}
func (r *Registers) getHL() uint16 {
	return uint16(r.h)<<8 | uint16(r.l)
}
func (r *Registers) setHL(value uint16) {
	r.h = uint8((value & 0xFF00) >> 8)
	r.l = uint8((value & 0xFF))
}

func (flag *FlagRegisters) convertuint8() uint8 {
	var zero int
	var subtraction int
	var halfCarry int
	var carry int

	if flag.Zero {
		zero = 1
	} else {
		zero = 0
	}
	if flag.Subtraction {
		subtraction = 1
	} else {
		subtraction = 0
	}
	if flag.HalfCarry {
		halfCarry = 1
	} else {
		halfCarry = 0
	}
	if flag.Carry {
		carry = 1
	} else {
		carry = 0
	}
	return uint8(zero<<7 | subtraction<<6 | halfCarry<<5 | carry<<4)

}
func (flag *FlagRegisters) convertFlagRegister(val uint8) {
	zero1 := ((val >> 7) & 0b1) != 0
	subtract1 := ((val >> 6) & 0b1) != 0
	halfCarry1 := ((val >> 5) & 0b1) != 0
	carry1 := ((val >> 4) & 0b1) != 0

	flag.Zero = zero1
	flag.Subtraction = subtract1
	flag.HalfCarry = halfCarry1
	flag.Carry = carry1

}

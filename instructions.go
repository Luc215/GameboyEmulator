package main

type register int

const (
	A register = iota
	B
	C
	D
	E
	H
	L
)

type instruction int

const (
	ADD instruction = iota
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

func execute(instruct instruction, reg register) {
	switch instruct {
	case ADD:
		switch reg {
		case A:
		}

	}
}

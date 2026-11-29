package cpu

import "fmt"

func lookupOpcode(opcode uint16) (Opcode, bool) {
	for _, op := range opcodes {
		if (opcode & op.mask) == op.value {
			return op, true
		}
	}
	return Opcode{}, false
}

// Execute runs a single opcode using direct switch dispatch.
func (c *CPU) Execute(opcode uint16) error {
	switch opcode & 0xF000 {
	case 0x0000:
		switch opcode & 0x00F0 {
		case 0x00C0:
			return op00CN(c, opcode)
		case 0x00D0:
			return op00DN(c, opcode)
		}
		switch opcode {
		case 0x00E0:
			return op00E0(c, opcode)
		case 0x00EE:
			return op00EE(c, opcode)
		case 0x00FB:
			return op00FB(c, opcode)
		case 0x00FC:
			return op00FC(c, opcode)
		case 0x00FE:
			return op00FE(c, opcode)
		case 0x00FF:
			return op00FF(c, opcode)
		}
	case 0x1000:
		return op1NNN(c, opcode)
	case 0x2000:
		return op2NNN(c, opcode)
	case 0x3000:
		return op3XNN(c, opcode)
	case 0x4000:
		return op4XNN(c, opcode)
	case 0x5000:
		switch opcode & 0x000F {
		case 0x0:
			return op5XY0(c, opcode)
		case 0x2:
			return op5XY2(c, opcode)
		case 0x3:
			return op5XY3(c, opcode)
		case 0x4:
			return op5XY4(c, opcode)
		}
	case 0x6000:
		return op6XNN(c, opcode)
	case 0x7000:
		return op7XNN(c, opcode)
	case 0x8000:
		switch opcode & 0x000F {
		case 0x0:
			return op8XY0(c, opcode)
		case 0x1:
			return op8XY1(c, opcode)
		case 0x2:
			return op8XY2(c, opcode)
		case 0x3:
			return op8XY3(c, opcode)
		case 0x4:
			return op8XY4(c, opcode)
		case 0x5:
			return op8XY5(c, opcode)
		case 0x6:
			return op8XY6(c, opcode)
		case 0x7:
			return op8XY7(c, opcode)
		case 0xE:
			return op8XYE(c, opcode)
		}
	case 0x9000:
		if opcode&0x000F == 0 {
			return op9XY0(c, opcode)
		}
	case 0xA000:
		return opANNN(c, opcode)
	case 0xB000:
		return opBNNN(c, opcode)
	case 0xC000:
		return opCXNN(c, opcode)
	case 0xD000:
		return opDXYN(c, opcode)
	case 0xE000:
		switch opcode & 0x00FF {
		case 0x9E:
			return opEX9E(c, opcode)
		case 0xA1:
			return opEXA1(c, opcode)
		}
	case 0xF000:
		switch opcode {
		case 0xF000:
			return opF000(c, opcode)
		case 0xF002:
			return opFX02(c, opcode)
		}
		switch opcode & 0x00FF {
		case 0x01:
			return opFX01(c, opcode)
		case 0x07:
			return opFX07(c, opcode)
		case 0x0A:
			return opFX0A(c, opcode)
		case 0x15:
			return opFX15(c, opcode)
		case 0x18:
			return opFX18(c, opcode)
		case 0x1E:
			return opFX1E(c, opcode)
		case 0x29:
			return opFX29(c, opcode)
		case 0x30:
			return opFX30(c, opcode)
		case 0x33:
			return opFX33(c, opcode)
		case 0x3A:
			return opFX3A(c, opcode)
		case 0x55:
			return opFX55(c, opcode)
		case 0x65:
			return opFX65(c, opcode)
		case 0x75:
			return opFX75(c, opcode)
		case 0x85:
			return opFX85(c, opcode)
		}
	}
	return fmt.Errorf("unknown opcode %04X", opcode)
}

func (c *CPU) DecodeAndExecute(opcode uint16) (Opcode, error) {
	err := c.Execute(opcode)
	if op, ok := lookupOpcode(opcode); ok {
		return op, err
	}
	return Opcode{}, err
}

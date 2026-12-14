// Package intcode is the 2019 Intcode VM: memory grows on demand, Run executes
// until the program halts or needs input it does not have.
package intcode

type VM struct {
	Mem    []int
	PC     int
	Base   int
	In     []int // pending input; Run consumes from the front
	Halted bool
}

// New returns a VM with a copy of prog loaded.
func New(prog []int) *VM { return &VM{Mem: append([]int(nil), prog...)} }

// Clone returns an independent copy (memory, registers and pending input).
func (m *VM) Clone() *VM {
	c := *m
	c.Mem = append([]int(nil), m.Mem...)
	c.In = append([]int(nil), m.In...)
	return &c
}

func (m *VM) grow(i int) {
	if i < 0 {
		panic("intcode: negative address")
	}
	if i >= len(m.Mem) {
		m.Mem = append(m.Mem, make([]int, i+1-len(m.Mem))...)
	}
}

func (m *VM) addr(n int) int { // address of parameter n (1-based) in the current instruction
	var a int
	switch mode := m.Mem[m.PC] / (100 * pow10(n)) % 10; mode {
	case 0:
		m.grow(m.PC + n)
		a = m.Mem[m.PC+n]
	case 1:
		a = m.PC + n
	case 2:
		m.grow(m.PC + n)
		a = m.Base + m.Mem[m.PC+n]
	default:
		panic("intcode: bad parameter mode")
	}
	m.grow(a)
	return a
}

func pow10(n int) int {
	v := 1
	for ; n > 1; n-- {
		v *= 10
	}
	return v
}

// Run executes until halt or until an input instruction finds In empty, and
// returns the outputs produced meanwhile. Append to In and call Run again to resume.
func (m *VM) Run(in ...int) (out []int) {
	m.In = append(m.In, in...)
	for !m.Halted {
		m.grow(m.PC)
		switch op := m.Mem[m.PC] % 100; op {
		case 1:
			m.Mem[m.addr(3)] = m.Mem[m.addr(1)] + m.Mem[m.addr(2)]
			m.PC += 4
		case 2:
			m.Mem[m.addr(3)] = m.Mem[m.addr(1)] * m.Mem[m.addr(2)]
			m.PC += 4
		case 3:
			if len(m.In) == 0 {
				return
			}
			m.Mem[m.addr(1)] = m.In[0]
			m.In = m.In[1:]
			m.PC += 2
		case 4:
			out = append(out, m.Mem[m.addr(1)])
			m.PC += 2
		case 5, 6:
			if (m.Mem[m.addr(1)] != 0) == (op == 5) {
				m.PC = m.Mem[m.addr(2)]
			} else {
				m.PC += 3
			}
		case 7:
			m.Mem[m.addr(3)] = b2i(m.Mem[m.addr(1)] < m.Mem[m.addr(2)])
			m.PC += 4
		case 8:
			m.Mem[m.addr(3)] = b2i(m.Mem[m.addr(1)] == m.Mem[m.addr(2)])
			m.PC += 4
		case 9:
			m.Base += m.Mem[m.addr(1)]
			m.PC += 2
		case 99:
			m.Halted = true
		default:
			panic("intcode: bad opcode")
		}
	}
	return
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

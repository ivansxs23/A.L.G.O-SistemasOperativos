package estructuras

type Pcb struct {
	Pid             int
	Program_counter int
	Quantum         int
	Registros       *Registros
	Estado          string
}

type Pcb_contexto struct {
	Pid             int        `json:"Pid"`
	Program_counter int        `json:"Program_counter"`
	Quantum         int        `json:"Quantum"`
	Registros       *Registros `json:"Registros"`
	Estado          string     `json:"Estado"`
}

type Registros struct {
	Program_counter int
	Ax              uint8
	Bx              uint8
	Cx              uint8
	Dx              uint8
	Eax             uint32
	Ebx             uint32
	Ecx             uint32
	Edx             uint32
	Si              uint32
	Di              uint32
}

type Instruccion struct {
	Operacion string
	Operando  []string
}

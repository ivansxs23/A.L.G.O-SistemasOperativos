package estructuras

type Pcb struct {
	Pid             int
	Program_counter int
	QuantumRestante int
	AX              uint8
	BX              uint8
	CX              uint8
	DX              uint8
	EAX             uint32
	EBX             uint32
	ECX             uint32
	EDX             uint32
	SI              uint32
	DI              uint32
	Estado          string
}

type Pcb_contexto struct {
	Pid             int     `json:"Pid"`
	Program_counter int     `json:"Program_counter"`
	AX              uint8   `json:"AX"`
	BX              uint8   `json:"BX"`
	CX              uint8   `json:"CX"`
	DX              uint8   `json:"DX"`
	EAX             uint32  `json:"EAX"`
	EBX             uint32  `json:"EBX"`
	ECX             uint32  `json:"ECX"`
	EDX             uint32  `json:"EDX"`
	SI              uint32  `json:"SI"`
	DI              uint32  `json:"DI"`
	Bloqueo         *Motivo `json:"Motivo"`
}

type Motivo struct {
	Motivo     string `json:"Motivo"`
	Parametro1 string `json:"Parametro1"`
	Parametro2 string `json:"Parametro2"`
	Parametro3 string `json:"Parametro3"`
	Parametro4 string `json:"Parametro4"`
	Parametro5 string `json:"Parametro5"`
}

type Pedir_instruccion_memoria struct {
	Pid             int `json:"Pid"`
	Program_counter int `json:"Program_counter"`
}

type Path_proceso struct {
	Pid          int    `json:"Pid"`
	Path_proceso string `json:"Path_proceso"`
}

type Instruccion_memoria struct {
	Instruccion string `json:"Instruccion"`
}

type Registros struct {
	Program_counter int
	AX              uint8
	BX              uint8
	CX              uint8
	DX              uint8
	EAX             uint32
	EBX             uint32
	ECX             uint32
	EDX             uint32
	SI              uint32
	DI              uint32
}

type Interfaz struct {
	Nombre          string
	Tipo            string `json:"Type"`
	UnidadesTrabajo int    `json:"Unit_work_time"`
	Ip              string `json:"Ip"`
	Port            int    `json:"Port"`
}

const (
	Generic = "generic"
	Stdin   = "stdin"
	Stdout  = "stdout"
)

type IOConfig struct {
	Interfaces []Interfaz `json:"interfaces"`
}

type Resize struct {
	Pid    int `json:"Pid"`
	Ajuste int `json:"Ajuste"`
}

type Pedido_lectura_memoria struct {
	Pid            int `json:"Pid"`
	Numero_pagina  int `json:"Numero_pagina"`
	Dezplazamiento int `json:"Dezplazamiento"`
}

type Respuesta_lectura_memoria struct {
	Valor string `json:"Valor"`
}

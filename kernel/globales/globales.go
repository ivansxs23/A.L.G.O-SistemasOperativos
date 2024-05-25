package globales

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

var Pid int = 0 //Process ID

var ListaNew []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaReady []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaReadyAux []*estructuras.Pcb = make([]*estructuras.Pcb, 0)

// podria cambiarse la declaración
var ListaTiemposAux = make(map[int]int) //[pid]tiempo

var ListaExecute []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaBlocked []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaExit []*estructuras.Pcb = make([]*estructuras.Pcb, 0)

var ListaBlockedRecursos = make(map[string][]*estructuras.Pcb) // [recurso]pcb

var Semaforo sync.WaitGroup
var SemMulti chan estructuras.Pcb
var HayPCBsEnNew = make(chan int)
var ReadyQueue = make(chan estructuras.Pcb, 10)
var EstadoProceso = make(map[int]string)

var CanalParaEjecutar = make(chan int, 1)

var CanalBloqueado = make(chan int, 1)

var ListaInterfacesGenericas = make(map[string]int)
var ListaInterfacesGeneral []*Io = make([]*Io, 0)

var MutexNew sync.Mutex
var MutexReady sync.Mutex
var MutexProcesos sync.Mutex

var Recursos_disponibles []*Recurso = make([]*Recurso, 0)

//var MutexExecute sync.Mutex
//var MutexBlocked sync.Mutex
//var MutexExit sync.Mutex

type Io struct {
	Nombre string
	Tipo   string
	Ip     string
	Port   int
}

type Recurso struct {
	Nombre    string
	Instancia int
}

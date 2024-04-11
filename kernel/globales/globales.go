package globales

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

var Pid int = 0 //Process ID

var ListaNew []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaReady []*estructuras.Pcb = make([]*estructuras.Pcb, 0)

var Semaforo sync.WaitGroup

var SemMulti chan estructuras.Pcb

var HayPCBsEnNew = make(chan int)

var ReadyQueue = make(chan estructuras.Pcb, 10)

var EstadoProceso = make(map[int]string)

var CanalExecute = make(chan int, 1)

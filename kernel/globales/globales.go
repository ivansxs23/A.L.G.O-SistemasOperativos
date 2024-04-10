package globales

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

var Pid int = 0 //Process ID

var ListaNew []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaReady []*estructuras.Pcb = make([]*estructuras.Pcb, 0)

//var Sem_multiprogramacion = make(chan int, config.Kernel.Multiprogramming)

var Semaforo sync.WaitGroup

var ReadyQueue = make(chan estructuras.Pcb, 10)

package globales

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

var Pid int = 0 //Process ID

var ListaNew []*estructuras.Pcb = make([]*estructuras.Pcb, 0)
var ListaReady []*estructuras.Pcb = make([]*estructuras.Pcb, 0)

var Sem_multiprogramacion = make(chan int, config.Kernel.Multiprogramming)

var Semaforo sync.WaitGroup

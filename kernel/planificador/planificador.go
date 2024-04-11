package planificador

import (
	"fmt"
	"log"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/globales"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

func IniciarPlanificadorLargoPlazo(chanMultiprogramacion chan estructuras.Pcb) {
	for {

		<-globales.HayPCBsEnNew

		pcb := globales.ListaNew[0]

		chanMultiprogramacion <- *pcb

		globales.ListaNew = globales.ListaNew[1:]

		globales.ListaReady = append(globales.ListaReady, pcb)

		go PlanificadorCortoPlazo(chanMultiprogramacion)

		log.Println("Proceso en Ready: ", pcb.Pid)

	}

}

func PlanificadorCortoPlazo(chanMultiprogramacion chan estructuras.Pcb) {

	globales.CanalExecute <- 1

	switch config.Kernel.Planning_algorithm {
	case "FIFO":
		// FIFO
		pcb := globales.ListaReady[0]
		globales.ListaReady = globales.ListaReady[1:]
		CambiarEstadoPcb(pcb, "EXECUTE")
		log.Println("Proceso en ejecucion: ", pcb.Pid)
	case "RR":
		// Round Robin
		pcb := globales.ListaReady[0]
		globales.ListaReady = globales.ListaReady[1:]
		CambiarEstadoPcb(pcb, "EXECUTE")
	case "VRR":
		// Virtual Round Robin
		//Hacer una lista de ready aux
	default:

	}

	log.Print("Pase por aca")

	time.Sleep(5 * time.Second)

	<-globales.CanalExecute

	// finalizar_proceso() <-chanMultiprogramacio

}

func CambiarEstadoPcb(pcb *estructuras.Pcb, estado string) {
	pcb.Estado = estado
}

func CrearProceso(pid int) {

	Pcb := new(estructuras.Pcb)

	Pcb.Pid = pid
	Pcb.Program_counter = 0
	Pcb.Quantum = config.Kernel.Quantum
	Pcb.Registros = new(estructuras.Registros)
	Pcb.Estado = "NEW"

	CambioEstadoProceso(pid, "NEW")

	// Agregar el proceso a la lista de new
	//mutex.Lock()
	globales.ListaNew = append(globales.ListaNew, Pcb)
	//mutex.Unlock()

	ListarNew()

	globales.HayPCBsEnNew <- 1

	log.Printf("Se crea el Pid %d en NEW\n", pid)

	//fmt.Println("Estados Por Proceso: ", globales.EstadoProceso)

}

func CambioEstadoProceso(pid int, estado string) {
	//mutex.Lock()
	globales.EstadoProceso[pid] = estado
	//mutex.Unlock()
}

func ListarReady() {
	var ListaPids []int = make([]int, 0)

	for _, proceso := range globales.ListaReady {
		ListaPids = append(ListaPids, proceso.Pid)
	}

	fmt.Println("Lista de procesos en estado READY: ", ListaPids)
}

func ListarNew() {
	var ListaPids []int = make([]int, 0)

	for _, proceso := range globales.ListaNew {
		ListaPids = append(ListaPids, proceso.Pid)
	}

	fmt.Println("Lista de procesos en estado NEW: ", ListaPids)
}

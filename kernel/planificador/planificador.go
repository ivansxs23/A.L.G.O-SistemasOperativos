package planificador

import (
	"fmt"
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/globales"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

func IniciarPlanificadorLargoPlazo(chanMultiprogramacion chan estructuras.Pcb) {
	for {
		globales.Semaforo.Add(1)
		globales.Semaforo.Wait()

		//mutex.Lock()
		pcb := globales.ListaNew[0]
		//mutex.Unlock()

		chanMultiprogramacion <- *pcb

		//mutex.Lock()
		globales.ListaNew = globales.ListaNew[1:]
		//mutex.Unlock()

		fmt.Println("Paso a ready el proceso de la cola de new")
		//globales.Semaforo.Done()

	}

}

func PlanificadorCortoPlazo(chanMultiprogramacion chan estructuras.Pcb) {
	for {

		pcb := <-chanMultiprogramacion

		fmt.Println("Paso al planificador de corto plazo")

		pcb.Estado = "READY"

	}

}

func CrearProceso(pid int) {
	Pcb := new(estructuras.Pcb)

	Pcb.Pid = pid
	Pcb.Program_counter = 0
	Pcb.Quantum = config.Kernel.Quantum
	Pcb.Registros = new(estructuras.Registros)
	Pcb.Estado = "NEW"

	// Agregar el proceso a la lista de new
	//mutex.Lock()
	globales.ListaNew = append(globales.ListaNew, Pcb)
	//mutex.Unlock()

	log.Printf("Se crea el Pid %d en NEW\n", pid)

}

func ListarReady() {
	var ListaPids []int = make([]int, 0)

	for _, proceso := range globales.ListaReady {
		ListaPids = append(ListaPids, proceso.Pid)
	}

	fmt.Println("Lista de procesos en estado READY: ", ListaPids)
}

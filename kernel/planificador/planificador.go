package planificador

import (
	"fmt"
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/globales"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

//var CanalPcb chan *estructuras.Pcb = make(chan *estructuras.Pcb)

func IniciarPlanificadorLargoPlazo() {
	for {
		globales.Semaforo.Add(1)
		globales.Semaforo.Wait()
		fmt.Println("Iniciando planificador de largo plazo")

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
	globales.ListaNew = append(globales.ListaNew, Pcb)

	log.Printf("Se crea el Pid %d en NEW\n", pid)

}

func ListarReady() {
	var ListaPids []int = make([]int, 0)

	for _, proceso := range globales.ListaReady {
		ListaPids = append(ListaPids, proceso.Pid)
	}

	fmt.Println("Lista de procesos en estado READY: ", ListaPids)
}

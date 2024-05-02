package planificador

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/globales"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

var Contexto = make(chan *estructuras.Pcb_contexto, 1)

func IniciarPlanificadorLargoPlazo(chanMultiprogramacion chan estructuras.Pcb) {
	for {

		<-globales.HayPCBsEnNew
		globales.Semaforo.Wait()

		pcb := globales.ListaNew[0]

		chanMultiprogramacion <- *pcb

		globales.ListaNew = globales.ListaNew[1:]

		globales.ListaReady = append(globales.ListaReady, pcb)

		CambiarEstadoPcb(pcb, "READY")

		CambioEstadoProceso(pcb.Pid, "READY")

		go PlanificadorCortoPlazo(chanMultiprogramacion)

		log.Println("Proceso en Ready: ", pcb.Pid)

	}

}

func PlanificadorCortoPlazo(chanMultiprogramacion chan estructuras.Pcb) {

	for {

		globales.CanalExecute <- 1

		var pcb *estructuras.Pcb

		//Se fija cual proceso mandar a execute
		if config.Kernel.Planning_algorithm == "VRR" {
			// Virtual Round Robin
			//logica de VRR
			//Hacer una lista de ready aux
		} else { //FIFO o RR
			pcb = globales.ListaReady[0]
			globales.ListaReady = globales.ListaReady[1:]
			CambiarEstadoPcb(pcb, "EXECUTE")
			log.Println("Proceso en ejecucion: ", pcb.Pid)

		}

		go enviar_pcb_a_cpu(pcb)

		switch config.Kernel.Planning_algorithm {
		case "FIFO":
			// FIFO

		case "RR":
			quantum := config.Kernel.Quantum // Obtengo el quantum del archivo de configuración
			// Esperar hasta que el quantum termine
			time.Sleep(time.Duration(quantum) * time.Millisecond)
			InterrumpirProceso("QUANTUM")

		case "VRR":
			// Virtual Round Robin
			//Hacer una lista de ready aux

			//esperar 2 segundos

			//pero se ejecuto 1

			// if q - q* = 0
			//else pcb->aux

			//recibo_contexto()

		default:
		}

		pcbContexto := <-Contexto

		Actualizar_pcb(pcb, pcbContexto)

		switch pcbContexto.Motivo {
		case "EXIT":
			//finalizar Proceso
			//finalizar_proceso()
			//cambio de estado
			CambiarEstadoPcb(pcb, "EXIT")
			CambioEstadoProceso(pcb.Pid, "EXIT")
			log.Println("Proceso finalizado: ", pcb.Pid)
			<-globales.CanalExecute
			//salir del for
			return
		case "FIN_QUANTUM":
			//cambio de estado
			CambiarEstadoPcb(pcb, "READY")
			CambioEstadoProceso(pcb.Pid, "READY")
			//agregar a ready
			globales.ListaReady = append(globales.ListaReady, pcb)
			log.Println("Proceso en Ready: ", pcb.Pid)
		case "IO_GENERICO":

		default:
			log.Println("Error en el motivo")
		}

		<-globales.CanalExecute
	}
}

func InterrumpirProceso(motivo string) {
	contexto := servidor.Mensaje{Mensaje: motivo}

	body, err := json.Marshal(contexto)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/interrumpir_proceso", config.Kernel.Ip_cpu, config.Kernel.Port_cpu)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Kernel.Ip_cpu, config.Kernel.Port_cpu)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)

}

func Actualizar_pcb(pcb *estructuras.Pcb, pcbContexto *estructuras.Pcb_contexto) {
	pcb.AX = pcbContexto.AX
	pcb.BX = pcbContexto.BX
	pcb.CX = pcbContexto.CX
	pcb.DX = pcbContexto.DX
	pcb.EAX = pcbContexto.EAX
	pcb.EBX = pcbContexto.EBX
	pcb.ECX = pcbContexto.ECX
	pcb.EDX = pcbContexto.EDX
	pcb.SI = pcbContexto.SI
	pcb.DI = pcbContexto.DI
	pcb.Program_counter = pcbContexto.Program_counter
}

func enviar_pcb_a_cpu(pcb *estructuras.Pcb) {
	contexto := estructuras.Pcb_contexto{Pid: pcb.Pid, Program_counter: pcb.Program_counter,
		AX: pcb.AX, BX: pcb.BX, CX: pcb.CX, DX: pcb.DX,
		EAX: pcb.EAX, EBX: pcb.EBX, ECX: pcb.ECX, EDX: pcb.EDX, SI: pcb.SI, DI: pcb.DI, Motivo: ""}

	body, err := json.Marshal(contexto)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/contexto", config.Kernel.Ip_cpu, config.Kernel.Port_cpu)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Kernel.Ip_cpu, config.Kernel.Port_cpu)
	}

	var pcbNuevo *estructuras.Pcb_contexto

	json.NewDecoder(resp.Body).Decode(&pcbNuevo)

	log.Printf("respuesta del servidor: %s", resp.Status)
	log.Printf("respuesta del servidor MOtivo : %s", pcbNuevo.Motivo)

	Contexto <- pcbNuevo

}

func CambiarEstadoPcb(pcb *estructuras.Pcb, estado string) {
	pcb.Estado = estado
}

func CrearProceso(pid int) {

	Pcb := new(estructuras.Pcb)

	Pcb.Pid = pid
	Pcb.Program_counter = 0
	Pcb.Quantum = config.Kernel.Quantum
	Pcb.Estado = "NEW"

	CambioEstadoProceso(pid, "NEW")

	// Agregar el proceso a la lista de new
	//mutex.Lock()
	globales.ListaNew = append(globales.ListaNew, Pcb)
	//mutex.Unlock()

	//ListarNew()

	//enviar_pcb_a_cpu(Pcb) //para probar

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

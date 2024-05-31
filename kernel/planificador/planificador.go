package planificador

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/globales"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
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

		globales.MutexNew.Lock()
		globales.ListaNew = globales.ListaNew[1:]
		globales.MutexNew.Unlock()

		globales.MutexReady.Lock()
		globales.ListaReady = append(globales.ListaReady, pcb)
		globales.MutexReady.Unlock()

		CambiarEstadoPcb(pcb, "READY")
		CambioEstadoProceso(pcb.Pid, "READY")

		//log.Println("Proceso en Ready: ", pcb.Pid)

		globales.CanalParaEjecutar <- 1

	}

}

func PlanificadorCortoPlazo(chanMultiprogramacion chan estructuras.Pcb) {

	for {

		log.Printf("Cantidad de procesos en Ready: %d", len(globales.ListaReady))

		<-globales.CanalParaEjecutar

		time.Sleep(2 * time.Second)

		//log.Printf("Cantidad de procesos en Ready: %d", len(globales.ListaReady))

		var pcb *estructuras.Pcb

		//Se fija cual proceso mandar a execute
		if config.Kernel.Planning_algorithm == "VRR" {
			// Virtual Round Robin
			if len(globales.ListaReadyAux) != 0 { // revisa si la cola prioritaria tiene elementos, si es asi arranca por esta, sino la normal
				pcb = globales.ListaReadyAux[0]
				globales.ListaReadyAux = globales.ListaReadyAux[1:]
				CambiarEstadoPcb(pcb, "EXECUTE")
				log.Println("Proceso en ejecucion: ", pcb.Pid)

			} else {

				pcb = globales.ListaReady[0]
				globales.MutexReady.Lock()
				globales.ListaReady = globales.ListaReady[1:]
				globales.MutexReady.Unlock()
				CambiarEstadoPcb(pcb, "EXECUTE")
				log.Println("Proceso en ejecucion: ", pcb.Pid)
			}
			//logica de VRR
			//Hacer una lista de ready aux
		} else { //FIFO o RR
			pcb = globales.ListaReady[0]
			globales.MutexReady.Lock()
			globales.ListaReady = globales.ListaReady[1:]
			globales.MutexReady.Unlock()
			CambiarEstadoPcb(pcb, "EXECUTE")
			log.Println("Proceso en ejecucion: ", pcb.Pid)

		}

		go enviar_pcb_a_cpu(pcb)

		var pcbContexto *estructuras.Pcb_contexto

		switch config.Kernel.Planning_algorithm {
		case "FIFO":
			// FIFO
			pcbContexto = <-Contexto
			Actualizar_pcb(pcb, pcbContexto)

		case "RR":
			quantum := config.Kernel.Quantum // Obtengo el quantum del archivo de configuración
			// Esperar hasta que el quantum termine
			time.Sleep(time.Duration(quantum) * time.Millisecond)
			InterrumpirProceso("QUANTUM")
			pcbContexto = <-Contexto
			Actualizar_pcb(pcb, pcbContexto)

		case "VRR":

			quantum := pcb.QuantumRestante
			timer := time.NewTimer(time.Duration(quantum) * time.Millisecond)
			star := time.Now()
			select {
			case <-timer.C:
				InterrumpirProceso("QUANTUM")
				pcbContexto = <-Contexto
				Actualizar_pcb(pcb, pcbContexto)
				pcb.QuantumRestante = config.Kernel.Quantum

			case pcbContexto = <-Contexto:
				elapsed := int(time.Since(star).Milliseconds())
				quantumRestante := quantum - elapsed
				if quantumRestante > 0 {
					pcb.QuantumRestante = quantumRestante
				}
				Actualizar_pcb(pcb, pcbContexto)

				fmt.Print("Quantum Restante: ", quantumRestante, "\n")

			}

		default:
		}

		switch pcbContexto.Bloqueo.Motivo {
		case "EXIT":
			//finalizar Proceso
			//finalizar_proceso()
			//cambio de estado
			CambiarEstadoPcb(pcb, "EXIT")
			CambioEstadoProceso(pcb.Pid, "EXIT")
			log.Printf("Finaliza el proceso %d - Motivo: SUCCESS", pcb.Pid)
			<-chanMultiprogramacion
		case "FIN_QUANTUM":
			log.Printf("PID: %d - Desalojado por fin de Quantum", pcb.Pid)
			//cambio de estado
			CambiarEstadoPcb(pcb, "READY")
			CambioEstadoProceso(pcb.Pid, "READY")
			//agregar a ready
			globales.MutexReady.Lock()
			globales.ListaReady = append(globales.ListaReady, pcb)
			globales.MutexReady.Unlock()
			go func() {
				globales.CanalParaEjecutar <- 1
			}()
		case "IO_GEN_SLEEP":
			log.Printf("PID: %d - Bloqueado por: INTERFAZ", pcb.Pid)
			//cambio de estado
			CambiarEstadoPcb(pcb, "BLOCKED")
			CambioEstadoProceso(pcb.Pid, "BLOCKED")
			//agregar a blocked
			go Bloqueo_IO_GENERICO(pcb, chanMultiprogramacion, pcbContexto.Bloqueo.Parametro1, pcbContexto.Bloqueo.Parametro2)

		case "IO_STDIN_READ":
			log.Printf("PID: %d - Bloqueado por: INTERFAZ", pcb.Pid)
			//cambio de estado
			CambiarEstadoPcb(pcb, "BLOCKED")
			CambioEstadoProceso(pcb.Pid, "BLOCKED")
			//agregar a blocked
			go Bloqueo_IO_GENERICO(pcb, chanMultiprogramacion, pcbContexto.Bloqueo.Parametro1, pcbContexto.Bloqueo.Parametro2)

		case "IO_STDOUT_WRITE":
			log.Printf("PID: %d - Bloqueado por: INTERFAZ", pcb.Pid)
			//cambio de estado
			CambiarEstadoPcb(pcb, "BLOCKED")
			CambioEstadoProceso(pcb.Pid, "BLOCKED")
			//agregar a blocked
			go Bloqueo_IO_GENERICO(pcb, chanMultiprogramacion, pcbContexto.Bloqueo.Parametro1, pcbContexto.Bloqueo.Parametro2)

		case "SIGNAL":
			recurso := pcbContexto.Bloqueo.Parametro1

			if !ExisteRecurso(recurso) {
				//eliminar proceso
				log.Printf("PID: %d - No existe el recurso", pcb.Pid)
				CambiarEstadoPcb(pcb, "EXIT")
				CambioEstadoProceso(pcb.Pid, "EXIT")
				go func() {
					globales.CanalParaEjecutar <- 1
				}()
				<-chanMultiprogramacion
				break
			}

			if globales.ListaBlockedRecursos[recurso] != nil {

				//globales.MutexBlocked.Lock()
				pcb_bloqueado := globales.ListaBlockedRecursos[recurso][0]
				globales.ListaBlockedRecursos[recurso] = globales.ListaBlockedRecursos[recurso][1:]
				//globales.MutexBlocked.Unlock()

				//cambio de estado
				CambiarEstadoPcb(pcb, "READY")
				CambioEstadoProceso(pcb.Pid, "READY")
				//agregar a ready
				globales.MutexReady.Lock()
				globales.ListaReady = append(globales.ListaReady, pcb_bloqueado)
				globales.MutexReady.Unlock()
				go func() {
					globales.CanalParaEjecutar <- 1
				}()
				break

			}

			log.Println("No hay procesos bloqueados por este recurso")
			SignalRecurso(recurso)

		case "WAIT":
			recursoConsumir := pcbContexto.Bloqueo.Parametro1

			instancias_recurso := Instancias_recurso(recursoConsumir)

			if instancias_recurso == -1 {
				//eliminar proceso
				log.Printf("PID: %d - No existe el recurso", pcb.Pid)
				CambiarEstadoPcb(pcb, "EXIT")
				CambioEstadoProceso(pcb.Pid, "EXIT")
				go func() {
					globales.CanalParaEjecutar <- 1
				}()
				<-chanMultiprogramacion
			}

			if instancias_recurso > 0 {
				WaitRecurso(recursoConsumir)
			} else {
				//cambio de estado
				CambiarEstadoPcb(pcb, "BLOCKED")
				CambioEstadoProceso(pcb.Pid, "BLOCKED")
				//agregar a blocked
				//globales.MutexBlocked.Lock()
				globales.ListaBlockedRecursos[recursoConsumir] = append(globales.ListaBlockedRecursos[recursoConsumir], pcb)
				//globales.MutexBlocked.Unlock()
			}

		default:
			log.Println("Error en el motivo")
		}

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
		EAX: pcb.EAX, EBX: pcb.EBX, ECX: pcb.ECX, EDX: pcb.EDX, SI: pcb.SI, DI: pcb.DI,
		Bloqueo: &estructuras.Motivo{Motivo: "", Parametro1: "", Parametro2: "", Parametro3: "", Parametro4: "", Parametro5: ""}}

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
	log.Printf("respuesta del servidor MOtivo : %s", pcbNuevo.Bloqueo.Motivo)

	Contexto <- pcbNuevo

}

func CambiarEstadoPcb(pcb *estructuras.Pcb, estado string) {
	log.Printf("PID: %d - Estado Anterior: %s - Estado Actual: %s", pcb.Pid, pcb.Estado, estado)
	pcb.Estado = estado
}

func CrearProceso(pid int) {

	Pcb := new(estructuras.Pcb)

	Pcb.Pid = pid
	Pcb.Program_counter = 0
	Pcb.QuantumRestante = config.Kernel.Quantum
	Pcb.Estado = "NEW"

	CambioEstadoProceso(pid, "NEW")

	// Agregar el proceso a la lista de new
	globales.MutexNew.Lock()
	globales.ListaNew = append(globales.ListaNew, Pcb)
	globales.MutexNew.Unlock()

	log.Printf("Se crea el Pid %d en NEW\n", pid)

	globales.HayPCBsEnNew <- 1

	//fmt.Println("Estados Por Proceso: ", globales.EstadoProceso)

}

func CambioEstadoProceso(pid int, estado string) {
	globales.MutexProcesos.Lock()
	globales.EstadoProceso[pid] = estado
	globales.MutexProcesos.Unlock()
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

func Bloqueo_IO_GENERICO(pcb *estructuras.Pcb, canal chan estructuras.Pcb, nombre string, tiempo string) {

	//checkear que este exista en la lista de dispositivos
	for _, io := range globales.ListaInterfacesGeneral {
		if io.Nombre == nombre {
			log.Println("Existe este dispositivo: ", nombre)
			confirmacion, err := RequestConexion(io.Port, io.Ip)
			if err != nil {
				log.Println("Error en la conexion")
			}
			if confirmacion {
				log.Println("Conexion exitosa")
				tiempo, err := strconv.Atoi(tiempo)
				if err != nil {
					log.Println("Error al convertir el tiempo")
				}
				unidades := globales.ListaInterfacesGenericas[nombre]
				time.Sleep(time.Duration(tiempo) * time.Duration(unidades) * time.Millisecond)
				log.Println("PASO TIEMPO DE BLOQUEO: ", pcb.Pid)

				if pcb.QuantumRestante < config.Kernel.Quantum {
					CambiarEstadoPcb(pcb, "READY")
					CambioEstadoProceso(pcb.Pid, "READY")
					//Agregar Mutex
					globales.ListaReadyAux = append(globales.ListaReady, pcb)
					//Agregar Mutex
					globales.CanalParaEjecutar <- 1
					return
				} else {

					CambiarEstadoPcb(pcb, "READY")
					CambioEstadoProceso(pcb.Pid, "READY")
					globales.MutexReady.Lock()
					globales.ListaReady = append(globales.ListaReady, pcb)
					globales.MutexReady.Unlock()
					globales.CanalParaEjecutar <- 1
					return
				}
			} else {
				log.Println("Error en la conexion")
				log.Println("Finalizando proceso: ", pcb.Pid)
				CambiarEstadoPcb(pcb, "EXIT")
				CambioEstadoProceso(pcb.Pid, "EXIT")
				<-canal
				return
			}
		}
	}
	log.Println("No existe este dispositivo: ", nombre)
	log.Println("Finalizando proceso: ", pcb.Pid)
	CambiarEstadoPcb(pcb, "EXIT")
	CambioEstadoProceso(pcb.Pid, "EXIT")
	<-canal
}

func RequestConexion(puerto int, ip string) (bool, error) {

	log.Println("Ip: ", ip)
	log.Println("Puerto: ", puerto)

	mensaje := cliente.Mensaje{Mensaje: "hola"}

	body, err := json.Marshal(mensaje)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/kernel", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Se desconecto la IO")
		log.Printf("error enviando mensaje a ip:%s puerto:%d", ip, puerto)
		return false, err
	}

	log.Printf("respuesta del servidor: %s", resp.Status)
	return true, nil

}

func ExisteRecurso(recurso string) bool {
	for _, recursoDisponible := range globales.Recursos_disponibles {
		if recursoDisponible.Nombre == recurso {
			return true
		}
	}
	return false
}

func SignalRecurso(recurso string) {
	for _, recursoDisponible := range globales.Recursos_disponibles {
		if recursoDisponible.Nombre == recurso {
			recursoDisponible.Instancia = recursoDisponible.Instancia + 1
		}
	}
}

func WaitRecurso(recurso string) {
	for _, recursoDisponible := range globales.Recursos_disponibles {
		if recursoDisponible.Nombre == recurso {
			recursoDisponible.Instancia = recursoDisponible.Instancia - 1
		}
	}
}

func Instancias_recurso(recurso string) int {
	for _, recursoDisponible := range globales.Recursos_disponibles {
		if recursoDisponible.Nombre == recurso {
			return recursoDisponible.Instancia
		}
	}
	return -1
}

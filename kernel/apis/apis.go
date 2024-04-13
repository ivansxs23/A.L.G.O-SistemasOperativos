package apis

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/globales"
	"github.com/sisoputnfrba/tp-golang/kernel/planificador"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

type ProcessRequest struct {
	Path string `json:"path"`
}

type ProcessResponse struct {
	Pid int `json:"Pid"`
}

func HandleRequestIniciar_Listar(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodPut:
		HandleIniciarProceso(w, r)
	case http.MethodGet:
		HandleListarProcesos(w, r)

	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}

}

// Implementacion de iniciar proceso
func HandleIniciarProceso(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req ProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al decodificar la solicitud", http.StatusBadRequest)
		return
	}

	//fmt.Print("Iniciando proceso con path: ", req.Path)

	go planificador.CrearProceso(globales.Pid) //Sumar el envio del path de instrucciones

	go enviarPidyPath(req.Path, globales.Pid)

	//cliente.EnviarMensaje(config.Kernel.Ip_memory, config.Kernel.Port_memory, req.Path)

	// Devolver el contenido como respuesta
	resp := ProcessResponse{
		Pid: globales.Pid, //Devolver el Pid del proceso iniciado
	}

	globales.Pid++ // Sumar 1 al pid

	//globales.Semaforo.Done()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func enviarPidyPath(path string, pid int) {
	path_pid := estructuras.Path_proceso{Pid: pid, Path_proceso: path}

	body, err := json.Marshal(path_pid)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/crear_proceso", config.Kernel.Ip_memory, config.Kernel.Port_memory)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Kernel.Ip_cpu, config.Kernel.Port_cpu)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)
}

type ProcessInfo struct {
	PID   int    `json:"pid"`
	State string `json:"state"`
}

func ListProcesses() ([]ProcessInfo, error) {

	cant := len(globales.EstadoProceso)
	listaStruct := []ProcessInfo{}

	for i := 0; i < cant; i++ {
		estado := globales.EstadoProceso[i]
		if estado != "NEW" {
			listaStruct = append(listaStruct, ProcessInfo{PID: i, State: estado})
		}
	}

	return listaStruct, nil

}

func HandleListarProcesos(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Obtener la lista de procesos
	processList, err := ListProcesses()
	if err != nil {
		http.Error(w, "Error al obtener la lista de procesos", http.StatusInternalServerError)
		return
	}

	// Responder con la lista de procesos
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(processList)
}

func HandleRequestTerminar_VerEstado(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodDelete:
		HandleTerminarProceso(w, r)
	case http.MethodGet:
		HandleVerEstadoProceso(w, r)

	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}

}

func HandleTerminarProceso(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	/*
		// Obtener el PID del path de la solicitud
		pidStr := r.URL.Path[len("DELETE/process/"):]
		pidTerminar, err := strconv.Atoi(pidStr)
		if err != nil {
			http.Error(w, "PID inválido", http.StatusBadRequest)
			return
		}

		matarProceso(pidTerminar)

		// Obtener el proceso con el PID especificado
		process, err := os.FindProcess(pidTerminar) //funcion que busque el proceso por pid
		if err != nil {
			http.Error(w, "No se pudo encontrar el proceso", http.StatusNotFound)
			return
		}

		// Terminar el proceso
		err = process.Kill() //Tiene que ir una funcion que finaliza un proceso
		if err != nil {
			http.Error(w, "No se pudo finalizar el proceso", http.StatusInternalServerError)
			return
		}
	*/

	// Responder con éxito
	w.WriteHeader(http.StatusOK)
}

type ProcessStateResponse struct {
	State string `json:"state"`
}

func GetProcessState(pid int) (string, error) {
	return "Running", nil //Provicional
}

func HandleVerEstadoProceso(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	pidStr := strings.TrimPrefix(r.URL.Path, "/process/")
	pidEstado, err := strconv.Atoi(pidStr)
	if err != nil {
		http.Error(w, "Error al convertir el PID a entero", http.StatusBadRequest)
		return
	}

	// Obtener el estado del proceso
	state, err := GetProcessState(pidEstado)
	if err != nil {
		http.Error(w, "No se pudo obtener el estado del proceso", http.StatusInternalServerError)
		return
	}

	// Responder con el estado del proceso
	resp := ProcessStateResponse{
		State: state,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func HandleIniciar_Pausar_Planificacion(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodPut:
		HandleIniciarPlanificacion(w, r)
	case http.MethodDelete:
		HandlePausarPlanificacion(w, r)

	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}

}

func HandleIniciarPlanificacion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Aquí puedes agregar la lógica para retomar la planificación de corto y largo plazo,
	// en caso de que se encuentre pausada. Si la planificación no está pausada, puedes
	// simplemente ignorar este mensaje.

	globales.Semaforo.Done()

	// Por simplicidad, aquí no se realiza ninguna acción específica, ya que no se proporciona un cuerpo
	// en la solicitud y la respuesta es vacía.

	w.WriteHeader(http.StatusOK)
}

func HandlePausarPlanificacion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Aquí puedes agregar la lógica para pausar la planificación de corto y largo plazo.
	// Esta lógica dependerá de cómo esté implementado tu sistema operativo o planificador de procesos.

	// Por simplicidad, aquí no se realiza ninguna acción específica, ya que no se proporciona un cuerpo
	// en la solicitud y la respuesta es vacía.

	w.WriteHeader(http.StatusOK)
}

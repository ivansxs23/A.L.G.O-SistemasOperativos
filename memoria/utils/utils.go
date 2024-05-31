package utils

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sisoputnfrba/tp-golang/memoria/config"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

type Pagina struct {
	Numero int
	// Otros campos según sea necesario
}

var TablaDePaginasPorProceso = make(map[int][]Pagina)

var InstruccionesProceso = make(map[int]string)

var Escribir_memoria = make(chan string, 1)

func InicializarMemoria(memoria []byte, marcos_libres []bool) {
	for {
		<-Escribir_memoria

	}

}

func Crear_proceso(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	var proceso estructuras.Path_proceso
	err := decoder.Decode(&proceso)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	log.Println("Me llego un proceso desde kernel")

	InstruccionesProceso[proceso.Pid] = proceso.Path_proceso

	log.Print("Pid: ", proceso.Pid)
	log.Print("Path: ", proceso.Path_proceso)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func Buscar_instruccion(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var instruccion estructuras.Pedir_instruccion_memoria
	err := decoder.Decode(&instruccion)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	log.Println("Me llego un pedido de instruccion desde cpu")

	log.Print("Pid: ", instruccion.Pid)
	log.Print("PC: ", instruccion.Program_counter)

	instruccionPath, err := Buscar_en_path(instruccion)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al buscar instruccion"))
		return
	}

	resp := estructuras.Instruccion_memoria{
		Instruccion: instruccionPath,
	}

	respuesta, err := json.Marshal(resp)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	time.Sleep(time.Duration(config.Memoria.Delay_response) * time.Millisecond)
	//time.Sleep(5 * time.Second)

	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)

}

func ajustarMemoria(tamanio int, pcb *estructuras.Pcb_contexto) *estructuras.Pcb_contexto {
	if Memoria.Memory_size-tamanio < 0 {
		log.Println("Out of Memory")
		return pcb
	} else {
		Memoria.Memory_size -= tamanio
		return pcb //modificado
	}
}

func Buscar_en_path(instruccion estructuras.Pedir_instruccion_memoria) (string, error) {

	algo := config.Memoria.Instruction_path

	instructions_path := algo + "/" + InstruccionesProceso[instruccion.Pid]

	log.Println("Path de instrucciones:", instructions_path)

	objetivo, err := ReadLineFromFile(instructions_path, instruccion.Program_counter)

	print(objetivo)

	if err != nil {
		log.Println("Error al obtener instruccion") //<------------------------------------ AQUI
		return "", err
	}

	log.Println("Instruccion: ", objetivo)

	return objetivo, nil

	//retornar_instruccion(objetivo)

}

func ReadLineFromFile(filePath string, lineNumber int) (string, error) {
	// Abrir el archivo
	file, err := os.Open(filePath)

	if err != nil {
		return "", err
	}
	defer file.Close()

	// Crear un lector bufio
	reader := bufio.NewReader(file)

	// Contador para seguir la línea
	lineCount := -1

	// Leer el archivo línea por línea
	for {
		// Leer una línea del archivo
		line, err := reader.ReadString('\n')

		if err != nil {
			// Verificar si se llegó al final del archivo
			if err.Error() == "EOF" {
				return line, nil
			} else {
				return "", err
			}

		}

		// Incrementar el contador de línea
		lineCount++
		// Si es la línea deseada, devolver su contenido
		if lineCount == lineNumber {
			return line, nil
		}

	}

	// Si la línea deseada no se encontró, devolver un error
	return "", fmt.Errorf("No se encontró la línea %d en el archivo", lineNumber)
}

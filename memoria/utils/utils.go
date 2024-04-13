package utils

import (
	"bufio"
	"bytes"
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

	go Buscar_en_path(instruccion)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func Buscar_en_path(instruccion estructuras.Pedir_instruccion_memoria) {

	algo := config.Memoria.Instruction_path

	instructions_path := algo + "/" + InstruccionesProceso[instruccion.Pid]

	log.Println("Path de instrucciones:", instructions_path)

	objetivo, err := ReadLineFromFile(instructions_path, instruccion.Program_counter)

	print(objetivo)

	if err != nil {
		log.Println("Error al obtener instruccion") //<------------------------------------ AQUI
		return
	}

	log.Println("Instruccion: ", objetivo)

	time.Sleep(2 * time.Second)

	retornar_instruccion(objetivo)

}

func retornar_instruccion(instruccion string) {
	pedido := estructuras.Instruccion_memoria{
		Instruccion: instruccion,
	}

	body, err := json.Marshal(pedido)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/instruccion_proceso", "127.0.0.1", 8003) //HARCODEADO

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", "127.0.0.1", 8003) // HARCODEADO
	}

	log.Printf("respuesta del servidor: %s", resp.Status)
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

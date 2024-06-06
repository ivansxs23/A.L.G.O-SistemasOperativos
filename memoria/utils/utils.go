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
	Marco  int
	// Otros campos según sea necesario
}

type Info struct {
	Pid            int
	NumeroPagina   int
	Dezplazamiento int
}

var TablaDePaginasPorProceso = make(map[int][]Pagina)

var InstruccionesProceso = make(map[int]string)

var Escribir_memoria = make(chan string, 1)

var Leer_Memoria = make(chan Info, 1)
var Respuesta_lectura_memoria = make(chan estructuras.Respuesta_lectura_memoria, 1)

var Borrar_memoria = make(chan int, 1)

func InicializarMemoria(memoria []byte, marcos_libres []bool) {
	for {
		select {
		case escritura := <-Escribir_memoria:
			//TODO
			Escribir_en_memoria(escritura)

		case a_leer := <-Leer_Memoria:

			proceso := TablaDePaginasPorProceso[a_leer.Pid]

			marco := proceso[a_leer.NumeroPagina].Marco

			posicion := marco*config.Memoria.Page_size + a_leer.Dezplazamiento

			valor := memoria[posicion]

			resp := estructuras.Respuesta_lectura_memoria{
				Valor: string(valor),
			}
			Respuesta_lectura_memoria <- resp

		case a_borrar := <-Borrar_memoria:
			//TODO
			Borrar_en_memoria(a_borrar)
		}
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

	TablaDePaginasPorProceso[proceso.Pid] = make([]Pagina, 0) //nuevo probar despues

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

func Reajustar_proceso_memoria(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var instruccion estructuras.Resize
	err := decoder.Decode(&instruccion)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	log.Println("Me llego un pedido de instruccion desde cpu")
	log.Print("Reajustar Proceso: ", instruccion.Pid)

	Ajustar_proceso(instruccion.Pid, instruccion.Ajuste)

	time.Sleep(time.Duration(config.Memoria.Delay_response) * time.Millisecond)

	w.WriteHeader(http.StatusOK)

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

func Ajustar_proceso(pid int, tamanio int) {

	//Hacer chequeo en la memoria si hay espacio para mas paginas

	paginasActuales := len(TablaDePaginasPorProceso[pid])

	paginasNecesarias := tamanio / config.Memoria.Page_size

	if paginasNecesarias > paginasActuales {
		//Agregar paginas
	} else {
		//Sacar paginas
	}

}

func Escribir_en_memoria(escritura string) {

}

func Leer_en_Memoria(marco int) {

}

func Borrar_en_memoria(marco int) {

}

func Pedido_lectura(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	var lectura estructuras.Pedido_lectura_memoria
	err := decoder.Decode(&lectura)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	log.Println("Me llego un pedido de lectura desde cpu")

	log.Print("Pid: ", lectura.Pid)

	info := Info{
		Pid:            lectura.Pid,
		NumeroPagina:   lectura.Numero_pagina,
		Dezplazamiento: lectura.Dezplazamiento,
	}

	Leer_Memoria <- info

	resp := <-Respuesta_lectura_memoria

	respuesta, err := json.Marshal(resp)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	time.Sleep(time.Duration(config.Memoria.Delay_response) * time.Millisecond)

	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)

}

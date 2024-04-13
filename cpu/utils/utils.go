package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/config"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

var instruccion = make(chan string, 1)

// Recibe el pcb del kernel
func Recibir_contexto(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var contexto *estructuras.Pcb_contexto
	err := decoder.Decode(&contexto)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	go Ejecutar_proceso(contexto)

	log.Println("Me llego un proceso desde kernel")

	log.Print("Pid: ", contexto.Pid)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func Ejecutar_proceso(pcb *estructuras.Pcb_contexto) {
	for {

		instruccion, err := Fetch(pcb)

		if err != nil {
			log.Println("Error al obtener instruccion")
			return
		}

		log.Println("Ejecutando:", instruccion)

		if instruccion == "EXIT" {
			break
		}

		palabras := strings.Split(instruccion, " ")

		switch palabras[0] {
		case "SET":

			registro := palabras[1]

			valor := strings.TrimRight(palabras[2], "\n")

			Setear_registro8(pcb, registro, valor)

			log.Print("Registro AX: " + strconv.Itoa(int(pcb.AX)))

		case "SUM":

		case "SUB":

		case "JNZ":

		case "IO_GEN_SLEEP":

		}

		pcb.Program_counter++

	}

}

func Fetch(pcb *estructuras.Pcb_contexto) (string, error) {
	log.Println("Fetch")

	pid_proceso := pcb.Pid
	pc_proceso := pcb.Program_counter

	go Pedir_instruccion_memoria(pid_proceso, pc_proceso)

	fetch := <-instruccion

	return fetch, nil

}

func Pedir_instruccion_memoria(pid_proceso int, pc_proceso int) {

	pedido := estructuras.Pedir_instruccion_memoria{
		Pid:             pid_proceso,
		Program_counter: pc_proceso,
	}

	body, err := json.Marshal(pedido)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/pedido_instruccion", config.Cpu.Ip_memory, config.Cpu.Port_memory)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Cpu.Ip_memory, config.Cpu.Port_memory)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)

}

func Recibir_instruccion(w http.ResponseWriter, r *http.Request) {

	log.Println("Recibir instruccion")

	decoder := json.NewDecoder(r.Body)
	var inst estructuras.Instruccion_memoria
	err := decoder.Decode(&inst)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar instruccion"))
		return
	}

	log.Println("Me llego una instruccion desde memoria")

	log.Print("Instruccion: ", inst.Instruccion)

	palabra := inst.Instruccion

	instruccion <- palabra

	log.Println("Instruccion: ", palabra)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func Setear_registro8(pcb *estructuras.Pcb_contexto, registro string, valor string) {
	numero, err := strconv.Atoi(valor)
	if err != nil {
		fmt.Println("Error al convertir el string a entero:", err)
		return
	}

	if numero < 0 || numero > 255 {
		fmt.Println("El número está fuera del rango de uint8")
		return
	}

	numeroUint8 := uint8(numero)

	switch registro {
	case "AX":
		pcb.AX = numeroUint8
		log.Print("Registro AX: " + strconv.Itoa(int(pcb.AX)))
	case "BX":
		pcb.BX = numeroUint8
	case "CX":
		pcb.CX = numeroUint8
	case "DX":
		pcb.DX = numeroUint8
	default:
		fmt.Println("Registro no válido")
	}

}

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

		/*
			instruccion, err := Fetch(pcb)

			if err != nil {
				log.Println("Error al obtener instruccion")
				return
			}
		*/

		instruccion := <-instruccion

		log.Println("Ejecutando:", instruccion)

		if instruccion == "EXIT" {
			break
		}

		palabras := strings.Split(instruccion, " ")

		switch palabras[0] {
		case "SET":

			registro := palabras[1]

			valor := strings.TrimRight(palabras[2], "\n")

			//pasar a entero valor
			valorInt, err := strconv.Atoi(valor)
			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return
			}

			prefijo := registro[:1]

			if prefijo == "E" {
				valor32 := uint32(valorInt)
				Obtener_setear_valor_registro32(pcb, registro, uint32(valor32))

			} else {
				valor8 := uint8(valorInt)
				Obtener_setear_valor_registro8(pcb, registro, valor8)
			}

			log.Print("Registro BX: " + strconv.Itoa(int(pcb.BX)))

		case "SUM":
			primerRegistro := palabras[1]
			segundoRegistro := strings.TrimRight(palabras[2], "\n")

			prefijo := primerRegistro[:1]

			if prefijo == "E" {
				valor1, err := Obtener_valor_registro32(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return
				}
				Sumar_valor_registro32(pcb, primerRegistro, valor1)

				log.Print("Registro EAX: " + strconv.Itoa(int(pcb.EAX)))

			} else {
				valor1, err := Obtener_valor_registro8(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return
				}
				Sumar_valor_registro8(pcb, primerRegistro, valor1)

				log.Print("Registro AX: " + strconv.Itoa(int(pcb.AX)))
			}

		case "SUB":
			primerRegistro := palabras[1]
			segundoRegistro := strings.TrimRight(palabras[2], "\n")

			prefijo := primerRegistro[:1]

			if prefijo == "E" {
				valor1, err := Obtener_valor_registro32(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return
				}
				Restar_valor_registro32(pcb, primerRegistro, valor1)

				log.Print("Registro EAX: " + strconv.Itoa(int(pcb.EAX)))

			} else {
				valor1, err := Obtener_valor_registro8(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return
				}
				Restar_valor_registro8(pcb, primerRegistro, valor1)

				log.Print("Registro AX: " + strconv.Itoa(int(pcb.AX)))
			}

		case "JNZ":
			registro := palabras[1]
			pcIntruccion := strings.TrimRight(palabras[2], "\n")

			pcInstruccion, err := strconv.Atoi(pcIntruccion)
			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return
			}

			verificador, err := Verificar_registro_distinto_cero(pcb, registro)
			if err != nil {
				log.Println("Error al verificar registro")
				return
			}

			if verificador {
				pcb.Program_counter = pcInstruccion
				log.Println("Instruccion a ejecutar: ", pcInstruccion)
			} else {
				log.Println("No se cumple la condicion")
			}

		case "IO_GEN_SLEEP":
			//falta implementar
			/*
				nombreIO := palabras[1]
				unidadesTrabajo := strings.TrimRight(palabras[2], "\n")
				unidadesTrabajo, err := strconv.Atoi(unidadesTrabajo)
				if err != nil {
					fmt.Println("Error al convertir el string a entero:", err)
					return
				}
			*/
			//pasar nombreIO y unidadesTrabajo al kernel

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

// Función para obtener el valor de un registro en base a su nombre
func Obtener_setear_valor_registro8(pcb *estructuras.Pcb_contexto, registro string, valor uint8) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "AX":
		pcb.AX = valor
	case "BX":
		pcb.BX = valor
	case "CX":
		pcb.CX = valor
	case "DX":
		pcb.DX = valor
	default:
		fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Obtener_setear_valor_registro32(pcb *estructuras.Pcb_contexto, registro string, valor uint32) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "EAX":
		pcb.EAX = valor
	case "EBX":
		pcb.EBX = valor
	case "ECX":
		pcb.ECX = valor
	case "EDX":
		pcb.EDX = valor
	default:
		fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Sumar_valor_registro8(pcb *estructuras.Pcb_contexto, registro string, valor uint8) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "AX":
		pcb.AX += valor
	case "BX":
		pcb.BX += valor
	case "CX":
		pcb.CX += valor
	case "DX":
		pcb.DX += valor
	default:
		fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Sumar_valor_registro32(pcb *estructuras.Pcb_contexto, registro string, valor uint32) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "EAX":
		pcb.EAX += valor
	case "EBX":
		pcb.EBX += valor
	case "ECX":
		pcb.ECX += valor
	case "EDX":
		pcb.EDX += valor
	default:
		fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Restar_valor_registro8(pcb *estructuras.Pcb_contexto, registro string, valor uint8) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "AX":
		pcb.AX -= valor
	case "BX":
		pcb.BX -= valor
	case "CX":
		pcb.CX -= valor
	case "DX":
		pcb.DX -= valor
	default:
		fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Restar_valor_registro32(pcb *estructuras.Pcb_contexto, registro string, valor uint32) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "EAX":
		pcb.EAX -= valor
	case "EBX":
		pcb.EBX -= valor
	case "ECX":
		pcb.ECX -= valor
	case "EDX":
		pcb.EDX -= valor
	default:
		fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Obtener_valor_registro8(pcb *estructuras.Pcb_contexto, registro string) (uint8, error) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "AX":
		return pcb.AX, nil
	case "BX":
		return pcb.BX, nil
	case "CX":
		return pcb.CX, nil
	case "DX":
		return pcb.DX, nil
	default:
		return 0, fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Obtener_valor_registro32(pcb *estructuras.Pcb_contexto, registro string) (uint32, error) {
	// Determinar qué registro se está solicitando y devolver su valor
	switch registro {
	case "EAX":
		return pcb.EAX, nil
	case "EBX":
		return pcb.EBX, nil
	case "ECX":
		return pcb.ECX, nil
	case "EDX":
		return pcb.EDX, nil
	default:
		return 0, fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Verificar_registro_distinto_cero(pcb *estructuras.Pcb_contexto, registro string) (bool, error) {

	switch registro {
	case "AX":
		return pcb.AX != 0, nil
	case "BX":
		return pcb.BX != 0, nil
	case "CX":
		return pcb.CX != 0, nil
	case "DX":
		return pcb.DX != 0, nil
	case "EAX":
		return pcb.EAX != 0, nil
	case "EBX":
		return pcb.EBX != 0, nil
	case "ECX":
		return pcb.ECX != 0, nil
	case "EDX":
		return pcb.EDX != 0, nil
	default:
		return false, fmt.Errorf("Registro no válido: %s", registro)
	}
}

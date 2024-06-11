package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/config"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

var TLB []*config.TLBEntry = make([]*config.TLBEntry, 0)

var interruptor_quantum = 0

func Interrupir_Proceso(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var motivo servidor.Mensaje

	err := decoder.Decode(&motivo)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar motivo"))
		return
	}
	log.Println("INTERRUPCION DE PROCESO")
	log.Println("Motivo: ", motivo.Mensaje)

	interruptor_quantum = 1

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

// Recibe el pcb del kernel
func Recibir_contexto(w http.ResponseWriter, r *http.Request) {
	interruptor_quantum = 0
	decoder := json.NewDecoder(r.Body)
	var contexto *estructuras.Pcb_contexto
	err := decoder.Decode(&contexto)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}
	log.Println("LLEGO UN PROCESO DEL KERNEL")

	pcb, err := Ejecutar_proceso(contexto)
	if err != nil {
		log.Println("Error al ejecutar proceso")
		return
	}

	log.Println("PCB: ", pcb.Program_counter)

	respuesta, err := json.Marshal(pcb)
	if err != nil {
		log.Println("Error al codificar respuesta")
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)

}

func Pedir_instruccion_memoria(pid_proceso int, pc_proceso int) (string, error) {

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

	var instruccionEjecutar estructuras.Instruccion_memoria

	json.NewDecoder(resp.Body).Decode(&instruccionEjecutar)

	log.Println("Instruccion jojo:", instruccionEjecutar.Instruccion)

	return instruccionEjecutar.Instruccion, nil

}

func Fetch(pcb *estructuras.Pcb_contexto) (string, error) {
	log.Println("Fetch")

	pid_proceso := pcb.Pid
	pc_proceso := pcb.Program_counter

	fetch, err := Pedir_instruccion_memoria(pid_proceso, pc_proceso)
	if err != nil {
		log.Println("Error al pedir instruccion a memoria")
		return "", err
	}

	return fetch, nil

}

func Ejecutar_proceso(pcb *estructuras.Pcb_contexto) (*estructuras.Pcb_contexto, error) {
	for {

		if interruptor_quantum != 0 {
			pcb.Bloqueo.Motivo = "FIN_QUANTUM"
			return pcb, nil
		}

		instruccion, err := Fetch(pcb)

		log.Printf("PID: %d - FETCH - Program Counter : %d", pcb.Pid, pcb.Program_counter) //LOG OBLIGATORIO

		if err != nil {
			log.Println("Error al obtener instruccion")
			return nil, err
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

			log.Printf("PID: %d - Ejecutando: SET - %s %s", pcb.Pid, registro, valor) //LOG OBLIGATORIO

			//pasar a entero valor
			valorInt, err := strconv.Atoi(valor)
			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return nil, err
			}

			prefijo := registro[:1]

			if prefijo == "E" || registro == "SI" || registro == "DI" {
				valor32 := uint32(valorInt)
				Obtener_setear_valor_registro32(pcb, registro, uint32(valor32))

			} else {
				valor8 := uint8(valorInt)
				Obtener_setear_valor_registro8(pcb, registro, valor8)
			}

		case "SUM":
			primerRegistro := palabras[1]
			segundoRegistro := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: SUM - %s %s", pcb.Pid, primerRegistro, segundoRegistro) //LOG OBLIGATORIO

			prefijo := primerRegistro[:1]

			if prefijo == "E" || segundoRegistro == "SI" || segundoRegistro == "DI" {
				valor1, err := Obtener_valor_registro32(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return nil, err
				}
				Sumar_valor_registro32(pcb, primerRegistro, valor1)

				//log.Print("Registro EAX: " + strconv.Itoa(int(pcb.EAX)))

			} else {
				valor1, err := Obtener_valor_registro8(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return nil, err
				}
				Sumar_valor_registro8(pcb, primerRegistro, valor1)

				log.Print("Registro AX: " + strconv.Itoa(int(pcb.AX)))
			}

		case "SUB":
			primerRegistro := palabras[1]
			segundoRegistro := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: SUB - %s %s", pcb.Pid, primerRegistro, segundoRegistro) //LOG OBLIGATORIO

			prefijo := primerRegistro[:1]

			if prefijo == "E" || segundoRegistro == "SI" || segundoRegistro == "DI" {
				valor1, err := Obtener_valor_registro32(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return nil, err
				}
				Restar_valor_registro32(pcb, primerRegistro, valor1)

				log.Print("Registro EAX: " + strconv.Itoa(int(pcb.EAX)))

			} else {
				valor1, err := Obtener_valor_registro8(pcb, segundoRegistro)
				if err != nil {
					log.Println("Error al obtener valor de registro")
					return nil, err
				}
				Restar_valor_registro8(pcb, primerRegistro, valor1)

			}

		case "RESIZE":
			tamanio, err := strconv.Atoi(palabras[1])
			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return nil, err
			}
			log.Printf("PID: %d - Ejecutando: RESIZE - %d", pcb.Pid, tamanio) //LOG OBLIGATORIO
			//ajustarMemoria(tamanio)

		case "JNZ":
			registro := palabras[1]
			pcInstruccion := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: JNZ - %s %s", pcb.Pid, registro, pcInstruccion) //LOG OBLIGATORIO

			otroPC, err := strconv.Atoi(pcInstruccion)
			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return nil, err
			}

			verificador, err := Verificar_registro_distinto_cero(pcb, registro)
			if err != nil {
				log.Println("Error al verificar registro")
				return nil, err
			}

			if verificador {
				pcb.Program_counter = otroPC
				log.Println("Instruccion a ejecutar: ", pcInstruccion)
			} else {
				log.Println("No se cumple la condicion")
			}

		case "IO_GEN_SLEEP":

			nombreIO := palabras[1]

			unidadesTrabajo := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: IO_GEN_SLEEP - %s %s", pcb.Pid, nombreIO, unidadesTrabajo) //LOG OBLIGATORIO

			pcb.Bloqueo.Motivo = "IO_GEN_SLEEP"
			pcb.Bloqueo.Parametro1 = nombreIO
			pcb.Bloqueo.Parametro2 = unidadesTrabajo
			ejecutarInterfaz(nombreIO, "IO_STDOUT_WRITE", unidadesTrabajo, "")
			pcb.Program_counter++

			return pcb, nil

		case "IO_STDIN_READ":
			// Esta instrucción solicita al Kernel que mediante la interfaz ingresada se lea desde el STDIN (Teclado) un valor cuyo
			//tamaño está delimitado por el valor del Registro Tamaño y el mismo se guarde a partir de la Dirección Lógica almacenada en el Registro Dirección.
			nombreIO := palabras[1]
			registro_direccion := palabras[2]
			registro_tamanio := palabras[3]
			pcb.Bloqueo.Motivo = "IO_STDIN_READ"
			pcb.Bloqueo.Parametro1 = nombreIO
			//signal preguntarKernel  ----- dsps kernel consulta a memoria
			//wait kernelListo
			ejecutarInterfaz(nombreIO, "IO_STDOUT_WRITE", registro_direccion, registro_tamanio)
			pcb.Program_counter++

			return pcb, nil

		case "IO_STDOUT_WRITE":
			nombreIO := palabras[1]
			registro_direccion := palabras[2]
			registro_tamanio := palabras[3]
			log.Printf("PID: %d - Ejecutando: IO_STDOUT_WRITE - %s %s %s", pcb.Pid, nombreIO, registro_direccion, registro_tamanio)
			pcb.Bloqueo.Motivo = "IO_STDOUT_WRITE"
			pcb.Bloqueo.Parametro1 = nombreIO
			//signal preguntarKernel  ----- dsps kernel consulta a memoria
			//wait kernelListo
			ejecutarInterfaz(nombreIO, "IO_STDOUT_WRITE", registro_direccion, registro_tamanio)
			pcb.Program_counter++

			return pcb, nil

		case "IO_FS_CREATE":
			nombreIO := palabras[1]
			nombreArchivo := palabras[2]
			log.Printf("PID: %d - Ejecutando: IO_STDOUT_WRITE - %s", pcb.Pid, nombreIO, nombreArchivo)
			// Creación del archivo en el sistema de archivos
			err := dialfs.CreateFile(config.Io.Dialfs_path, nombreArchivo)
			//CreateFile la subí en el discord
			if err != nil {
				log.Printf("Error creando archivo: %s", err.Error())
			}

		case "IO_FS_DELETE":
			nombreIO := palabras[1]
			nombreArchivo := palabras[2]
			log.Printf("PID: %d - Eliminar Archivo: %s", pcb.Pid, nombreIO, nombreArchivo)
			// Eliminación del archivo en el sistema de archivos
			err := dialfs.DeleteFile(config.Io.Dialfs_Path, nombreArchivo)
			//DeleteFile la subí en el discord
			if err != nil {
				log.Printf("Error eliminando archivo: %s", err.Error())
			}

		case "IO_FS_SEEK":

		case "IO_FS_TRUNCATE":
			nombreIO := palabras[1]
			nombreArchivo := palabras[2]
			registroTamanio, err := strconv.Atoi(palabras[2])
			if err != nil {
				log.Printf("Error al convertir tamaño: %s", err.Error())
				break
			}

			log.Printf("PID: %d - Truncar Archivo: %s - Tamaño: %d", pcb.Pid, nombreIO, nombreArchivo, registroTamanio)

			// Truncate del archivo en el sistema de archivos
			err = dialfs.TruncateFile(config.Io.Dialfs_Path, nombreArchivo, registroTamanio)
			//truncateFile la subí en el discord
			if err != nil {
				log.Printf("Error truncando archivo: %s", err.Error())
			}

		case "IO_FS_WRITE": //ARREGLAR
			nombreIO := palabras[1]
			nombreArchivo := palabras[2]
			registroTamanio, err := strconv.Atoi(palabras[2])
			registroDireccion := palabras[2]

			if err != nil {
				log.Printf("Error al convertir tamaño: %s", err.Error())
				break
			}
			registroPunteroArchivo, err := strconv.Atoi(palabras[4])
			if err != nil {
				log.Printf("Error al convertir puntero de archivo: %s", err.Error())
				break
			}

			log.Printf("PID: %d - Escribir Archivo: %s - Tamaño a Escribir: %d - Puntero Archivo: %d", pcb.Pid, nombreIO, nombreArchivo, registroTamanio, registroPunteroArchivo)

			// Escritura en el archivo en el sistema de archivos
			err = dialfs.WriteFile(config.Io.Dialfs_Path, nombreArchivo, registroDireccion, registroTamanio, registroPunteroArchivo)
			if err != nil {
				log.Printf("Error escribiendo en archivo: %s", err.Error())
			}

		case "IO_FS_READ": //ARREGLAR
			nombreIO := palabras[1]
			nombreArchivo := palabras[2]
			registroTamanio, err := strconv.Atoi(palabras[2])
			registroDireccion := palabras[2]
			if err != nil {
				log.Printf("Error al convertir tamaño: %s", err.Error())
				break
			}
			registroPunteroArchivo, err := strconv.Atoi(palabras[4])
			if err != nil {
				log.Printf("Error al convertir puntero de archivo: %s", err.Error())
				break
			}

			log.Printf("PID: %d - Leer Archivo: %s - Tamaño a Leer: %d - Puntero Archivo: %d", pcb.Pid, nombreIO, nombreArchivo, registroTamanio, registroPunteroArchivo)

			// Lectura del archivo en el sistema de archivos
			err = dialfs.ReadFile(config.Io.Dialfs_Path, nombreArchivo, registroDireccion, registroTamanio, registroPunteroArchivo)
			if err != nil {
				log.Printf("Error leyendo archivo: %s", err.Error())
			}

		case "WAIT":

			recurso := palabras[1]

			log.Printf("PID: %d - Ejecutando: WAIT - %s", pcb.Pid, recurso) //LOG OBLIGATORIO

			pcb.Bloqueo.Motivo = "WAIT"
			pcb.Bloqueo.Parametro1 = recurso

			pcb.Program_counter++

			return pcb, nil

		case "SIGNAL":

			recurso := palabras[1]

			log.Printf("PID: %d - Ejecutando: SIGNAL - %s", pcb.Pid, recurso) //LOG OBLIGATORIO

			pcb.Bloqueo.Motivo = "SIGNAL"
			pcb.Bloqueo.Parametro1 = recurso

			pcb.Program_counter++

			return pcb, nil

		case "MOV_IN":

			registro_datos := palabras[1]
			registro_direccion_logica := palabras[2]

			log.Printf("PID: %d - Ejecutando: MOV_IN - %s %s", pcb.Pid, registro_datos, registro_direccion_logica) //LOG OBLIGATORIO

			numero_pagina, dezplazamiento := Mmu(pcb, registro_direccion_logica)

			Pedido_lectura(pcb.Pid, numero_pagina, dezplazamiento)

		case "MOV_OUT":

		}

		pcb.Program_counter++

	}
	pcb.Bloqueo.Motivo = "EXIT"
	return pcb, nil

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
	case "SI":
		pcb.SI = valor
	case "DI":
		pcb.DI = valor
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
	case "SI":
		pcb.SI += valor
	case "DI":
		pcb.DI += valor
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
	case "SI":
		pcb.SI -= valor
	case "DI":
		pcb.DI -= valor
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
	case "SI":
		return pcb.SI, nil
	case "DI":
		return pcb.DI, nil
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
	case "SI":
		return pcb.SI != 0, nil
	case "DI":
		return pcb.DI != 0, nil
	default:
		return false, fmt.Errorf("Registro no válido: %s", registro)
	}
}

func Mmu(pcb *estructuras.Pcb_contexto, registro_direccion_logica string) (int, int) {

	tamaño_pagina := config.Tamaño_pagina_memoria.Tamaño
	fmt.Print(tamaño_pagina)

	valorRegistro, err := Obtener_valor_registro32(pcb, registro_direccion_logica)

	if err != nil {
		log.Println("Error al obtener valor de registro")
	}

	valorDireccionLogica := int(valorRegistro)

	numero_pagina := math.Floor(float64(valorDireccionLogica / tamaño_pagina))

	dezplazamiento := valorDireccionLogica - (int(numero_pagina) * tamaño_pagina)

	return int(numero_pagina), dezplazamiento

}

func Pedido_lectura(pid_proceso int, numero_pagina int, dezplazamiento int) {

	pedido := estructuras.Pedido_lectura_memoria{
		Pid:            pid_proceso,
		Numero_pagina:  numero_pagina,
		Dezplazamiento: dezplazamiento,
	}

	body, err := json.Marshal(pedido)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/pedido_lectura", config.Cpu.Ip_memory, config.Cpu.Port_memory)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Cpu.Ip_memory, config.Cpu.Port_memory)
	}

	var respuesta estructuras.Respuesta_lectura_memoria

	json.NewDecoder(resp.Body).Decode(&respuesta)

	log.Println("Valor leido:", respuesta.Valor)

}

func Agregar_a_tlb() {

}

func Buscar_en_tlb() {

}

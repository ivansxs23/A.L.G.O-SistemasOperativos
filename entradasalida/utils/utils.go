package utils

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/entradasalida/config"
)

// Definimos un nuevo tipo que embeba estructuras.Interfaz

func crearInterfaz(nombreInterfaz string, archivoConfig string) config.InterfazIO {
	var manejador config.InterfazIO
	manejador.Configuracion = config.IniciarConfiguracion(archivoConfig)
	manejador.Nombre = nombreInterfaz
	return manejador
}

var interfaces map[string]config.InterfazIO
var instruccion string

func init() {
	interfaces = make(map[string]config.InterfazIO)
}

func ejecutarInterfaz(nombreIO string, instruccion string, direccion string, tamanio string, pid int) {
	manejador, existe := interfaces[nombreIO]
	if !existe {
		log.Printf("No se encontró la interfaz con nombre: %s", nombreIO)
	}
	registro_direccion_tiempo, err := strconv.Atoi(direccion)
	if err != nil {
		fmt.Printf("Error al convertir la cadena a número: %v\n", err)
		return
	}
	registro_tamanio, err := strconv.Atoi(tamanio)
	if err != nil {
		fmt.Printf("Error al convertir la cadena a número: %v\n", err)
		return
	}

	switch manejador.Configuracion.Type {
	case "Generica":
		// Método para manejar operaciones genéricas
		fmt.Printf("Interfaz Genérica %s manejando operación\n", manejador.Nombre)
		// Simular tiempo de procesamiento
		tiempoProcesamiento := time.Duration(registro_direccion_tiempo) * time.Second
		time.Sleep(tiempoProcesamiento)

	case "StdIn":
		if instruccion == "IO_STDIN_READ" {
			// Método para manejar operaciones de STDIN
			fmt.Printf("Interfaz STDIN %s esperando entrada\n", manejador.Nombre)
			var entrada string
			fmt.Scanln(&entrada)
			if len(entrada) <= registro_tamanio {
				//signal conectarse memoria
				//wait escribir en memoria
				//EscribirEnMemoria(entrada, registro_direccion,pid)
				//signal escribir en memoria
				log.Printf("Entrada almacenada en memoria: %s\n", entrada)
			} else {
				//signal conectarse memoria
				//wait escribir en memoria
				//EscribirEnMemoria(entrada[:registro_tamanio], registro_direccion)
				// Lógica para manejar la entrada
				log.Printf("Entrada almacenada en memoria: %s\n", entrada)
			}
		} else {
			log.Printf("error")
		}

	case "StdOut":
		if instruccion == "IO_STDIN_WRITE" {
			// Método para manejar operaciones de STDOUT
			fmt.Printf("Interfaz STDOUT %s leyendo de la memoria\n", manejador.Nombre)

			// Lógica para manejar la salida

			//signal conectarse memoria
			//wait leer en memoria
			//salida := Leer_en_Memoria(registro_direccion, registro_tamanio)
			//signal leer en memoria
			//log.Printf("lo leido de memoria es:  %s")
			// Lógica para manejar la salida
			//fmt.Println("Salida:", salida)

			salida := "Datos de ejemplo desde la memoria"
			fmt.Println("Salida:", salida)

			// Simular tiempo de procesamiento
			tiempoProcesamiento := time.Duration(manejador.Configuracion.Unit_work_time) * time.Second
			time.Sleep(tiempoProcesamiento)
		} else {
			log.Printf("error")
		}
	}
}

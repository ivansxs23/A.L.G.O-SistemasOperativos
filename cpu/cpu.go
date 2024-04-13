package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/config"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	directorioActual, erro := os.Getwd()
	if erro != nil {
		fmt.Println("Error al obtener el directorio actual:", erro)
		return
	}

	cliente.ConfigurarLogger("cpu", directorioActual)
	log.Println("Soy un log")

	path_json := directorioActual + "/config.json"

	config.Cpu = config.IniciarConfiguracion(path_json) //path hardcodeado
	// validar que la config este cargada correctamente

	if config.Cpu == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	log.Printf("Configuracion cargada: %+v\n", config.Cpu)

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	mux.HandleFunc("/contexto", utils.Recibir_contexto)
	mux.HandleFunc("/instruccion_proceso", utils.Recibir_instruccion)

	puerto := strconv.Itoa(config.Cpu.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux) // Puerto de CPU Hardcodeado
	if err != nil {
		panic(err)
	}

}

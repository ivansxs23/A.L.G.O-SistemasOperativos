package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/config"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	cliente.ConfigurarLogger("cpu")
	log.Println("Soy un log")

	config.Cpu = config.IniciarConfiguracion("/Users/adriangil/tp-2024-1c-Los-Pre-Alfa/cpu/config.json") //path hardcodeado
	// validar que la config este cargada correctamente

	if config.Cpu == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	log.Printf("Configuracion cargada: %+v\n", config.Cpu)

	cliente.EnviarMensaje(config.Cpu.Ip_memory, config.Cpu.Port_memory, "Hola memoria")

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	puerto := strconv.Itoa(config.Cpu.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux) // Puerto de CPU Hardcodeado
	if err != nil {
		panic(err)
	}

}

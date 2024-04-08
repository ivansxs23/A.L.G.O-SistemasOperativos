package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/utils"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	cliente.ConfigurarLogger("cpu")
	log.Println("Soy un log")

	utils.Cpu = utils.IniciarConfiguracion("/Users/adriangil/tp-2024-1c-Los-Pre-Alfa/cpu/config.json") //path hardcodeado
	// validar que la config este cargada correctamente

	if utils.Cpu == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	log.Printf("Configuracion cargada: %+v\n", utils.Cpu)

	cliente.EnviarMensaje(utils.Cpu.Ip_memory, utils.Cpu.Port_memory, "Hola memoria")

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	puerto := strconv.Itoa(utils.Cpu.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux) // Puerto de CPU Hardcodeado
	if err != nil {
		panic(err)
	}

}

package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	cliente.ConfigurarLogger()
	log.Println("Soy un log")

	utils.Kernel = utils.IniciarConfiguracion("/Users/adriangil/tp-2024-1c-Los-Pre-Alfa/kernel/config.json") //path hardcodeado
	// validar que la config este cargada correctamente

	if utils.Kernel == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	//log.Printf("Configuracion cargada: %+v\n", utils.Kernel)

	//cliente.EnviarMensaje(utils.Kernel.Ip_memory, utils.Kernel.Port_memory, "Hola memoria")
	//cliente.EnviarMensaje(utils.Kernel.Ip_cpu, utils.Kernel.Port_cpu, "Hola Cpu")

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	mux.HandleFunc("/process", utils.HandleProcessRequest) //Implementacion de iniciar proceso

	puerto := strconv.Itoa(utils.Kernel.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

}

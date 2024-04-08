package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/apis"
	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/planificador"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	cliente.ConfigurarLogger("kernel")
	log.Println("Soy un log")

	config.Kernel = config.IniciarConfiguracion("./kernel/config.json") //path hardcodeado
	// validar que la config este cargada correctamente

	if config.Kernel == nil {
		log.Println("Error al cargar la configuración")
		return
	}
	//hola

	go planificador.IniciarPlanificadorLargoPlazo()

	//log.Printf("Configuracion cargada: %+v\n", utils.Kernel)

	//cliente.EnviarMensaje(utils.Kernel.Ip_memory, utils.Kernel.Port_memory, "Hola memoria")
	//cliente.EnviarMensaje(utils.Kernel.Ip_cpu, utils.Kernel.Port_cpu, "Hola Cpu")

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	//EndPoints Para el Checkpoint 1

	mux.HandleFunc("/PUT/process", apis.HandleProcessRequest)                //Implementacion de iniciar proceso Probado
	mux.HandleFunc("/PUT/plani", apis.HandlePlanificationRequest)            //Implementacion de reanudar planificacion Probado
	mux.HandleFunc("/DELETE/process/", apis.HandleTerminateProcess)          //Implementacion de terminar proceso Probado
	mux.HandleFunc("/GET/process/", apis.HandleFuncandleProcessStateRequest) //Implementacion de ver estado de proceso Probado
	mux.HandleFunc("/GET/process", apis.HandleListProcessesRequest)          //Implementacion de listar procesos Probado
	mux.HandleFunc("/DELETE/plani", apis.HandlePausePlanificationRequest)    //Implementacion de pausar planificacion Probado

	puerto := strconv.Itoa(config.Kernel.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

}

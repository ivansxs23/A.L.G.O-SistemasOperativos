package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/apis"
	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/planificador"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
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

	sem_multiprogramacion := make(chan estructuras.Pcb, config.Kernel.Multiprogramming)
	go planificador.IniciarPlanificadorLargoPlazo(sem_multiprogramacion)
	go planificador.PlanificadorCortoPlazo(sem_multiprogramacion)

	//log.Printf("Configuracion cargada: %+v\n", utils.Kernel)

	//cliente.EnviarMensaje(utils.Kernel.Ip_memory, utils.Kernel.Port_memory, "Hola memoria")
	//cliente.EnviarMensaje(utils.Kernel.Ip_cpu, utils.Kernel.Port_cpu, "Hola Cpu")

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	//EndPoints Para el Checkpoint 1

	mux.HandleFunc("/process", apis.HandleRequestIniciar_Listar) //Implementacion de iniciar proceso Probado o Implementacion de listar procesos Probado

	mux.HandleFunc("/process/", apis.HandleRequestTerminar_VerEstado) //Implementacion de terminar proceso Probado o Implementacion de ver estado de proceso Probado

	mux.HandleFunc("/plani", apis.HandleIniciar_Pausar_Planificacion) //Implementacion de reanudar planificacion Probado o Implementacion de pausar planificacion Probado

	puerto := strconv.Itoa(config.Kernel.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

}

package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/apis"
	"github.com/sisoputnfrba/tp-golang/kernel/config"
	"github.com/sisoputnfrba/tp-golang/kernel/planificador"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	directorioActual, erro := os.Getwd()
	if erro != nil {
		fmt.Println("Error al obtener el directorio actual:", erro)
		return
	}

	cliente.ConfigurarLogger("kernel", directorioActual)
	log.Println("Soy un log")

	// Concatenar la ruta del directorio actual con la ubicación del archivo de configuración

	// Usar la ruta del archivo de configuración
	fmt.Println("Ruta del archivo de configuración:", directorioActual)

	path_json := directorioActual + "/config.json"

	config.Kernel = config.IniciarConfiguracion(path_json) //path hardcodeado
	// validar que la config este cargada correctamente

	if config.Kernel == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	sem_multiprogramacion := make(chan estructuras.Pcb, config.Kernel.Multiprogramming)

	go planificador.IniciarPlanificadorLargoPlazo(sem_multiprogramacion)

	//planificador.CrearProceso(1)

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

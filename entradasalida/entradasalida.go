package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/entradasalida/config"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	directorioActual, erro := os.Getwd()
	if erro != nil {
		fmt.Println("Error al obtener el directorio actual:", erro)
		return
	}

	cliente.ConfigurarLogger("entradasalida", directorioActual)
	log.Println("Soy un log")

	path_json := directorioActual + "/config.json"

	config.Io = config.IniciarConfiguracion(path_json) //path hardcodeado

	log.Printf("Configuracion cargada: %+v\n", config.Io)
	// validar que la config este cargada correctamente

	if config.Io == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	puerto := strconv.Itoa(config.Io.Port)
	puerto = ":" + puerto

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

	//crear un channel para recibir mensajes de otros modulos

}

package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/memoria/utils"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	cliente.ConfigurarLogger()
	log.Println("Soy un log")

	utils.Memoria = utils.IniciarConfiguracion("/Users/adriangil/tp-2024-1c-Los-Pre-Alfa/memoria/config.json")
	// validar que la config este cargada correctamente

	if utils.Memoria == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	puerto := strconv.Itoa(utils.Memoria.Port)
	puerto = ":" + puerto

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

	servidor.RecibirPaquetes(nil, nil)

}

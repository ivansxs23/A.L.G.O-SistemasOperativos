package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/memoria/apis"
	"github.com/sisoputnfrba/tp-golang/memoria/config"
	"github.com/sisoputnfrba/tp-golang/memoria/utils"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	directorioActual, erro := os.Getwd()
	if erro != nil {
		fmt.Println("Error al obtener el directorio actual:", erro)
		return
	}

	cliente.ConfigurarLogger("memoria", directorioActual)
	log.Println("Soy un log")

	path_json := directorioActual + "/config.json"

	config.Memoria = config.IniciarConfiguracion(path_json)

	log.Printf("Configuracion cargada: %+v\n", config.Memoria)
	// validar que la config este cargada correctamente

	if config.Memoria == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	memoria := make([]byte, config.Memoria.Memory_size)

	marcos_libres := make([]bool, config.Memoria.Memory_size/config.Memoria.Page_size)

	//texto := "hola"
	//cadena := []byte(texto)
	//memoria = append(cadena, memoria...)

	//fmt.Println(memoria)

	go utils.InicializarMemoria(memoria, marcos_libres)

	mux := http.NewServeMux()

	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)
	mux.HandleFunc("/pedido_instruccion", utils.Buscar_instruccion)
	mux.HandleFunc("/crear_proceso", utils.Crear_proceso)

	mux.HandleFunc("/escribir_memoria", utils.Reajustar_proceso_memoria)

	mux.HandleFunc("/tamaño_pagina", config.Dar_Tamaño_pagina)

	mux.HandleFunc("/pedido_lectura", utils.Pedido_lectura)

	mux.HandleFunc("/interfaz", apis.Interfaz_Conexion) //Interfaz IO

	puerto := strconv.Itoa(config.Memoria.Port)
	puerto = ":" + puerto

	log.Print("Escuchando en puerto: ", puerto)

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

}

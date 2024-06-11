package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/entradasalida/config"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

func main() {

	//fmt.Print(os.Args)

	directorioActual, erro := os.Getwd()
	if erro != nil {
		fmt.Println("Error al obtener el directorio actual:", erro)
		return
	}
	path_json := directorioActual + "/config.json"

	config.Io = config.IniciarConfiguracion(path_json)
	cliente.ConfigurarLogger("entradasalida", directorioActual)
	nombreIO := os.Args[1]
	pathIo := os.Args[2]

	log.Printf("Path: %s\n ", pathIo)
	log.Printf("Nombre IO: %s\n: ", nombreIO)

	config.Io = config.IniciarConfiguracion(pathIo) // "/Users/adriangil/tp-2024-1c-Los-Pre-Alfa/entradasalida/config.json"

	ConectarseConKernel(nombreIO)

	mux := http.NewServeMux()
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)
	mux.HandleFunc("/kernel", PeticionKernel)

	mux.HandleFunc("/ejecutar_Interfaz", utils.Ejecutar)

	puerto := strconv.Itoa(config.Io.Port)
	puerto = ":" + puerto

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

}

func ConectarseConKernel(nombreIO string) {

	interfaz := estructuras.Interfaz{
		Nombre: nombreIO, Tipo: config.Io.Type, UnidadesTrabajo: config.Io.Unit_work_time,
		Ip: "127.0.0.1", Port: config.Io.Port,
	}

	body, err := json.Marshal(interfaz)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/interfaz", config.Io.Ip_kernel, config.Io.Port_kernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Io.Ip_kernel, config.Io.Port_kernel)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)

}

func PeticionKernel(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	var mensaje cliente.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

//DialFS

func ConectarseConMemoria(nombreIO string) {

	interfaz := estructuras.Interfaz{
		Nombre: nombreIO, Tipo: config.Io.Type, UnidadesTrabajo: config.Io.Unit_work_time,
		Ip: "127.0.0.1", Port: config.Io.Port,
	}

	body, err := json.Marshal(interfaz)
	if err != nil {
		log.Printf("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/interfaz", config.Io.Ip_memory, config.Io.Port_memory)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", config.Io.Ip_memory, config.Io.Port_memory)
	}

	log.Printf("respuesta del servidor: %s", resp.Status)

}

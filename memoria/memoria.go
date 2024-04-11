package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/memoria/config"
	"github.com/sisoputnfrba/tp-golang/utils/cliente"
	"github.com/sisoputnfrba/tp-golang/utils/servidor"
)

var messages = make(chan string)

func main() {

	cliente.ConfigurarLogger("memoria")
	log.Println("Soy un log")

	config.Memoria = config.IniciarConfiguracion("/Users/adriangil/tp-2024-1c-Los-Pre-Alfa/memoria/config.json")
	// validar que la config este cargada correctamente

	if config.Memoria == nil {
		log.Println("Error al cargar la configuración")
		return
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", servidor.RecibirPaquetes)
	mux.HandleFunc("/mensaje", servidor.RecibirMensaje)

	// Función para manejar mensajes recibidos
	go func() {

		msg := <-messages
		log.Println("Mensaje recibido: ", msg)

	}()

	puerto := strconv.Itoa(config.Memoria.Port)
	puerto = ":" + puerto

	//panic("no implementado!")
	err := http.ListenAndServe(puerto, mux)
	if err != nil {
		panic(err)
	}

	//crear un channel para recibir mensajes de otros modulos

}

/*
func ReadLineFromFile(filePath string, lineNumber int) (string, error) {
	// Abrir el archivo
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Crear un lector bufio
	reader := bufio.NewReader(file)

	// Contador para seguir la línea
	lineCount := 0

	// Leer el archivo línea por línea
	for {
		// Leer una línea del archivo
		line, err := reader.ReadString('\n')
		if err != nil {
			// Verificar si se llegó al final del archivo
			if err.Error() == "EOF" {
				break
			} else {
				return "", err
			}
		}

		// Incrementar el contador de línea
		lineCount++

		// Si es la línea deseada, devolver su contenido
		if lineCount == lineNumber {
			return line, nil
		}
	}

	// Si la línea deseada no se encontró, devolver un error
	return "", fmt.Errorf("No se encontró la línea %d en el archivo", lineNumber)
}


EN EL MAIN

	path := config.Memoria.PathIntruciones + req.Path
	lineNumber := 4
	content, err := ReadLineFromFile(path, lineNumber)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Contenido de la línea %d: %s", lineNumber, content)


*/

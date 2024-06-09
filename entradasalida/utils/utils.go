package utils

import (
	"fmt"
	"time"

	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

// Definimos un nuevo tipo que embeba estructuras.Interfaz
type ManejadorIO struct {
	*estructuras.Interfaz
}

// Método para manejar operaciones genéricas
func (manejador *ManejadorIO) ManejarOperacionGenerica(operacion string, canalKernel chan string) {
	fmt.Printf("Interfaz Genérica %s manejando operación: %s\n", manejador.Nombre, operacion)

	// Simular tiempo de procesamiento
	tiempoProcesamiento := time.Duration(manejador.UnidadesTrabajo) * time.Second
	time.Sleep(tiempoProcesamiento)

	// Notificar al kernel que la operación ha sido completada
	canalKernel <- fmt.Sprintf("Operación %s completada por %s", operacion, manejador.Nombre)
}

// Método para manejar operaciones de STDIN
func (manejador *ManejadorIO) ManejarOperacionStdin(canalKernel chan string) {
	fmt.Printf("Interfaz STDIN %s esperando entrada\n", manejador.Nombre)

	var entrada string
	fmt.Scanln(&entrada)

	// Lógica para manejar la entrada
	fmt.Printf("Entrada almacenada en memoria: %s\n", entrada)

	// Notificar al kernel que la operación ha sido completada
	canalKernel <- fmt.Sprintf("Entrada STDIN completada por %s", manejador.Nombre)
}

// Método para manejar operaciones de STDOUT
func (manejador *ManejadorIO) ManejarOperacionStdout(canalKernel chan string) {
	fmt.Printf("Interfaz STDOUT %s leyendo de la memoria\n", manejador.Nombre)

	// Lógica para manejar la salida
	salida := "Datos de ejemplo desde la memoria"
	fmt.Println("Salida:", salida)

	// Simular tiempo de procesamiento
	tiempoProcesamiento := time.Duration(manejador.UnidadesTrabajo) * time.Second
	time.Sleep(tiempoProcesamiento)

	// Notificar al kernel que la operación ha sido completada
	canalKernel <- fmt.Sprintf("Salida STDOUT completada por %s", manejador.Nombre)
}

package utils

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

// Recibe el pcb del kernel
func Recibir_contexto(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var contexto estructuras.Pcb_contexto
	err := decoder.Decode(&contexto)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	log.Println("Me llego un proceso desde kernel")

	log.Print("Pid: ", contexto.Pid)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

package apis

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/interfaces"
	"github.com/sisoputnfrba/tp-golang/utils/estructuras"
)

func Interfaz_Conexion(w http.ResponseWriter, r *http.Request) {
	decode := json.NewDecoder(r.Body)
	var interfaz *estructuras.Interfaz
	err := decode.Decode(&interfaz)
	if err != nil {
		log.Printf("error decodificando mensaje: %s", err.Error())
	}

	log.Println("Interfaz: ", interfaz.Nombre)
	log.Println("Tipo: ", interfaz.Tipo)
	log.Println("Ip: ", interfaz.Ip)
	log.Println("Puerto: ", interfaz.Port)

	confirmacion, err := interfaces.SetInterfaz(interfaz)

	if err != nil {
		log.Printf("error seteando interfaz: %s", err.Error())
	}

	if confirmacion {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}

}

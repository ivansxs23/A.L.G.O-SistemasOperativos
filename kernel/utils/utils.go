package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Config_kernel struct {
	Port                int      `json:"port"`
	Ip_memory           string   `json:"ip_memory"`
	Port_memory         int      `json:"port_memory"`
	Ip_cpu              string   `json:"ip_cpu"`
	Port_cpu            int      `json:"port_cpu"`
	Planning_algorithm  string   `json:"planning_algorithm"`
	Quantum             int      `json:"quantum"`
	Resources           []string `json:"resources"`
	Resources_instances []int    `json:"resources_instances"`
	Multiprogramming    int      `json:"multiprogramming"`
}

var Kernel *Config_kernel

type ProcessRequest struct {
	Path string `json:"path"`
}

type ProcessResponse struct {
	Pid int `json:"Pid"`
}

var pid int = 0 //Process ID

// Implementacion de iniciar proceso
func HandleProcessRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req ProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al decodificar la solicitud", http.StatusBadRequest)
		return
	}

	// Verificar si el archivo existe
	fileInfo, err := os.Stat(req.Path)
	if os.IsNotExist(err) {
		http.Error(w, "El archivo no existe", http.StatusBadRequest)
		return
	}

	if fileInfo.IsDir() {
		http.Error(w, "El path corresponde a un directorio, se espera un archivo de texto", http.StatusBadRequest)
		return
	}

	// Leer el contenido del archivo
	/*
		content, err := os.ReadFile(req.Path)
		if err != nil {
			http.Error(w, "Error al leer el archivo", http.StatusInternalServerError)
			return
		}
	*/

	// Devolver el contenido como respuesta
	resp := ProcessResponse{
		Pid: pid, //Devolver el Pid del proceso iniciado
	}

	pid++ // Sumar 1 al pid

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func IniciarConfiguracion(filePath string) *Config_kernel {
	var config *Config_kernel
	configFile, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer configFile.Close()

	jsonParser := json.NewDecoder(configFile)
	jsonParser.Decode(&config)

	return config
}

package config

import (
	"container/list"
	"encoding/json"
	"log"
	"os"
)

type Config_cpu struct {
	Port               int    `json:"port"`
	Ip_memory          string `json:"ip_memory"`
	Port_memory        int    `json:"port_memory"`
	Number_felling_tlb int    `json:"number_felling_tlb"`
	Algorithm_tlb      string `json:"algorithm_tlb"`
}

var Cpu *Config_cpu

// Estructura para representar una entrada en la TLB
type TLBEntry struct {
	PID    int
	Pagina int
	Marco  int
}

// Estructura para representar la TLB
type TLB struct {
	Entries         map[int]*list.Element // Mapa para acceso rápido
	List            *list.List            // Lista para manejar orden de entradas
	MaxEntries      int
	ReplacementAlgo string
}

func IniciarConfiguracion(filePath string) *Config_cpu {
	var config *Config_cpu
	configFile, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer configFile.Close()

	jsonParser := json.NewDecoder(configFile)
	jsonParser.Decode(&config)

	return config
}

package config

import (
	"encoding/json"
	"log"
	"os"
)

type Config_memoria struct {
	Port             int    `json:"port"`
	Memory_size      int    `json:"memory_size"`
	Page_size        int    `json:"page_size"`
	Instruction_path string `json:"instructions_path"`
	Delay_response   int    `json:"delay_response"`
}

var Memoria *Config_memoria

func IniciarConfiguracion(filePath string) *Config_memoria {
	var config *Config_memoria
	configFile, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer configFile.Close()

	jsonParser := json.NewDecoder(configFile)
	jsonParser.Decode(&config)

	return config
}

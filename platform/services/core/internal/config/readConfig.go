package config

import (
	"encoding/json"
	"os"
)

type ConfigStruct struct {
	Server ServerConfig `json:"server"`
	MySQL  MySQLConfig  `json:"mysql"`
}

type ServerConfig struct {
	Port string `json:"port"`
}

type MySQLConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
}

var Config ConfigStruct

func InitConfig() {
	var configFile []byte
	var err error
	configFile, err = os.ReadFile("config/config.json")
	if err != nil {
		panic(err)
	}
	err = json.Unmarshal(configFile, &Config)
	if err != nil {
		panic(err)
	}
}

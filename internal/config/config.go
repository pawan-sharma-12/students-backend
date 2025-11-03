package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Http_server struct {
	Address string `yaml : "address" env-required :"true"`
}
type Config struct {
	Env          string `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	Storage_path string `yaml:"storage_path" env:"STORAGE_PATH" env-required:"true"`
	Http_server  `yaml:"http_server"`
}

func MustLoad() *Config {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")
	if configPath == "" {
		flags := flag.String("config", "", "Path to config file")
		flag.Parse()
		configPath = *flags
		if configPath == "" {
			log.Fatal("Config path is required")
		}
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Config file does not exist: %s", configPath)
	}
	var conf Config
	err := cleanenv.ReadConfig(configPath, &conf)
	if err != nil {
		log.Fatalf("Failed to read config: %v", err.Error())
	}
	return &conf
}

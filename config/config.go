package config

import (
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

var (
	cfg  *Config
	once sync.Once
)

type Config struct {
	// Application
	APPName string
	APPHost string
	APPPort string
	APPAddr string

	// Databases
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string
	DBSSLMode  string
	DBTimezone string
}

func Load() *Config {
	once.Do(func() {
		if err := godotenv.Load(); err != nil {
			log.Fatal(err)
		}

		cfg = &Config{
			APPName: os.Getenv("APP_NAME"),
			APPHost: os.Getenv("APP_HOST"),
			APPPort: os.Getenv("APP_PORT"),
			APPAddr: fmt.Sprintf("%s:%s", os.Getenv("APP_HOST"), os.Getenv("APP_PORT")),

			DBHost:     os.Getenv("DB_HOST"),
			DBUser:     os.Getenv("DB_USER"),
			DBPassword: os.Getenv("DB_PASSWORD"),
			DBName:     os.Getenv("DB_NAME"),
			DBPort:     os.Getenv("DB_PORT"),
			DBSSLMode:  os.Getenv("DB_SSLMODE"),
			DBTimezone: os.Getenv("DB_TIMEZONE"),
		}
	})

	return cfg
}

package config

import (
	"fmt"
	"os"

	"github.com/SIIWEB-DEV/learn-go-gin-api/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDB inicializa la conexión a la base de datos PostgreSQL utilizando variables de entorno.
// Si no se proveen variables, se utilizarán valores por defecto locales.
// También realiza la migración automática (AutoMigrate) para los modelos User y City.
func InitDB() (*gorm.DB, error) {
	// Leemos las configuraciones de la base de datos de las variables de entorno.
	// Esto es ideal para que el contenedor de Docker pueda proveer estas configuraciones dinámicamente.
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "gin_db")
	sslmode := getEnv("DB_SSLMODE", "disable")

	// Construimos la cadena de conexión (Data Source Name - DSN)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbname, port, sslmode)

	// Conectamos a PostgreSQL usando el driver de postgres para GORM
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("error al conectar con la base de datos PostgreSQL: %w", err)
	}

	// AutoMigrate crea las tablas y campos necesarios en caliente, sin perder datos existentes
	err = db.AutoMigrate(&models.User{}, &models.City{})
	if err != nil {
		return nil, fmt.Errorf("error al migrar esquemas de base de datos PostgreSQL: %w", err)
	}

	return db, nil
}

// getEnv es una función auxiliar que obtiene el valor de una variable de entorno
// o retorna un valor alternativo (fallback) si la variable no está definida.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

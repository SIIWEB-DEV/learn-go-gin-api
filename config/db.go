package config

import (
	"fmt"

	"github.com/SIIWEB-DEV/learn-go-gin-api/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// InitDB inicializa la conexión a la base de datos SQLite y realiza
// la migración de esquemas en caliente (AutoMigrate) para los modelos de datos.
func InitDB(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("error al conectar con la base de datos: %w", err)
	}

	// AutoMigrate crea las tablas, claves primarias y campos si no existen,
	// o agrega nuevas columnas sin eliminar datos existentes.
	err = db.AutoMigrate(&models.User{})
	if err != nil {
		return nil, fmt.Errorf("error al migrar esquemas de base de datos: %w", err)
	}

	return db, nil
}

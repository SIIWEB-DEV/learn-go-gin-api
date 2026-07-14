package main

import (
	"log"

	"github.com/SIIWEB-DEV/learn-go-gin-api/config"
	"github.com/SIIWEB-DEV/learn-go-gin-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inicializar la conexión a SQLite y realizar migraciones automáticas.
	// La configuración está aislada en el paquete 'config'.
	db, err := config.InitDB("users.db")
	if err != nil {
		log.Fatalf("No se pudo inicializar la base de datos: %v", err)
	}
	log.Println("Base de datos conectada e inicializada correctamente.")

	// 2. Crear instancia por defecto de Gin.
	r := gin.Default()

	// 3. Configurar e inyectar rutas de la API pasándole el enrutador y la DB.
	routes.SetupRoutes(r, db)

	// 4. Iniciar el servidor web en el puerto 8080.
	log.Println("Servidor iniciado en http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Error al arrancar el servidor: %v", err)
	}
}

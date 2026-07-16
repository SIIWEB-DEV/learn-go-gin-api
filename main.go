package main

import (
	"log"

	"github.com/SIIWEB-DEV/learn-go-gin-api/config"
	"github.com/SIIWEB-DEV/learn-go-gin-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inicializar la conexión a PostgreSQL y realizar migraciones automáticas.
	// La configuración se lee automáticamente desde variables de entorno en el paquete 'config'.
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("No se pudo inicializar la base de datos PostgreSQL: %v", err)
	}
	log.Println("Base de datos PostgreSQL conectada e inicializada correctamente.")

	// 2. Inicializar la conexión a Redis.
	// Se conecta al servidor de caché para acelerar las lecturas del modelo de ciudades.
	rdb, err := config.InitRedis()
	if err != nil {
		log.Fatalf("No se pudo inicializar Redis: %v", err)
	}
	log.Println("Cliente Redis conectado e inicializado correctamente.")

	// 3. Crear la instancia por defecto del framework Gin.
	r := gin.Default()

	// 4. Configurar e inyectar rutas de la API pasándole el enrutador de Gin, la DB de Postgres y el cliente de Redis.
	routes.SetupRoutes(r, db, rdb)

	// 5. Iniciar el servidor web en el puerto 8080.
	log.Println("Servidor iniciado en http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Error al arrancar el servidor: %v", err)
	}
}

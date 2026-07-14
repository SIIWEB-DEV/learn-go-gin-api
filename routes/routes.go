package routes

import (
	"github.com/SIIWEB-DEV/learn-go-gin-api/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes configura y asocia las rutas HTTP con sus respectivos manejadores.
// Al recibir la instancia de la DB y el Engine de Gin, centralizamos todas las rutas.
func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	// Inicializar el manejador de usuarios con la inyección de dependencias
	userHandler := handlers.NewUserHandler(db)

	// Definir las rutas
	r.POST("/users", userHandler.CreateUser)
	r.GET("/users", userHandler.GetUsers)
}

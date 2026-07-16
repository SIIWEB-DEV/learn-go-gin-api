package routes

import (
	"github.com/SIIWEB-DEV/learn-go-gin-api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SetupRoutes configura y asocia las rutas HTTP con sus respectivos manejadores.
// Inyectamos la conexión a la base de datos PostgreSQL (db) y al cliente de Redis (rdb)
// para mantener los manejadores desacoplados de variables globales.
func SetupRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// Inicializar el manejador de usuarios con la inyección de dependencias de DB
	userHandler := handlers.NewUserHandler(db)

	// Inicializar el manejador de ciudades inyectando Postgres y Redis
	cityHandler := handlers.NewCityHandler(db, rdb)

	// Rutas de Usuarios
	r.POST("/users", userHandler.CreateUser)
	r.GET("/users", userHandler.GetUsers)

	// Rutas de Ciudades
	r.POST("/ciudades", cityHandler.CreateCity)       // Crear una nueva ciudad
	r.GET("/ciudades", cityHandler.GetCities)         // Obtener todas las ciudades (con caché Redis)
	r.GET("/ciudades/:id", cityHandler.GetCity)       // Obtener ciudad específica por ID (con caché Redis)
}

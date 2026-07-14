package handlers

import (
	"net/http"

	"github.com/SIIWEB-DEV/learn-go-gin-api/dtos"
	"github.com/SIIWEB-DEV/learn-go-gin-api/models"
	"github.com/SIIWEB-DEV/learn-go-gin-api/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserHandler agrupa todos los manejadores HTTP relacionados con los usuarios.
// Usamos una estructura para inyectar la dependencia de la base de datos,
// evitando variables globales y facilitando la testing posterior.
type UserHandler struct {
	DB *gorm.DB
}

// NewUserHandler crea una nueva instancia de UserHandler con la conexión de DB inyectada.
func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{DB: db}
}

// CreateUser maneja la creación de un nuevo usuario (POST /users).
func (h *UserHandler) CreateUser(c *gin.Context) {
	var input dtos.CreateUserDTO

	// 1. Validar el formato y datos obligatorios del JSON de entrada usando el DTO.
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Hashear la contraseña usando la función de utilidad encriptada.
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno al procesar la contraseña"})
		return
	}

	// 3. Mapear los datos del DTO al Modelo de la base de datos.
	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: hashedPassword,
		Age:      input.Age,
	}

	// 4. Guardar el registro en la base de datos SQLite.
	if err := h.DB.Create(&user).Error; err != nil {
		// Generalmente esto ocurre si viola la restricción `unique` de Username o Email.
		c.JSON(http.StatusConflict, gin.H{"error": "El nombre de usuario o correo electrónico ya están registrados"})
		return
	}

	// 5. Responder con los datos del usuario recién creado.
	// La contraseña se ocultará automáticamente gracias al tag `json:"-"` en el struct models.User.
	c.JSON(http.StatusCreated, user)
}

// GetUsers maneja la lista de todos los usuarios registrados (GET /users).
func (h *UserHandler) GetUsers(c *gin.Context) {
	var users []models.User

	// Realizar la consulta a SQLite.
	if err := h.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudieron obtener los usuarios"})
		return
	}

	// Responder con la lista de usuarios y un estado HTTP 200 OK.
	c.JSON(http.StatusOK, users)
}

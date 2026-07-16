package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/SIIWEB-DEV/learn-go-gin-api/dtos"
	"github.com/SIIWEB-DEV/learn-go-gin-api/models"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// CityHandler maneja las peticiones HTTP para ciudades,
// inyectando la conexión a PostgreSQL (GORM) y a Redis.
type CityHandler struct {
	DB    *gorm.DB
	Redis *redis.Client
}

// NewCityHandler crea y retorna un nuevo CityHandler.
func NewCityHandler(db *gorm.DB, rdb *redis.Client) *CityHandler {
	return &CityHandler{DB: db, Redis: rdb}
}

// CreateCity maneja la creación de una ciudad (POST /ciudades).
// Guarda en Postgres e invalida el caché general de ciudades para mantener la consistencia.
func (h *CityHandler) CreateCity(c *gin.Context) {
	var input dtos.CreateCityDTO

	// Validar el body JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	city := models.City{
		Name:    input.Name,
		Country: input.Country,
	}

	// Guardar en la base de datos PostgreSQL
	if err := h.DB.Create(&city).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "La ciudad ya existe o hubo un error al guardar"})
		return
	}

	// IMPORTANTE: Al crear una nueva ciudad, la lista cacheada de "todas las ciudades" queda desactualizada.
	// Eliminamos la clave "cities:all" de Redis para obligar a que la siguiente consulta busque en Postgres (invalidación de caché).
	ctx := context.Background()
	h.Redis.Del(ctx, "cities:all")

	c.JSON(http.StatusCreated, city)
}

// GetCity obtiene una ciudad por ID usando caché (GET /ciudades/:id).
// Sigue el patrón Cache-Aside:
// 1. Revisa si el dato existe en Redis. Si sí, lo retorna inmediatamente (Cache Hit).
// 2. Si no, consulta PostgreSQL (Cache Miss).
// 3. Guarda el resultado en Redis para futuras peticiones antes de retornarlo.
func (h *CityHandler) GetCity(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de ciudad inválido"})
		return
	}

	ctx := context.Background()
	cacheKey := fmt.Sprintf("city:%d", id)

	// 1. Intentar leer desde Redis (Cache Hit)
	val, err := h.Redis.Get(ctx, cacheKey).Result()
	if err == nil {
		// Éxito: el dato estaba cacheado. Lo deserializamos a nuestra estructura City.
		var cachedCity models.City
		if err := json.Unmarshal([]byte(val), &cachedCity); err == nil {
			c.Header("X-Cache", "HIT") // Añadimos una cabecera para informar que vino del caché.
			c.JSON(http.StatusOK, cachedCity)
			return
		}
	}

	// 2. Si no está en caché (Cache Miss), consultar en Postgres
	var city models.City
	if err := h.DB.First(&city, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Ciudad no encontrada"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		}
		return
	}

	// 3. Serializar y guardar en Redis con un TTL (Time To Live) de 10 minutos.
	// Si la ciudad no cambia seguido, no hay necesidad de consultar la base de datos constantemente.
	cityJSON, err := json.Marshal(city)
	if err == nil {
		h.Redis.Set(ctx, cacheKey, cityJSON, 10*time.Minute)
	}

	c.Header("X-Cache", "MISS") // Cabecera informando que se consultó la DB relacional.
	c.JSON(http.StatusOK, city)
}

// GetCities obtiene todas las ciudades de la base de datos (GET /ciudades).
// También utiliza caché de Redis para almacenar la lista completa por un periodo más corto (5 minutos).
func (h *CityHandler) GetCities(c *gin.Context) {
	ctx := context.Background()
	cacheKey := "cities:all"

	// 1. Intentar obtener la lista desde Redis (Cache Hit)
	val, err := h.Redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var cities []models.City
		if err := json.Unmarshal([]byte(val), &cities); err == nil {
			c.Header("X-Cache", "HIT")
			c.JSON(http.StatusOK, cities)
			return
		}
	}

	// 2. Si no está en caché, consultar en PostgreSQL (Cache Miss)
	var cities []models.City
	if err := h.DB.Find(&cities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudieron obtener las ciudades"})
		return
	}

	// 3. Serializar y guardar la lista en Redis con un TTL de 5 minutos.
	citiesJSON, err := json.Marshal(cities)
	if err == nil {
		h.Redis.Set(ctx, cacheKey, citiesJSON, 5*time.Minute)
	}

	c.Header("X-Cache", "MISS")
	c.JSON(http.StatusOK, cities)
}

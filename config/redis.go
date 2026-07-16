package config

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// InitRedis establece la conexión con el servidor Redis.
// Utiliza variables de entorno para configurar el host, puerto, contraseña y base de datos.
func InitRedis() (*redis.Client, error) {
	host := getEnv("REDIS_HOST", "localhost")
	port := getEnv("REDIS_PORT", "6379")
	password := getEnv("REDIS_PASSWORD", "")
	dbStr := getEnv("REDIS_DB", "0")

	// Convertimos el string del número de base de datos a entero
	dbNum, err := strconv.Atoi(dbStr)
	if err != nil {
		dbNum = 0
	}

	// Creamos la instancia del cliente Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       dbNum,
	})

	// Hacemos un PING al servidor de Redis para asegurarnos de que la conexión fue exitosa.
	// Usamos un contexto con timeout de 5 segundos para evitar bloqueos prolongados si el servidor está caído.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("error de conexión con Redis en %s:%s: %w", host, port, err)
	}

	return rdb, nil
}

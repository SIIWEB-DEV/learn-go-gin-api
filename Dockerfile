# ==========================================
# ETAPA 1: CONSTRUCCIÓN (BUILDER)
# ==========================================
# Usamos la imagen oficial de Go basada en Alpine por su ligereza.
FROM golang:1.26-alpine AS builder

# Instalamos git y certificados SSL necesarios para descargar dependencias.
RUN apk update && apk add --no-cache git ca-certificates

# Definimos el directorio de trabajo dentro del contenedor.
WORKDIR /app

# Copiamos primero los archivos de dependencias para aprovechar la caché de Docker.
COPY go.mod go.sum ./
RUN go mod download

# Copiamos todo el código fuente del proyecto al contenedor.
COPY . .

# Compilamos el binario de Go.
# - CGO_ENABLED=0 desactiva CGO para obtener un binario completamente estático que corra en Alpine.
# - GOOS=linux compila el binario para arquitectura Linux.
# - ldflags="-w -s" elimina la información de depuración para reducir al máximo el tamaño del binario.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main .

# ==========================================
# ETAPA 2: IMAGEN FINAL DE EJECUCIÓN
# ==========================================
# Usamos una imagen Alpine limpia y pequeña para el entorno de producción.
FROM alpine:latest

# Añadimos certificados CA por si la app necesita hacer peticiones HTTPS externas, y tzdata para zonas horarias.
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copiamos únicamente el binario compilado de la etapa anterior.
# De este modo, la imagen final no pesa cientos de megabytes (no contiene el compilador de Go ni dependencias de compilación).
COPY --from=builder /app/main .

# Informamos a Docker que el contenedor escuchará en el puerto 8080.
EXPOSE 8080

# Definimos el comando inicial al correr el contenedor.
CMD ["./main"]

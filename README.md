# API REST de Usuarios y Ciudades con Go, Gin, PostgreSQL y Redis (Dockerizado) 🚀

Este es un proyecto educativo diseñado para enseñar cómo evolucionar una API básica hacia una arquitectura moderna y escalable. En esta versión aprenderás a conectar tu aplicación de Go a una base de datos relacional **PostgreSQL**, implementar una capa de almacenamiento en caché de alto rendimiento usando **Redis**, y orquestar todo utilizando **Docker** y **Docker Compose**.

---

## 🛠️ Tecnologías Incorporadas

- **Docker**: Plataforma que permite empaquetar una aplicación con todas sus dependencias en una "caja" (contenedor). Esto garantiza que la aplicación funcione exactamente igual en cualquier máquina (desarrollo, testing, producción) sin necesidad de instalar Go, Postgres o Redis directamente en tu sistema.
- **Docker Compose**: Herramienta de Docker para definir y correr aplicaciones multi-contenedor. Permite configurar y levantar la API de Go, la base de datos Postgres y el caché Redis juntos con un solo comando.
- **PostgreSQL**: Una base de datos relacional robusta, potente y de nivel de producción que reemplaza a la base de datos SQLite embebida de la versión anterior.
- **Redis (REmote DIctionary Server)**: Motor de base de datos en memoria sumamente rápido. Se utiliza aquí como una capa de **caché** para almacenar la información de las ciudades que se consultan frecuentemente, reduciendo la carga sobre PostgreSQL y mejorando los tiempos de respuesta.
- **Patrón Cache-Aside (Caché Lateral)**: Estrategia de caché utilizada para el modelo de ciudades:
  1. El cliente pide una ciudad por ID.
  2. La aplicación verifica si está en Redis (**Cache Hit**). Si está, la devuelve de inmediato en milisegundos.
  3. Si no está en Redis (**Cache Miss**), la aplicación consulta PostgreSQL, guarda el resultado en Redis para futuras peticiones con un tiempo de expiración (TTL), y la retorna.
  4. Cuando se crea una nueva ciudad, se invalida el caché del listado general para mantener la coherencia de datos.

---

## 📂 Estructura Actualizada del Proyecto

```text
learn-go-gin-api/
├── config/            # Configuraciones globales y conexiones
│   ├── db.go          # Configuración y conexión de PostgreSQL con GORM
│   └── redis.go       # Configuración y conexión de Redis
├── models/            # Entidades y tablas de la Base de Datos
│   ├── user.go        # Esquema de la tabla de usuarios
│   └── city.go        # Esquema de la tabla de ciudades (NUEVO)
├── dtos/              # Data Transfer Objects (Validación de entrada)
│   ├── user_dto.go    # Validaciones obligatorias de usuario
│   └── city_dto.go    # Validaciones obligatorias de ciudad (NUEVO)
├── handlers/          # Controladores (Lógica de negocio y rutas)
│   ├── user_handler.go# Lógica de usuarios
│   └── city_handler.go# Lógica de ciudades con lectura/escritura en caché Redis (NUEVO)
├── routes/            # Registro de enrutamiento
│   └── routes.go      # Endpoints HTTP (/users y /ciudades)
├── utils/             # Funciones utilitarias
│   └── bcrypt.go      # Encriptación de contraseñas
├── Dockerfile         # Receta para construir la imagen del contenedor de la API (NUEVO)
├── docker-compose.yml # Orquestación de contenedores (API, Postgres, Redis) (NUEVO)
├── main.go            # Inicializa Postgres, Redis, Gin y levanta la API
└── README.md          # Documentación del proyecto
```

---

## 🚀 Cómo Ejecutar el Proyecto con Docker Compose

La gran ventaja de usar Docker es que **no necesitas tener instalado Go, PostgreSQL ni Redis en tu computadora local**. Docker se encarga de todo.

### Requisitos Previos:
- Tener instalado **Docker** y **Docker Desktop** (que incluye Docker Compose). Puedes descargarlo desde [Docker Official Site](https://www.docker.com/products/docker-desktop/).

### Pasos para iniciar:

1. **Construir y levantar los contenedores:**
   Abre una terminal en la raíz del proyecto y ejecuta:
   ```bash
   docker compose up --build
   ```
   *Este comando descargará las imágenes oficiales de PostgreSQL y Redis, compilará la aplicación Go usando el `Dockerfile` en una imagen ligera, y creará una red interna para que se comuniquen entre sí.*

2. **Verificar que todo esté corriendo:**
   Una vez que termine la construcción, verás mensajes en consola de Postgres, Redis y finalmente el log de Gin indicando:
   `[GIN-debug] Listening and serving HTTP on :8080`

3. **Apagar los servicios:**
   Para detener los contenedores sin perder tus datos persistentes, pulsa `Ctrl + C` en la terminal o corre:
   ```bash
   docker compose down
   ```

---

## 🧪 Cómo Probar la API y Verificar la Caché de Redis

Puedes realizar peticiones utilizando herramientas como Postman o mediante comandos `curl` en otra terminal.

### 1. Crear una Ciudad (POST)
Crea una nueva ciudad en la base de datos. Esto también borrará la caché de la lista de ciudades para evitar datos obsoletos.

```bash
curl -X POST http://localhost:8080/ciudades \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Bogota",
    "country": "Colombia"
  }'
```

*Respuesta esperada (HTTP 201 Created):*
```json
{
  "id": 1,
  "name": "Bogota",
  "country": "Colombia"
}
```

---

### 2. Obtener una Ciudad por ID con Caché (GET)
Aquí es donde podemos probar el funcionamiento del caché Redis.

#### Petición:
```bash
curl -i http://localhost:8080/ciudades/1
```

*Analiza las cabeceras de respuesta:*
- **Primera vez (Cache Miss - Fallo de Caché):**
  La API tiene que ir a buscar la ciudad a PostgreSQL. Responderá con HTTP 200 y verás la cabecera personalizada:
  `X-Cache: MISS`
- **Segunda vez (Cache Hit - Acierto de Caché):**
  Si repites la petición inmediatamente después, la API tomará los datos directamente desde Redis en memoria. Responderá instantáneamente con la cabecera:
  `X-Cache: HIT`

---

### 3. Listar Todas las Ciudades con Caché (GET)
Este endpoint también guarda temporalmente la lista completa en la clave de Redis `cities:all` durante 5 minutos para evitar consultas masivas a PostgreSQL.

```bash
curl -i http://localhost:8080/ciudades
```

---

### 4. Crear y Listar Usuarios (POST/GET)
Los endpoints originales de usuarios ahora interactúan de manera transparente con PostgreSQL.

**Crear Usuario:**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "docker_user",
    "email": "docker@example.com",
    "password": "miPasswordSegura",
    "age": 30
  }'
```

**Listar Usuarios:**
```bash
curl http://localhost:8080/users
```

---

## 🔍 Inspeccionar los Datos en Redis (Opcional)

Si deseas verificar físicamente qué datos se están guardando en Redis mientras pruebas la API, puedes entrar a la línea de comandos de Redis que corre dentro de su respectivo contenedor:

1. Ejecuta:
   ```bash
   docker compose exec cache redis-cli
   ```
2. Dentro del cli de Redis, busca todas las llaves almacenadas ejecutando:
   ```text
   KEYS *
   ```
   *Deberías ver llaves como `"city:1"` o `"cities:all"`.*
3. Obtén el valor de una de las llaves (los guardamos como strings JSON):
   ```text
   GET city:1
   ```
4. Sal del cli escribiendo `exit`.

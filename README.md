# API REST de Usuarios con Go, Gin y SQLite 🚀

Este es un proyecto educativo diseñado para principiantes en Go (Golang). En esta guía aprenderás a configurar, ejecutar y probar una API REST básica utilizando el framework **Gin** y la base de datos **SQLite** a través del ORM **GORM**.

## 🛠️ Tecnologías Utilizadas

- **Go (Golang)**: El lenguaje de programación principal.
- **Gin Web Framework**: Un framework HTTP rápido y minimalista para Go.
- **GORM**: Un ORM (Object-Relational Mapping) fantástico para Go que facilita interactuar con bases de datos como si fuesen objetos nativos.
- **SQLite**: Una base de datos ligera que no requiere instalación de servidor, ya que guarda todos los datos en un archivo local (`users.db`).
- **Bcrypt**: Librería de encriptación utilizada para proteger las contraseñas de los usuarios mediante hashing.

---

## 📋 Requisitos Previos

Asegúrate de tener instalado **Go** en tu máquina. Puedes verificarlo abriendo una terminal y ejecutando:
```bash
go version
```
Si no lo tienes instalado, puedes descargarlo desde el [sitio oficial de Go](https://go.dev/dl/).

---

## 🚀 Cómo Ejecutar el Proyecto

Sigue estos sencillos pasos en tu terminal:

1. **Descargar e instalar dependencias:**
   Ejecuta el siguiente comando para asegurarte de tener todos los paquetes necesarios descargados localmente:
   ```bash
   go mod tidy
   ```

2. **Iniciar el servidor:**
   Ejecuta el archivo principal `main.go`:
   ```bash
   go run main.go
   ```
   *Verás unos logs en la consola que indican que SQLite se inicializó con éxito y que el servidor está escuchando en el puerto `8080` (ej: `[GIN-debug] Listening and serving HTTP on :8080`).*

---

## 🧪 Cómo Probar la API

Puedes probar los endpoints de la API utilizando herramientas como **Postman**, **Insomnia**, o directamente desde tu terminal usando `curl`.

### 1. Crear un Usuario (POST)

Envía una petición `POST` al endpoint `/users` con un cuerpo en formato JSON que contenga los 4 atributos requeridos:
- `username`: Nombre de usuario (mínimo 3 caracteres).
- `email`: Correo electrónico (debe tener formato de email válido).
- `password`: Contraseña (mínimo 6 caracteres).
- `age`: Edad (entero mayor o igual a 0).

#### Comando `curl` para probar:
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "juan_perez",
    "email": "juan@example.com",
    "password": "miSuperPasswordSegura123",
    "age": 25
  }'
```

#### Respuesta esperada (HTTP 201 Created):
```json
{
  "id": 1,
  "username": "juan_perez",
  "email": "juan@example.com",
  "age": 25
}
```
> [!NOTE]
> Nota que la contraseña **no** se devuelve en la respuesta JSON (gracias a la etiqueta `json:"-"` en nuestro código). Esto protege la información sensible del usuario. En la base de datos se guarda encriptada de forma segura usando **bcrypt**.

---

### 2. Listar Usuarios (GET)

Para comprobar que los usuarios realmente se han guardado en la base de datos SQLite, puedes realizar una petición `GET` a `/users`.

#### Comando `curl` para probar:
```bash
curl http://localhost:8080/users
```

#### Respuesta esperada (HTTP 200 OK):
```json
[
  {
    "id": 1,
    "username": "juan_perez",
    "email": "juan@example.com",
    "age": 25
  }
]
```

---

## 📂 Estructura del Proyecto (Arquitectura Profesional por Capas)

Esta API está organizada siguiendo un patrón de diseño por capas que desacopla las responsabilidades del software. A continuación, se detalla la estructura y el propósito de cada directorio:

```text
learn-go-gin-api/
├── config/            # Configuraciones globales y conexiones (Base de Datos, etc.)
│   └── db.go          # Configuración y conexión de SQLite con GORM
├── models/            # Definición de tablas y entidades de la Base de Datos
│   └── user.go        # Esquema del usuario en GORM
├── dtos/              # Data Transfer Objects (Estructuras de validación de entrada)
│   └── user_dto.go    # Validaciones obligatorias de registro de usuario
├── handlers/          # Controladores (Reciben peticiones HTTP, validan y llaman a la DB)
│   └── user_handler.go# Manejadores CreateUser y GetUsers con Inyección de Dependencias
├── routes/            # Configuración de Endpoints y enrutamiento
│   └── routes.go      # Registro de endpoints HTTP vinculados a los Handlers
├── utils/             # Utilidades y funciones auxiliares reutilizables
│   └── bcrypt.go      # Hashing y validación de contraseñas de seguridad
├── main.go            # Bootstrapping (Punto de entrada que conecta todo y enciende el servidor)
└── go.mod             # Declaración de dependencias del módulo Go
```

### Explicación de los Componentes Clave:

1. **Inyección de Dependencias (Handlers)**:
   En un entorno profesional, evitamos el uso de variables globales para la base de datos ya que dificultan las pruebas unitarias. Por ello, los manejadores en `handlers/user_handler.go` se agrupan en una estructura:
   ```go
   type UserHandler struct {
       DB *gorm.DB
   }
   ```
   Esto nos permite "inyectar" la base de datos al inicializar la aplicación.

2. **Data Transfer Objects (`dtos`)**:
   Separamos el modelo de datos de la base de datos (`models.User`) de la estructura que recibe los datos del cliente (`dtos.CreateUserDTO`). Esto evita que un atacante intente inyectar valores no autorizados (como un campo `ID` autogenerado o privilegios de administrador).

3. **Capa de Rutas (`routes`)**:
   El archivo `routes.go` centraliza la asignación de rutas. Esto permite tener un `main.go` limpio y facilita añadir middleware de seguridad o autenticación en el futuro a grupos enteros de rutas.

4. **Encriptación Segura (`utils`)**:
   El paquete `utils` encapsula la lógica compleja de `bcrypt`. De esta forma, si el día de mañana se cambia el algoritmo de encriptación (por ejemplo, a Argon2), solo deberás modificar este archivo.


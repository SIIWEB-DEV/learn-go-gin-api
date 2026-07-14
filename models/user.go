package models

// User representa la tabla de usuarios en nuestra base de datos SQLite.
// Esta estructura es utilizada por GORM para crear y mapear la tabla.
type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique;not null" json:"username"`
	Email    string `gorm:"unique;not null" json:"email"`
	// Usamos `json:"-"` para asegurarnos de que la contraseña encriptada
	// NUNCA se serialice ni se envíe en las respuestas JSON de la API.
	Password string `gorm:"not null" json:"-"`
	Age      int    `gorm:"not null" json:"age"`
}

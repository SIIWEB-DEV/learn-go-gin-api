package models

// City representa la tabla de ciudades en la base de datos PostgreSQL.
// Esta estructura es utilizada por GORM para crear y mapear la tabla.
type City struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Name    string `gorm:"unique;not null;index" json:"name"` // Nombre único para evitar duplicidad de ciudades y con índice para búsquedas rápidas.
	Country string `gorm:"not null" json:"country"`           // País al que pertenece la ciudad.
}

package dtos

// CreateCityDTO define los datos requeridos y sus validaciones para
// registrar una nueva ciudad en la API de manera segura.
type CreateCityDTO struct {
	Name    string `json:"name" binding:"required,min=2"`    // El nombre de la ciudad es requerido y debe tener al menos 2 caracteres.
	Country string `json:"country" binding:"required,min=2"` // El país es requerido y debe tener al menos 2 caracteres.
}

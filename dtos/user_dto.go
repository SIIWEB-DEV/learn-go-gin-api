package dtos

// CreateUserDTO define los datos requeridos y sus validaciones para
// registrar un nuevo usuario en la API.
type CreateUserDTO struct {
	Username string `json:"username" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Age      int    `json:"age" binding:"required,gte=0"`
}

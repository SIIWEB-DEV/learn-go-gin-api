package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword encripta la contraseña de texto plano utilizando el algoritmo bcrypt.
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// CheckPasswordHash compara una contraseña en texto plano con un hash existente
// para verificar si coinciden (útil para sistemas de inicio de sesión).
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

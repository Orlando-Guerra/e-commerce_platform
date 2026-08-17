// Package seguridad implementa los puertos puertos.HasheadorContrasenas y
// puertos.GeneradorTokens: los detalles concretos de cómo se protegen las
// contraseñas (bcrypt) y cómo se emiten y validan los tokens de sesión
// (JWT), que el dominio y los casos de uso no necesitan conocer.
package seguridad

import (
	"golang.org/x/crypto/bcrypt"

	"ecommerce/backend/internal/dominio/puertos"
)

// Bcrypt implementa puertos.HasheadorContrasenas con el algoritmo bcrypt.
//
// Por qué bcrypt y no, por ejemplo, SHA-256: un hash "rápido" como SHA-256
// está pensado para verificar integridad de archivos, no para proteger
// contraseñas — es tan rápido que un atacante con la base de datos robada
// puede probar miles de millones de contraseñas por segundo contra los
// hashes robados. bcrypt está diseñado a propósito para ser LENTO (tiene
// un "costo" configurable) y así, aunque los hashes se filtren, probar
// contraseñas contra ellos sea prohibitivamente caro. Además, bcrypt
// genera una "sal" (salt) aleatoria distinta para cada contraseña, así que
// dos usuarios con la misma contraseña nunca tienen el mismo hash
// guardado — eso evita que un atacante use tablas precalculadas (rainbow
// tables) para revertir los hashes.
type Bcrypt struct{}

func (Bcrypt) Hashear(contrasenaPlana string) (string, error) {
	// bcrypt.DefaultCost (10) es el equilibrio estándar entre seguridad y
	// tiempo de cómputo aceptable en un servidor real (decenas de
	// milisegundos por hash).
	hash, err := bcrypt.GenerateFromPassword([]byte(contrasenaPlana), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (Bcrypt) Verificar(hash, contrasenaPlana string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(contrasenaPlana))
	return err == nil
}

var _ puertos.HasheadorContrasenas = Bcrypt{}

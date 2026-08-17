package handlers

import (
	"net/http"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/aplicacion"
)

// AuthHandler agrupa los endpoints de registro e inicio de sesión.
type AuthHandler struct {
	Registrar     aplicacion.RegistrarUsuario
	IniciarSesion aplicacion.IniciarSesion
}

// Registro atiende POST /api/auth/registro.
func (h AuthHandler) Registro(w http.ResponseWriter, r *http.Request) {
	var peticion dto.RegistroRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	usuario, err := h.Registrar.Ejecutar(r.Context(), aplicacion.RegistrarUsuarioEntrada{
		Nombre:          peticion.Nombre,
		Email:           peticion.Email,
		ContrasenaPlana: peticion.Contrasena,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusCreated, dto.DesdeUsuario(*usuario))
}

// Login atiende POST /api/auth/login.
func (h AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var peticion dto.LoginRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	salida, err := h.IniciarSesion.Ejecutar(r.Context(), aplicacion.IniciarSesionEntrada{
		Email:           peticion.Email,
		ContrasenaPlana: peticion.Contrasena,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.LoginResponse{
		Token:   salida.Token,
		Usuario: dto.DesdeUsuario(salida.Usuario),
	})
}

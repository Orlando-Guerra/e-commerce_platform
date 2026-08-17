package dto

import "ecommerce/backend/internal/dominio/entidades"

type RegistroRequest struct {
	Nombre     string `json:"nombre"`
	Email      string `json:"email"`
	Contrasena string `json:"contrasena"`
}

type LoginRequest struct {
	Email      string `json:"email"`
	Contrasena string `json:"contrasena"`
}

type LoginResponse struct {
	Token   string          `json:"token"`
	Usuario UsuarioResponse `json:"usuario"`
}

type UsuarioResponse struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
	Rol    string `json:"rol"`
}

func DesdeUsuario(u entidades.Usuario) UsuarioResponse {
	return UsuarioResponse{
		ID:     string(u.ID),
		Nombre: u.Nombre,
		Email:  u.Email,
		Rol:    string(u.Rol),
	}
}

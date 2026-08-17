package entidades_test

import (
	"errors"
	"testing"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

func TestNuevoUsuario_Valido(t *testing.T) {
	u, err := entidades.NuevoUsuario("Ana", "ana@example.com", "hash-bcrypt-falso")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID == "" {
		t.Fatal("se esperaba un ID generado")
	}
	if u.Rol != entidades.RolCliente {
		t.Fatalf("un usuario nuevo debe nacer con rol 'cliente', tiene %q", u.Rol)
	}
	if u.ContrasenaHash != "hash-bcrypt-falso" {
		t.Fatal("el hash de contraseña no se guardó tal cual")
	}
}

func TestNuevoUsuario_EmailInvalidoRechazado(t *testing.T) {
	casos := []string{"", "no-es-un-email", "@sin-usuario.com", "sin-arroba.com"}
	for _, email := range casos {
		_, err := entidades.NuevoUsuario("Ana", email, "hash")
		if !errors.Is(err, dominio.ErrDatoInvalido) {
			t.Errorf("email %q: esperaba ErrDatoInvalido, obtuve: %v", email, err)
		}
	}
}

func TestNuevoUsuario_NombreVacioRechazado(t *testing.T) {
	_, err := entidades.NuevoUsuario("   ", "ana@example.com", "hash")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestNuevoUsuario_HashVacioRechazado(t *testing.T) {
	_, err := entidades.NuevoUsuario("Ana", "ana@example.com", "")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestUsuario_EsAdministrador(t *testing.T) {
	cliente := entidades.Usuario{Rol: entidades.RolCliente}
	admin := entidades.Usuario{Rol: entidades.RolAdministrador}

	if cliente.EsAdministrador() {
		t.Fatal("un cliente no debería ser administrador")
	}
	if !admin.EsAdministrador() {
		t.Fatal("un administrador debería serlo")
	}
}

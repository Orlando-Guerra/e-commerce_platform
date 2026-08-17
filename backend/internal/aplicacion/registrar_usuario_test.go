package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
)

func TestRegistrarUsuario_Exito(t *testing.T) {
	caso := aplicacion.RegistrarUsuario{
		Usuarios:  nuevoRepoUsuariosFalso(),
		Hasheador: hasheadorFalso{},
	}

	usuario, err := caso.Ejecutar(context.Background(), aplicacion.RegistrarUsuarioEntrada{
		Nombre: "Ana", Email: "ana@example.com", ContrasenaPlana: "claveSegura123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if usuario.Email != "ana@example.com" {
		t.Fatalf("email no asignado correctamente: %+v", usuario)
	}
	// La contraseña en texto plano NUNCA debe terminar guardada tal cual.
	if usuario.ContrasenaHash == "claveSegura123" {
		t.Fatal("la contraseña se guardó en texto plano, debía estar hasheada")
	}
}

func TestRegistrarUsuario_ContrasenaCortaRechazada(t *testing.T) {
	caso := aplicacion.RegistrarUsuario{
		Usuarios:  nuevoRepoUsuariosFalso(),
		Hasheador: hasheadorFalso{},
	}

	_, err := caso.Ejecutar(context.Background(), aplicacion.RegistrarUsuarioEntrada{
		Nombre: "Ana", Email: "ana@example.com", ContrasenaPlana: "corta",
	})
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestRegistrarUsuario_EmailDuplicadoRechazado(t *testing.T) {
	repo := nuevoRepoUsuariosFalso()
	caso := aplicacion.RegistrarUsuario{Usuarios: repo, Hasheador: hasheadorFalso{}}
	ctx := context.Background()

	_, err := caso.Ejecutar(ctx, aplicacion.RegistrarUsuarioEntrada{
		Nombre: "Ana", Email: "ana@example.com", ContrasenaPlana: "claveSegura123",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = caso.Ejecutar(ctx, aplicacion.RegistrarUsuarioEntrada{
		Nombre: "Otra Ana", Email: "ana@example.com", ContrasenaPlana: "otraClaveSegura",
	})
	if !errors.Is(err, dominio.ErrEmailYaRegistrado) {
		t.Fatalf("esperaba ErrEmailYaRegistrado, obtuve: %v", err)
	}
}

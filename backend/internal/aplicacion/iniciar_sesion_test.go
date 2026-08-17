package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

func prepararUsuarioDePrueba(t *testing.T, repo *repoUsuariosFalso, email, contrasena string) {
	t.Helper()
	hash, _ := hasheadorFalso{}.Hashear(contrasena)
	usuario, err := entidades.NuevoUsuario("Usuario de Prueba", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Guardar(context.Background(), usuario); err != nil {
		t.Fatal(err)
	}
}

func TestIniciarSesion_Exito(t *testing.T) {
	repo := nuevoRepoUsuariosFalso()
	prepararUsuarioDePrueba(t, repo, "ana@example.com", "claveSegura123")

	caso := aplicacion.IniciarSesion{Usuarios: repo, Hasheador: hasheadorFalso{}, Tokens: generadorTokensFalso{}}
	salida, err := caso.Ejecutar(context.Background(), aplicacion.IniciarSesionEntrada{
		Email: "ana@example.com", ContrasenaPlana: "claveSegura123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if salida.Token == "" {
		t.Fatal("se esperaba un token no vacío")
	}
	if salida.Usuario.Email != "ana@example.com" {
		t.Fatalf("usuario incorrecto en la salida: %+v", salida.Usuario)
	}
}

// TestIniciarSesion_MismoErrorParaEmailInexistenteYContrasenaIncorrecta
// comprueba la regla de seguridad documentada en iniciar_sesion.go: los
// dos casos de fallo deben ser INDISTINGUIBLES desde afuera, para no
// ayudar a un atacante a averiguar qué emails están registrados.
func TestIniciarSesion_MismoErrorParaEmailInexistenteYContrasenaIncorrecta(t *testing.T) {
	repo := nuevoRepoUsuariosFalso()
	prepararUsuarioDePrueba(t, repo, "ana@example.com", "claveSegura123")
	caso := aplicacion.IniciarSesion{Usuarios: repo, Hasheador: hasheadorFalso{}, Tokens: generadorTokensFalso{}}
	ctx := context.Background()

	_, errEmailInexistente := caso.Ejecutar(ctx, aplicacion.IniciarSesionEntrada{
		Email: "no-existe@example.com", ContrasenaPlana: "cualquiera123",
	})
	_, errContrasenaIncorrecta := caso.Ejecutar(ctx, aplicacion.IniciarSesionEntrada{
		Email: "ana@example.com", ContrasenaPlana: "clave-equivocada",
	})

	if !errors.Is(errEmailInexistente, dominio.ErrCredencialesInvalidas) {
		t.Fatalf("email inexistente: esperaba ErrCredencialesInvalidas, obtuve: %v", errEmailInexistente)
	}
	if !errors.Is(errContrasenaIncorrecta, dominio.ErrCredencialesInvalidas) {
		t.Fatalf("contraseña incorrecta: esperaba ErrCredencialesInvalidas, obtuve: %v", errContrasenaIncorrecta)
	}
	if errEmailInexistente.Error() != errContrasenaIncorrecta.Error() {
		t.Fatalf("los dos mensajes deberían ser idénticos, obtuve %q vs %q",
			errEmailInexistente.Error(), errContrasenaIncorrecta.Error())
	}
}

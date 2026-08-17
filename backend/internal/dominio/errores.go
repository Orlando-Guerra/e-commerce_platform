// Package dominio contiene los errores de negocio compartidos por todo el
// núcleo de la aplicación (entidades y puertos).
//
// Se definen como variables de error "centinela" (sentinel errors) para
// poder compararlas con errors.Is desde cualquier capa, incluso después de
// que el error haya sido envuelto varias veces. Por ejemplo, un repositorio
// de Postgres puede envolver ErrNoEncontrado con más contexto
// ("producto abc123: %w", dominio.ErrNoEncontrado), y el código que llama
// puede seguir preguntando errors.Is(err, dominio.ErrNoEncontrado) sin
// que le importe ese contexto adicional.
package dominio

import "errors"

var (
	// ErrNoEncontrado indica que el recurso solicitado no existe. Los
	// repositorios lo devuelven (envuelto con el ID buscado) cuando una
	// búsqueda por ID no encuentra nada.
	ErrNoEncontrado = errors.New("recurso no encontrado")

	// ErrStockInsuficiente indica que se intentó reservar o vender más
	// unidades de una variante de las que hay disponibles.
	ErrStockInsuficiente = errors.New("stock insuficiente")

	// ErrCarritoVacio indica que se intentó iniciar un checkout con un
	// carrito sin líneas.
	ErrCarritoVacio = errors.New("el carrito está vacío")

	// ErrCantidadInvalida indica que se intentó usar una cantidad de
	// producto menor o igual a cero.
	ErrCantidadInvalida = errors.New("la cantidad debe ser mayor que cero")

	// ErrTransicionInvalida indica que se intentó mover un pedido a un
	// estado al que no puede llegar desde su estado actual. Ver
	// entidades.ErrorTransicionEstado para la versión con detalle de
	// origen/destino que envuelve este error.
	ErrTransicionInvalida = errors.New("transición de estado de pedido inválida")

	// ErrCredencialesInvalidas indica un email o contraseña incorrectos al
	// iniciar sesión. Deliberadamente no dice cuál de los dos falló, para
	// no ayudar a un atacante a averiguar qué emails están registrados.
	ErrCredencialesInvalidas = errors.New("credenciales inválidas")

	// ErrEmailYaRegistrado indica que ya existe un usuario con ese email.
	ErrEmailYaRegistrado = errors.New("el email ya está registrado")

	// ErrDatoInvalido indica que un campo obligatorio de una entidad no
	// cumple sus reglas mínimas (vacío cuando no debería, negativo cuando
	// debe ser positivo, etc.), detectado en el constructor de la entidad.
	ErrDatoInvalido = errors.New("dato inválido")

	// ErrRecursoEnUso indica que no se puede eliminar un recurso porque
	// otro recurso todavía depende de él (ej. una categoría que todavía
	// tiene productos asignados).
	ErrRecursoEnUso = errors.New("el recurso está en uso y no se puede eliminar")

	// ErrFirmaWebhookInvalida indica que un payload de webhook no venía
	// firmado correctamente por la pasarela de pago — ver docs/PAGOS.md,
	// regla 3. Nunca se procesa el contenido de un webhook con este error.
	ErrFirmaWebhookInvalida = errors.New("firma de webhook inválida")
)

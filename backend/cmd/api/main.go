// Comando api arranca el servidor HTTP de la tienda. Aquí es donde se
// "cablea" todo: se crean las implementaciones concretas de cada puerto
// (Postgres, bcrypt, JWT) y se inyectan en los casos de uso, que a su vez
// se inyectan en los handlers HTTP. Es el único lugar del proyecto que
// conoce TODAS las capas a la vez — el dominio y la aplicación nunca ven
// este archivo.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/api/composicion"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/infraestructura/config"
	"ecommerce/backend/internal/infraestructura/postgres"
	"ecommerce/backend/internal/infraestructura/reloj"
	"ecommerce/backend/internal/infraestructura/seguridad"
)

// duracionToken es cuánto tiempo sigue siendo válido un token de sesión
// después de emitido. Pasado ese tiempo, el usuario tiene que volver a
// iniciar sesión.
const duracionToken = 24 * time.Hour

func main() {
	cfg, err := config.Cargar(".env")
	if err != nil {
		log.Fatalf("no se pudo cargar la configuración: %v", err)
	}

	ctx := context.Background()

	pool, err := postgres.NuevoPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}
	defer pool.Close()

	tokens := seguridad.NuevoJWT(cfg.JWTSecret, duracionToken)
	mux := composicion.ConstruirRouter(composicion.Dependencias{Pool: pool, Cfg: cfg, Tokens: tokens})

	iniciarJobLiberacionReservas(ctx, pool)

	// CORS es el único middleware global: cada ruta que necesita sesión
	// (carrito, checkout, /api/admin/) ya trae su propia Autenticacion
	// (y RequerirAdmin donde corresponda) envuelta individualmente en
	// composicion.ConstruirRouter.
	manejador := composicion.ConManejadorGlobal(mux, cfg.CORSAllowedOrigins)

	direccion := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("entorno=%s escuchando en %s", cfg.Entorno, direccion)

	if err := http.ListenAndServe(direccion, manejador); err != nil {
		log.Fatalf("el servidor se detuvo: %v", err)
	}
}

// intervaloLiberacionReservas es cada cuánto se revisa si hay pedidos
// pendientes con la reserva vencida. No hace falta que sea muy frecuente:
// las reservas duran 15 minutos (ver aplicacion/checkout.go), así que
// comprobarlo cada minuto es más que suficiente para liberar el stock casi
// tan pronto como vence, sin generar carga innecesaria sobre la base de
// datos.
const intervaloLiberacionReservas = 1 * time.Minute

// iniciarJobLiberacionReservas lanza una goroutine que corre
// LiberarReservasVencidas en segundo plano, para siempre, cada
// intervaloLiberacionReservas. Es un job deliberadamente simple: sin
// coordinación entre varias instancias del servidor (no hace falta con
// una sola instancia, que es el alcance de este proyecto) y sin apagado
// ordenado (graceful shutdown) — el proceso completo termina junto con
// el servidor HTTP, y eso es aceptable aquí: como cada pasada es
// idempotente (solo toca pedidos realmente vencidos), no pasa nada si el
// proceso se corta a mitad de una pasada — la siguiente, un minuto
// después, recoge cualquier pedido que haya quedado pendiente.
func iniciarJobLiberacionReservas(ctx context.Context, pool *pgxpool.Pool) {
	caso := aplicacion.LiberarReservasVencidas{
		Pedidos:    postgres.NuevoRepositorioPedidos(pool),
		Inventario: postgres.NuevoRepositorioInventario(pool),
		Reloj:      reloj.Real{},
	}

	go func() {
		ticker := time.NewTicker(intervaloLiberacionReservas)
		defer ticker.Stop()
		for range ticker.C {
			liberados, err := caso.Ejecutar(ctx)
			if err != nil {
				log.Printf("job de liberación de reservas: error: %v", err)
				continue
			}
			if liberados > 0 {
				log.Printf("job de liberación de reservas: %d pedido(s) liberado(s)", liberados)
			}
		}
	}()
}

package postgres

import "ecommerce/backend/internal/dominio/puertos"

// Estas líneas no hacen nada en tiempo de ejecución: son una comprobación
// en tiempo de COMPILACIÓN de que cada repositorio implementa de verdad el
// puerto que dice implementar. Si alguien cambia la firma de un método del
// puerto (en dominio/puertos) y se olvida de actualizar el adaptador aquí,
// el proyecto deja de compilar exactamente en esta línea, señalando el
// adaptador desincronizado — en vez de fallar en tiempo de ejecución con
// un error de "no implementa la interfaz" mucho más difícil de rastrear.
var (
	_ puertos.RepositorioProductos      = (*RepositorioProductos)(nil)
	_ puertos.RepositorioCategorias     = (*RepositorioCategorias)(nil)
	_ puertos.RepositorioCarritos       = (*RepositorioCarritos)(nil)
	_ puertos.RepositorioPedidos        = (*RepositorioPedidos)(nil)
	_ puertos.RepositorioUsuarios       = (*RepositorioUsuarios)(nil)
	_ puertos.RepositorioInventario     = (*RepositorioInventario)(nil)
	_ puertos.RepositorioPagos          = (*RepositorioPagos)(nil)
	_ puertos.RepositorioEventosWebhook = (*RepositorioEventosWebhook)(nil)
)

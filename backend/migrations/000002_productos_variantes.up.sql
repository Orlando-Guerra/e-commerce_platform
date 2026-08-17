CREATE TABLE productos (
    id             UUID PRIMARY KEY,
    categoria_id   UUID NOT NULL REFERENCES categorias (id),
    nombre         TEXT NOT NULL,
    descripcion    TEXT NOT NULL DEFAULT '',
    creado_en      TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Sin ON DELETE CASCADE: borrar una categoría que todavía tiene productos
-- debe fallar (RESTRICT, el comportamiento por defecto de Postgres), para
-- obligar a reasignar o borrar esos productos primero.
CREATE INDEX idx_productos_categoria ON productos (categoria_id);

CREATE TABLE variantes (
    id              UUID PRIMARY KEY,
    producto_id     UUID NOT NULL REFERENCES productos (id) ON DELETE CASCADE,
    sku             TEXT NOT NULL,
    talla           TEXT NOT NULL DEFAULT '',
    color           TEXT NOT NULL DEFAULT '',
    precio_centavos BIGINT NOT NULL,

    CONSTRAINT variantes_sku_unico UNIQUE (sku),
    CONSTRAINT variantes_precio_positivo CHECK (precio_centavos > 0)
);

CREATE INDEX idx_variantes_producto ON variantes (producto_id);

-- Contador de stock CACHEADO por variante, en dos "bolsas" (ver
-- entidades.TipoMovimientoInventario en el dominio para la explicación
-- completa del porqué de dos bolsas en vez de una):
--
--   disponible: lo que se puede vender / reservar ahora mismo.
--   reservado:  lo apartado para pedidos pendientes de pago.
--
-- La fuente de verdad real es el historial en movimientos_inventario
-- (Fase 3, migración 000007); esta tabla es una cifra derivada que se
-- actualiza en la MISMA transacción que cada movimiento, y es la que se
-- bloquea con "SELECT ... FOR UPDATE" para resolver la concurrencia al
-- reservar stock (dos personas comprando la última unidad a la vez).
CREATE TABLE stock_variantes (
    variante_id UUID PRIMARY KEY REFERENCES variantes (id) ON DELETE CASCADE,
    disponible  INT NOT NULL DEFAULT 0,
    reservado   INT NOT NULL DEFAULT 0,

    CONSTRAINT stock_disponible_no_negativo CHECK (disponible >= 0),
    CONSTRAINT stock_reservado_no_negativo CHECK (reservado >= 0)
);

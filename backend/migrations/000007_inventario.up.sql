CREATE TABLE movimientos_inventario (
    id           UUID PRIMARY KEY,
    -- Sin FK a variantes(id) ni a pedidos(id) a propósito: este historial
    -- es INMUTABLE y debe sobrevivir aunque el producto se elimine del
    -- catálogo más adelante — es el mismo razonamiento que en
    -- lineas_pedido (migración 000005). El historial de por qué cambió el
    -- stock no debería poder borrarse ni bloquearse por un borrado en
    -- otra tabla.
    variante_id  UUID NOT NULL,
    tipo         TEXT NOT NULL,
    -- Variación de stock que produjo este movimiento. Su signo y a qué
    -- "bolsa" afecta (disponible/reservado) dependen del tipo — ver
    -- entidades.TipoMovimientoInventario en el dominio para la tabla
    -- completa.
    cantidad     INT NOT NULL,
    pedido_id    UUID,
    motivo       TEXT NOT NULL DEFAULT '',
    creado_en    TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT movimientos_tipo_valido CHECK (
        tipo IN ('entrada', 'ajuste', 'reserva', 'liberacion', 'salida_por_venta')
    ),
    CONSTRAINT movimientos_cantidad_no_cero CHECK (cantidad <> 0)
);

-- Para calcular "cuánto se ha movido esta variante" rápido, y para el
-- futuro histórico por variante en el panel de administración.
CREATE INDEX idx_movimientos_variante ON movimientos_inventario (variante_id);
CREATE INDEX idx_movimientos_pedido ON movimientos_inventario (pedido_id);

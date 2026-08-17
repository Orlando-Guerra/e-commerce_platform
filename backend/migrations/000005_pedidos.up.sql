CREATE TABLE pedidos (
    id                 UUID PRIMARY KEY,
    numero_pedido      TEXT NOT NULL,
    -- NULL para pedidos de invitado. Se consultan por numero_pedido +
    -- email_contacto (decisión de la Fase 0).
    usuario_id         UUID REFERENCES usuarios (id),
    email_contacto     TEXT NOT NULL,
    -- DireccionEnvio es un value object que siempre se lee/escribe
    -- completo junto con el pedido, nunca se consulta por sus campos
    -- internos (no hay "buscar pedidos por ciudad"). Guardarlo como JSONB
    -- en vez de 8 columnas sueltas (linea1, linea2, ciudad, ...) evita ese
    -- ruido en la tabla a cambio de no poder indexar campos individuales
    -- de la dirección — un cambio aceptable porque nunca los necesitamos
    -- por separado.
    direccion_envio    JSONB NOT NULL,
    estado             TEXT NOT NULL,
    total_centavos     BIGINT NOT NULL DEFAULT 0,
    -- Hasta cuándo sigue apartado el stock de este pedido mientras está
    -- "pendiente". NULL en cualquier otro estado (ver
    -- entidades.Pedido.CambiarEstado en el dominio).
    reserva_expira_en  TIMESTAMPTZ,
    creado_en          TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en     TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT pedidos_numero_unico UNIQUE (numero_pedido),
    CONSTRAINT pedidos_estado_valido CHECK (
        estado IN ('pendiente', 'pagado', 'preparando', 'enviado', 'entregado', 'cancelado', 'reembolsado')
    )
);

CREATE INDEX idx_pedidos_usuario ON pedidos (usuario_id);
CREATE INDEX idx_pedidos_email_contacto ON pedidos (email_contacto);
CREATE INDEX idx_pedidos_estado ON pedidos (estado);

-- Índice específico para la consulta del job de la Fase 6 ("dame los
-- pedidos pendientes cuya reserva ya venció"): filtra por estado y compara
-- reserva_expira_en, así que un índice sobre ambas columnas juntas hace esa
-- consulta rápida incluso con muchos pedidos.
CREATE INDEX idx_pedidos_pendientes_vencidos ON pedidos (estado, reserva_expira_en);

CREATE TABLE lineas_pedido (
    pedido_id                UUID NOT NULL REFERENCES pedidos (id) ON DELETE CASCADE,
    -- Sin FK a variantes(id) a propósito: esta fila es una INSTANTÁNEA
    -- histórica (ver entidades.LineaPedido en el dominio). Si el producto
    -- o la variante se eliminan del catálogo más adelante, este pedido ya
    -- confirmado no debe verse afectado ni bloquear ese borrado.
    variante_id               UUID NOT NULL,
    nombre_producto           TEXT NOT NULL,
    descripcion_variante      TEXT NOT NULL DEFAULT '',
    sku                       TEXT NOT NULL,
    precio_unitario_centavos  BIGINT NOT NULL,
    cantidad                  INT NOT NULL,

    PRIMARY KEY (pedido_id, variante_id),
    CONSTRAINT lineas_pedido_cantidad_positiva CHECK (cantidad > 0)
);

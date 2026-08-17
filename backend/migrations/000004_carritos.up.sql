CREATE TABLE carritos (
    id             UUID PRIMARY KEY,
    -- NULL para un carrito de invitado (decisión de la Fase 0: checkout
    -- permite invitado o cuenta registrada).
    usuario_id     UUID REFERENCES usuarios (id),
    creado_en      TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_carritos_usuario ON carritos (usuario_id);

CREATE TABLE items_carrito (
    carrito_id  UUID NOT NULL REFERENCES carritos (id) ON DELETE CASCADE,
    variante_id UUID NOT NULL REFERENCES variantes (id),
    cantidad    INT NOT NULL,

    PRIMARY KEY (carrito_id, variante_id),
    CONSTRAINT items_carrito_cantidad_positiva CHECK (cantidad > 0)
);

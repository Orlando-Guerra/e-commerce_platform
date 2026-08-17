CREATE TABLE pagos (
    id                    UUID PRIMARY KEY,
    pedido_id             UUID NOT NULL REFERENCES pedidos (id),
    -- El ID del PaymentIntent de Stripe. Es lo que cruza el webhook que
    -- llega de Stripe (Fase 6) con este registro local.
    referencia_proveedor  TEXT NOT NULL,
    monto_centavos        BIGINT NOT NULL,
    estado                TEXT NOT NULL,
    creado_en             TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT pagos_referencia_unica UNIQUE (referencia_proveedor),
    CONSTRAINT pagos_estado_valido CHECK (estado IN ('pendiente', 'exitoso', 'fallido', 'reembolsado'))
);

CREATE INDEX idx_pagos_pedido ON pagos (pedido_id);

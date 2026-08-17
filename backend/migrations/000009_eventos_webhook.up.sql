-- Registro de idempotencia de webhooks (Fase 6): cada evento de Stripe
-- que se procesa deja una fila aquí. Si Stripe reenvía el mismo evento
-- (reintentos, entregas duplicadas), el ID ya existe y la fila no se
-- vuelve a insertar — eso es lo que evita procesar el mismo pago dos
-- veces. El id NO lo genera este proyecto: es el ID que Stripe le da al
-- evento, así que no hace falta (ni tendría sentido) que sea un UUID
-- nuestro.
CREATE TABLE eventos_webhook (
    id           TEXT PRIMARY KEY,
    tipo         TEXT NOT NULL,
    procesado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

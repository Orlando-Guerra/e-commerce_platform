CREATE TABLE usuarios (
    id              UUID PRIMARY KEY,
    nombre          TEXT NOT NULL,
    email           TEXT NOT NULL,
    contrasena_hash TEXT NOT NULL,
    rol             TEXT NOT NULL,
    creado_en       TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT usuarios_email_unico UNIQUE (email),
    CONSTRAINT usuarios_rol_valido CHECK (rol IN ('cliente', 'administrador'))
);

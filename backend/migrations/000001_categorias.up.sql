CREATE TABLE categorias (
    id          UUID PRIMARY KEY,
    nombre      TEXT NOT NULL,
    slug        TEXT NOT NULL,
    descripcion TEXT NOT NULL DEFAULT '',

    CONSTRAINT categorias_slug_unico UNIQUE (slug)
);

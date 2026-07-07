CREATE SCHEMA IF NOT EXISTS plantilla_vc;

CREATE TABLE IF NOT EXISTS plantilla_vc.plantilla (
    id INTEGER PRIMARY KEY,
    fecha_creacion TIMESTAMP NOT NULL,
    fecha_modificacion TIMESTAMP NOT NULL,
    nombre CHARACTER VARYING(255) NOT NULL,
    descripcion TEXT,
    activo BOOLEAN NOT NULL
);

CREATE TABLE IF NOT EXISTS plantilla_vc.campo (
    id INTEGER PRIMARY KEY,
    fecha_creacion TIMESTAMP NOT NULL,
    fecha_modificacion TIMESTAMP NOT NULL,
    activo BOOLEAN NOT NULL,
    tipo CHARACTER VARYING(100) NOT NULL,
    html TEXT,
    css TEXT
);

CREATE TABLE IF NOT EXISTS plantilla_vc.plantilla_version (
    id INTEGER PRIMARY KEY,
    fecha_creacion TIMESTAMP NOT NULL,
    fecha_modificacion TIMESTAMP NOT NULL,
    activo BOOLEAN NOT NULL,
    version INTEGER NOT NULL,
    estado INTEGER NOT NULL,
    plantilla_id INTEGER NOT NULL,
    CONSTRAINT fk_plantilla_version_plantilla
        FOREIGN KEY (plantilla_id)
        REFERENCES plantilla_vc.plantilla(id),
    CONSTRAINT uq_plantilla_version
        UNIQUE (plantilla_id, version),
    CONSTRAINT chk_plantilla_version_version
        CHECK (version > 0)
);

CREATE TABLE IF NOT EXISTS plantilla_vc.estructura (
    id INTEGER PRIMARY KEY,
    fecha_creacion TIMESTAMP NOT NULL,
    fecha_modificacion TIMESTAMP,
    activo BOOLEAN NOT NULL,
    estructura_padre INTEGER,
    orden INTEGER NOT NULL,
    plantilla_version_id INTEGER NOT NULL,
    campo_id INTEGER,
    CONSTRAINT fk_estructura_padre
        FOREIGN KEY (estructura_padre)
        REFERENCES plantilla_vc.estructura(id),
    CONSTRAINT fk_estructura_plantilla_version
        FOREIGN KEY (plantilla_version_id)
        REFERENCES plantilla_vc.plantilla_version(id),
    CONSTRAINT fk_estructura_campo
        FOREIGN KEY (campo_id)
        REFERENCES plantilla_vc.campo(id),
    CONSTRAINT chk_estructura_orden
        CHECK (orden >= 0)
);

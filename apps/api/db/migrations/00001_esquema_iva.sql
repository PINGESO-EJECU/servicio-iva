-- +goose Up

-- Copia de cada venta que llega desde Registro de venta (Grupo 9). Guardamos los montos ya
-- calculados para que el IVA de un mes no cambie si después cambia la regla de redondeo.
CREATE TABLE ventas_iva (
    venta_id         uuid PRIMARY KEY,
    fecha            timestamptz NOT NULL,
    periodo          text        NOT NULL CHECK (periodo ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    total            bigint      NOT NULL CHECK (total > 0),
    neto             bigint      NOT NULL CHECK (neto >= 0),
    iva              bigint      NOT NULL CHECK (iva >= 0),
    estado           text        NOT NULL DEFAULT 'vigente' CHECK (estado IN ('vigente', 'anulada')),
    registrada_por   text        NOT NULL,
    registrada_en    timestamptz NOT NULL DEFAULT now(),
    anulada_por      text,
    anulada_en       timestamptz,
    motivo_anulacion text,
    CHECK (neto + iva = total),
    CHECK ((estado = 'anulada') = (anulada_en IS NOT NULL))
);

CREATE INDEX ventas_iva_periodo_vigentes ON ventas_iva (periodo) WHERE estado = 'vigente';

-- Una Idempotency-Key por usuario. La huella detecta que se reutilizó la clave con otro cuerpo.
CREATE TABLE idempotencia (
    usuario_id text        NOT NULL,
    clave      text        NOT NULL CHECK (length(clave) BETWEEN 1 AND 128),
    huella     text        NOT NULL,
    respuesta  jsonb,
    creada_en  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (usuario_id, clave)
);

-- Registro de quién cambió qué. Solo admite inserciones.
CREATE TABLE auditoria (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ocurrido_en timestamptz NOT NULL DEFAULT now(),
    usuario_id  text        NOT NULL,
    accion      text        NOT NULL,
    venta_id    uuid,
    request_id  text,
    detalle     jsonb       NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX auditoria_venta ON auditoria (venta_id);

-- +goose StatementBegin
CREATE FUNCTION auditoria_solo_insercion() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'la auditoría no se modifica ni se borra';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER auditoria_inmutable
    BEFORE UPDATE OR DELETE ON auditoria
    FOR EACH ROW EXECUTE FUNCTION auditoria_solo_insercion();

-- +goose Down
DROP TRIGGER auditoria_inmutable ON auditoria;
DROP FUNCTION auditoria_solo_insercion();
DROP TABLE auditoria;
DROP TABLE idempotencia;
DROP TABLE ventas_iva;

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE residences (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name                TEXT NOT NULL,
    destination         TEXT NOT NULL,
    description         TEXT,
    popularity_index    INTEGER NOT NULL CHECK (popularity_index BETWEEN 0 AND 100),
    price               INTEGER NOT NULL CHECK (price > 0),
    price_promo         INTEGER CHECK (price_promo > 0),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT promo_lower_than_price CHECK (price_promo IS NULL OR price_promo < price)
);

CREATE TABLE accommodations (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    residence_id        BIGINT NOT NULL REFERENCES residences(id) ON DELETE CASCADE,
    name                TEXT NOT NULL,
    type                TEXT NOT NULL CHECK (type IN ('cottage', 'special')),
    stock               INTEGER NOT NULL CHECK (stock >= 0),
    max_capacity        INTEGER NOT NULL CHECK (max_capacity > 0),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE accommodation_photos (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    accommodation_id    BIGINT NOT NULL REFERENCES accommodations(id) ON DELETE CASCADE,
    url                 TEXT NOT NULL,
    position            INTEGER NOT NULL CHECK (position >= 0),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (accommodation_id, position)
);

-- indexes:
CREATE INDEX residences_popularity_idx ON residences (popularity_index, id);
CREATE INDEX residences_price_idx ON residences ((COALESCE(price_promo, price)), id);
CREATE INDEX residences_name_trgm_idx ON residences USING GIN (name gin_trgm_ops);
CREATE INDEX accommodations_residence_id_type_idx ON accommodations (residence_id, type);
CREATE INDEX residences_destination_idx ON residences (lower(destination));

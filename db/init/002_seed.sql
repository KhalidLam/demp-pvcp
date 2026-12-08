-- Sample data loaded on the first start: 100 residences, each with
-- 3 to 5 accommodations, each with 1 to 3 photos.
-- Prices are integer cents in EUR (45000 = 450.00 EUR).
--
-- Residence 1 is written by hand (used in the README examples);
-- residences 2 to 100 are generated. setseed makes the generated data the
-- same on every fresh start.
--
-- This file runs right after 001_schema.sql on an EMPTY database, so the
-- generated ids start at 1: residence 1 gets id 1, its accommodations 1 to 3.
-- (For ~100k residences to measure performance: make seed-large.)

-- Residence 1 ---------------------------------------------------------------

INSERT INTO residences (name, destination, description, popularity_index, price, price_promo)
VALUES ('Résidence Les Mouettes', 'Biarritz', 'Residence facing the ocean, 5 minutes from the beach.', 87, 45000, 39900);

INSERT INTO accommodations (residence_id, name, type, stock, max_capacity)
VALUES
    (1, 'Studio 2 personnes',      'special', 8, 2),
    (1, 'Appartement 4 personnes', 'special', 5, 4),
    (1, 'Cottage 6 personnes',     'cottage', 3, 6);

INSERT INTO accommodation_photos (accommodation_id, url, position)
VALUES
    (1, 'https://picsum.photos/seed/studio-0/800/600',  0),
    (1, 'https://picsum.photos/seed/studio-1/800/600',  1),
    (2, 'https://picsum.photos/seed/appart-0/800/600',  0),
    (2, 'https://picsum.photos/seed/appart-1/800/600',  1),
    (3, 'https://picsum.photos/seed/cottage-0/800/600', 0),
    (3, 'https://picsum.photos/seed/cottage-1/800/600', 1),
    (3, 'https://picsum.photos/seed/cottage-2/800/600', 2);

-- Residences 2 to 100 (generated) --------------------------------------------

SELECT setseed(0.7);

WITH base AS (
    SELECT g,
           (20000 + floor(random() * 80000))::int AS price,
           (ARRAY['Paris', 'Biarritz', 'Nice', 'Annecy', 'Chamonix', 'Bordeaux', 'Saint-Malo',
                  'Barcelona', 'Valencia', 'Lisbon', 'Porto', 'Albufeira', 'Amsterdam',
                  'Durbuy', 'Rome', 'Florence'])[1 + floor(random() * 16)::int] AS destination
    FROM generate_series(2, 100) AS g
)
INSERT INTO residences (name, destination, description, popularity_index, price, price_promo)
SELECT
    (ARRAY['Résidence', 'Domaine', 'Villa', 'Les Terrasses', 'Hameau',
           'Le Clos', 'Les Jardins', 'Casa', 'Chalet'])[1 + floor(random() * 9)::int]
      || ' ' ||
    (ARRAY['de la Mer', 'du Lac', 'des Pins', 'du Soleil', 'des Neiges', 'du Port',
           'de la Forêt', 'des Vignes', 'du Golf', 'des Dunes', 'du Moulin', 'de la Plage'])[1 + floor(random() * 12)::int]
      || ' ' || g,
    destination,
    'Holiday residence in ' || destination || '.',
    floor(random() * 101)::int,
    price,
    CASE WHEN random() < 0.3 THEN (price * (0.70 + random() * 0.25))::int END
FROM base;

-- 3 to 5 accommodations per generated residence, ~15% out of stock.
-- ("+ 0 * r.id" makes the random count differ per residence.)
INSERT INTO accommodations (residence_id, name, type, stock, max_capacity)
SELECT
    r.id,
    (ARRAY['Studio 2 personnes', 'Appartement 4 personnes', 'Cottage 6 personnes',
           'Chalet 8 personnes', 'Suite 2 personnes'])[1 + floor(random() * 5)::int],
    CASE WHEN random() < 0.5 THEN 'cottage' ELSE 'special' END,
    CASE WHEN random() < 0.15 THEN 0 ELSE 1 + floor(random() * 20)::int END,
    2 + floor(random() * 7)::int
FROM residences r
CROSS JOIN LATERAL generate_series(1, 3 + floor(random() * 3)::int + 0 * r.id) AS n
WHERE r.id >= 2
ORDER BY r.id, n;

-- 1 to 3 photos per generated accommodation.
INSERT INTO accommodation_photos (accommodation_id, url, position)
SELECT a.id, format('https://picsum.photos/seed/acc%s-%s/800/600', a.id, p), p
FROM accommodations a
CROSS JOIN LATERAL generate_series(0, floor(random() * 3)::int + 0 * a.id) AS p
WHERE a.residence_id >= 2;

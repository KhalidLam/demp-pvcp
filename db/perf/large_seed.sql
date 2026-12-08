-- Large, generated data set to measure query performance (make seed-large).
-- Not loaded on normal startup. Safe to run again: it first deletes the rows
-- it generated before (marked by their description), then recreates them.
--
-- Shape (roughly):
--   100 000 residences in 30 European destinations
--   ~250 000 accommodations (0 to 4 per residence; ~2% have none, ~15% are out of stock)
--   ~500 000 photos (0 to 3 per accommodation)

\timing on

SELECT setseed(0.42);  -- same data on every run

DELETE FROM residences WHERE description LIKE 'Generated residence %';

WITH base AS (
    SELECT g, (20000 + floor(random() * 80000))::int AS price
    FROM generate_series(1, 100000) AS g
)
INSERT INTO residences (name, destination, description, popularity_index, price, price_promo)
SELECT
    (ARRAY['Résidence', 'Domaine', 'Villa', 'Les Terrasses', 'Hameau',
           'Le Clos', 'Les Jardins', 'Casa', 'Chalet'])[1 + floor(random() * 9)::int]
      || ' ' ||
    (ARRAY['de la Mer', 'du Lac', 'des Pins', 'du Soleil', 'des Neiges', 'du Port',
           'de la Forêt', 'des Vignes', 'du Golf', 'des Dunes', 'du Moulin', 'de la Plage'])[1 + floor(random() * 12)::int]
      || ' ' || g,
    (ARRAY['Paris', 'Biarritz', 'Nice', 'Annecy', 'Chamonix', 'Bordeaux', 'Lyon', 'Marseille',
           'Saint-Malo', 'La Rochelle', 'Barcelona', 'Madrid', 'Valencia', 'Malaga', 'Seville',
           'Lisbon', 'Porto', 'Albufeira', 'Amsterdam', 'Rotterdam', 'Durbuy', 'Bruges',
           'Rome', 'Florence', 'Venice', 'Milan', 'Berlin', 'Munich', 'Vienna', 'Prague'])[1 + floor(random() * 30)::int],
    'Generated residence ' || g,
    floor(random() * 101)::int,
    price,
    CASE WHEN random() < 0.3 THEN (price * (0.70 + random() * 0.25))::int END
FROM base;

-- 0 to 4 accommodations per generated residence (the "+ 0 * r.id" makes the
-- random count differ per residence instead of being computed once).
INSERT INTO accommodations (residence_id, name, type, stock, max_capacity)
SELECT
    r.id,
    (ARRAY['Studio 2 personnes', 'Appartement 4 personnes', 'Cottage 6 personnes',
           'Chalet 8 personnes', 'Suite 2 personnes'])[1 + floor(random() * 5)::int],
    CASE WHEN random() < 0.5 THEN 'cottage' ELSE 'special' END,
    CASE WHEN random() < 0.15 THEN 0 ELSE 1 + floor(random() * 20)::int END,
    2 + floor(random() * 7)::int
FROM residences r
CROSS JOIN LATERAL generate_series(
    1,
    (CASE WHEN random() < 0.02 THEN 0 ELSE 1 + floor(random() * 4) END)::int + 0 * r.id
) AS n
WHERE r.description LIKE 'Generated residence %';

-- 0 to 3 photos per generated accommodation.
INSERT INTO accommodation_photos (accommodation_id, url, position)
SELECT a.id, format('https://picsum.photos/seed/a%s-%s/800/600', a.id, p), p
FROM accommodations a
JOIN residences r ON r.id = a.residence_id AND r.description LIKE 'Generated residence %'
CROSS JOIN LATERAL generate_series(
    0,
    (CASE WHEN random() < 0.05 THEN -1 ELSE floor(random() * 3) END)::int + 0 * a.id
) AS p;

-- Refresh the planner's statistics so EXPLAIN reflects the new data.
ANALYZE;

SELECT
    (SELECT count(*) FROM residences)           AS residences,
    (SELECT count(*) FROM accommodations)       AS accommodations,
    (SELECT count(*) FROM accommodation_photos) AS photos;

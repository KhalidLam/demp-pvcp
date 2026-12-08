-- Test data for integration tests. Tests depend on these exact values:
-- change them only together with the expected results in the tests.
-- Prices are integer cents.
--
-- Edge cases covered on purpose:
--   * Same effective price: 7 & 11 (33000, 11 via promo), 1 & 4 (39900, 1 via promo)
--   * Same popularity:      8 & 14 (70)
--   * Same total stock:     1 & 6 (16), 2 & 10 (8), 3 & 8 (4)
--   * No accommodations:    12 -> hidden from the list, product page returns []
--   * All stock = 0:        13 -> hidden from the list
--   * Cottage out of stock: 3  -> excluded by type=cottage, included by type=special
--   * Only cottages:        2  -> excluded by type=special
--   * Several per destination: Biarritz (1, 3, 12), Paris (4, 5), Barcelona (6, 7)
--   * Main photo fallback:  accommodation 1 has no photos, so residence 1's
--                           main photo comes from accommodation 2
--   * No photo at all:      14 -> main_photo is null
--   * LIKE wildcards:       14's name contains % and _ (escaping test)

INSERT INTO residences (id, name, destination, description, popularity_index, price, price_promo)
OVERRIDING SYSTEM VALUE
VALUES
    (1,  'Résidence Les Mouettes',      'Biarritz',   'Facing the ocean.',          87, 45000, 39900),
    (2,  'Domaine du Lac',              'Annecy',     'Cottages on the lake shore.', 92, 62000, NULL),
    (3,  'Villa Côte Basque',           'Biarritz',   'Sea-view suites.',           74, 52000, NULL),
    (4,  'Les Terrasses de Montmartre', 'Paris',      'Near the Sacré-Cœur.',       81, 39900, NULL),
    (5,  'Paris Rive Gauche',           'Paris',      'Latin Quarter apartments.',  65, 48000, 42000),
    (6,  'Casa del Mar',                'Barcelona',  'Beachfront apartments.',     90, 55000, 47500),
    (7,  'Barcelona Gòtic Suites',      'Barcelona',  'Gothic Quarter suites.',     58, 33000, NULL),
    (8,  'Canal House',                 'Amsterdam',  'Restored canal house.',      70, 58000, NULL),
    (9,  'Bois des Ardennes',           'Durbuy',     'Forest cottages.',           66, 41000, 36000),
    (10, 'Le Chalet des Neiges',        'Chamonix',   'Ski-in ski-out chalets.',    88, 75000, NULL),
    (11, 'Marina Algarve',              'Albufeira',  'Marina apartments.',         79, 36000, 33000),
    (12, 'Résidence Les Pins',          'Biarritz',   NULL,                         50, 30000, NULL),
    (13, 'Hôtel du Port',               'Saint-Malo', 'Fully booked.',              60, 35000, NULL),
    (14, 'Alfama Lofts 100%_',          'Lisbon',     'Historic Alfama district.',  70, 44000, NULL);

INSERT INTO accommodations (id, residence_id, name, type, stock, max_capacity)
OVERRIDING SYSTEM VALUE
VALUES
    (1,  1,  'Studio 2 personnes',            'special', 8,  2),
    (2,  1,  'Appartement 4 personnes',       'special', 5,  4),
    (3,  1,  'Cottage 6 personnes',           'cottage', 3,  6),
    (4,  2,  'Cottage Lac 4 personnes',       'cottage', 6,  4),
    (5,  2,  'Cottage Famille 8 personnes',   'cottage', 2,  8),
    (6,  3,  'Cottage Océan 6 personnes',     'cottage', 0,  6),
    (7,  3,  'Suite Vue Mer 2 personnes',     'special', 4,  2),
    (8,  4,  'Studio Montmartre 2 personnes', 'special', 10, 2),
    (9,  5,  'Appartement 3 personnes',       'special', 7,  3),
    (10, 5,  'Duplex 5 personnes',            'special', 2,  5),
    (11, 6,  'Appartement Plage 4 personnes', 'special', 12, 4),
    (12, 6,  'Cottage Jardin 6 personnes',    'cottage', 4,  6),
    (13, 7,  'Studio Gòtic 2 personnes',      'special', 15, 2),
    (14, 8,  'Loft Canal 2 personnes',        'special', 3,  2),
    (15, 8,  'Maison Canal 6 personnes',      'cottage', 1,  6),
    (16, 9,  'Cottage Forêt 4 personnes',     'cottage', 9,  4),
    (17, 9,  'Cottage Forêt 6 personnes',     'cottage', 6,  6),
    (18, 9,  'Cabane Perchée 2 personnes',    'special', 2,  2),
    (19, 10, 'Chalet 8 personnes',            'cottage', 2,  8),
    (20, 10, 'Studio Montagne 2 personnes',   'special', 6,  2),
    (21, 11, 'Appartement Marina 4 personnes','special', 20, 4),
    (22, 11, 'Villa Piscine 8 personnes',     'cottage', 1,  8),
    (23, 13, 'Chambre Double',                'special', 0,  2),
    (24, 13, 'Cottage Remparts 4 personnes',  'cottage', 0,  4),
    (25, 14, 'Loft Alfama 3 personnes',       'special', 5,  3);

-- 1 to 3 photos per accommodation, named "acc<id>-<position>",
-- except accommodations 1 and 25 which have none.
INSERT INTO accommodation_photos (accommodation_id, url, position)
SELECT a.id, format('https://img.test/acc%s-%s.jpg', a.id, p), p
FROM accommodations a
CROSS JOIN LATERAL generate_series(0, a.id % 3) AS p
WHERE a.id NOT IN (1, 25);

-- Move the id generators past the explicit ids.
SELECT setval(pg_get_serial_sequence('residences', 'id'),     (SELECT max(id) FROM residences));
SELECT setval(pg_get_serial_sequence('accommodations', 'id'), (SELECT max(id) FROM accommodations));

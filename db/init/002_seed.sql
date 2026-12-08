-- Minimal sample data: 1 residence, 2 accommodations, 2 and 3 photos.
-- Prices are integer cents in EUR (45000 = 450.00 EUR).
--
-- This file runs right after 001_schema.sql on an EMPTY database,
-- so the generated ids start at 1: the residence gets id 1,
-- the accommodations get ids 1 and 2.

INSERT INTO residences (name, destination, description, popularity_index, price, price_promo)
VALUES ('Résidence Les Mouettes', 'Biarritz', 'Residence facing the ocean, 5 minutes from the beach.', 87, 45000, 39900);

INSERT INTO accommodations (residence_id, name, type, stock, max_capacity)
VALUES
    (1, 'Studio 2 personnes',  'special', 8, 2),
    (1, 'Cottage 6 personnes', 'cottage', 3, 6);

INSERT INTO accommodation_photos (accommodation_id, url, position)
VALUES
    (1, 'https://picsum.photos/seed/studio-0/800/600',  0),
    (1, 'https://picsum.photos/seed/studio-1/800/600',  1),
    (2, 'https://picsum.photos/seed/cottage-0/800/600', 0),
    (2, 'https://picsum.photos/seed/cottage-1/800/600', 1),
    (2, 'https://picsum.photos/seed/cottage-2/800/600', 2);

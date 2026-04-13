-- Seed 3 courier providers.
INSERT INTO shipping_providers (id, code, name, description, supports_cod, supports_same_day, supports_next_day, supports_regular, tracking_url_template, is_active)
VALUES
    (uuid_generate_v7(), 'jne',     'JNE Express',   'Jalur Nugraha Ekakurir — layanan pengiriman nasional',      FALSE, FALSE, TRUE,  TRUE, 'https://www.jne.co.id/id/tracking/trace/{tracking_number}', TRUE),
    (uuid_generate_v7(), 'sicepat', 'SiCepat Express','SiCepat Ekspres — layanan pengiriman cepat dan terjangkau', FALSE, TRUE,  FALSE, TRUE, 'https://www.sicepat.com/checkAwb/{tracking_number}',       TRUE),
    (uuid_generate_v7(), 'jnt',     'J&T Express',   'J&T Express — layanan pengiriman door-to-door',             FALSE, FALSE, FALSE, TRUE, 'https://www.jet.co.id/track/{tracking_number}',            TRUE);

-- Seed shipping methods for JNE.
INSERT INTO shipping_methods (id, provider_id, code, name, description, service_type, estimated_min_days, estimated_max_days, base_weight_kg, max_weight_kg, sort_order)
SELECT
    uuid_generate_v7(),
    p.id,
    m.code,
    m.name,
    m.description,
    m.service_type::shipping_service_type,
    m.min_days,
    m.max_days,
    1,
    30,
    m.sort_order
FROM shipping_providers p
CROSS JOIN (
    VALUES
        ('jne-reg', 'JNE Reguler',  'Pengiriman reguler 3-5 hari kerja',    'regular',   3, 5, 0),
        ('jne-yes', 'JNE YES',      'Yakin Esok Sampai — pengiriman 1 hari','next_day',  1, 2, 1),
        ('jne-oke', 'JNE OKE',      'Ongkos Kirim Ekonomis 5-7 hari',       'regular',   5, 7, 2)
) AS m(code, name, description, service_type, min_days, max_days, sort_order)
WHERE p.code = 'jne';

-- Seed shipping methods for SiCepat.
INSERT INTO shipping_methods (id, provider_id, code, name, description, service_type, estimated_min_days, estimated_max_days, base_weight_kg, max_weight_kg, sort_order)
SELECT
    uuid_generate_v7(),
    p.id,
    m.code,
    m.name,
    m.description,
    m.service_type::shipping_service_type,
    m.min_days,
    m.max_days,
    1,
    30,
    m.sort_order
FROM shipping_providers p
CROSS JOIN (
    VALUES
        ('sicepat-best',    'SiCepat BEST',    'Besok Tiba — pengiriman 2-4 hari',   'regular',   2, 4, 0),
        ('sicepat-cargo',   'SiCepat Cargo',   'Pengiriman kargo 3-5 hari',           'cargo',     3, 5, 1),
        ('sicepat-sameday', 'SiCepat Same Day','Pengiriman hari yang sama',            'same_day',  0, 1, 2)
) AS m(code, name, description, service_type, min_days, max_days, sort_order)
WHERE p.code = 'sicepat';

-- Seed shipping methods for J&T.
INSERT INTO shipping_methods (id, provider_id, code, name, description, service_type, estimated_min_days, estimated_max_days, base_weight_kg, max_weight_kg, sort_order)
SELECT
    uuid_generate_v7(),
    p.id,
    m.code,
    m.name,
    m.description,
    m.service_type::shipping_service_type,
    m.min_days,
    m.max_days,
    1,
    30,
    m.sort_order
FROM shipping_providers p
CROSS JOIN (
    VALUES
        ('jnt-reg',  'J&T Regular',  'Pengiriman reguler 3-5 hari',    'regular',   3, 5, 0),
        ('jnt-eco',  'J&T Economy',  'Pengiriman ekonomis 5-7 hari',    'regular',   5, 7, 1)
) AS m(code, name, description, service_type, min_days, max_days, sort_order)
WHERE p.code = 'jnt';

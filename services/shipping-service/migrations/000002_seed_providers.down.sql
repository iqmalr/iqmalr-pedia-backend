-- Remove seeded methods first (FK dependency on providers).
DELETE FROM shipping_methods  WHERE code IN ('jne-reg','jne-yes','jne-oke','sicepat-best','sicepat-cargo','sicepat-sameday','jnt-reg','jnt-eco');
DELETE FROM shipping_providers WHERE code IN ('jne','sicepat','jnt');

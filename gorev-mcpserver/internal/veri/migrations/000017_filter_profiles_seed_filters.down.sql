-- Give the seeded filter profiles the filters migration 000010 gave them
UPDATE filter_profiles SET filters = '{"priority":["yuksek"]}' WHERE name = 'Yüksek Öncelik' AND filters = '{"oncelik":"yuksek"}';
UPDATE filter_profiles SET filters = '{"status":["devam_ediyor"]}' WHERE name = 'Devam Ediyor' AND filters = '{"durum":"devam_ediyor"}';
UPDATE filter_profiles SET filters = '{"status":["beklemede"]}' WHERE name = 'Bekleyen' AND filters = '{"durum":"beklemede"}';
UPDATE filter_profiles SET filters = '{"status":["beklemede"],"priority":["yuksek"]}' WHERE name = 'Acil Görevler' AND filters = '{"durum":"beklemede","oncelik":"yuksek"}';

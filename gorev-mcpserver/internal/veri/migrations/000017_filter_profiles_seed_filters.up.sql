-- Bring the filter profiles that migration 000010 seeded into the shape gorev_search
-- applies. gorev_filter_profile stores the filters of searchFilterSpecs, each a text:
-- durum, oncelik, proje_id, etiket and son_tarih. The seeded ones held status and
-- priority as lists, which no search applies. A profile that someone changed in the
-- meantime keeps its filters: each statement matches the seeded text as it was.

UPDATE filter_profiles SET filters = '{"oncelik":"yuksek"}' WHERE name = 'Yüksek Öncelik' AND filters = '{"priority":["yuksek"]}';
UPDATE filter_profiles SET filters = '{"durum":"devam_ediyor"}' WHERE name = 'Devam Ediyor' AND filters = '{"status":["devam_ediyor"]}';
UPDATE filter_profiles SET filters = '{"durum":"beklemede"}' WHERE name = 'Bekleyen' AND filters = '{"status":["beklemede"]}';
UPDATE filter_profiles SET filters = '{"durum":"beklemede","oncelik":"yuksek"}' WHERE name = 'Acil Görevler' AND filters = '{"status":["beklemede"],"priority":["yuksek"]}';

-- Remove the triggers that keep gorevler_fts.tags current.
-- The column keeps the tags it has now and, as before migration 000015, only changes
-- when the task row is written.
DROP TRIGGER IF EXISTS gorev_etiketleri_ai;
DROP TRIGGER IF EXISTS gorev_etiketleri_ad;

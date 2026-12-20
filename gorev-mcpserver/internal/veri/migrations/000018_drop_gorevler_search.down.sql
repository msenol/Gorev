-- ========================================
-- Bring the table gorevler_search back as migration 000010 made it
-- ========================================
-- Nothing reads the table. It comes back empty, as it always was.

CREATE TABLE IF NOT EXISTS gorevler_search (
    id TEXT PRIMARY KEY,
    baslik TEXT,
    aciklama TEXT,
    etiketler TEXT,
    proje_adi TEXT,
    search_text TEXT, -- Combined searchable text
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_gorevler_search_baslik ON gorevler_search(baslik);
CREATE INDEX IF NOT EXISTS idx_gorevler_search_text ON gorevler_search(search_text);
CREATE INDEX IF NOT EXISTS idx_gorevler_search_combined ON gorevler_search(baslik, aciklama);

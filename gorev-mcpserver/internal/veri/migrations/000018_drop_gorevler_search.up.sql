-- ========================================
-- Drop the table gorevler_search
-- ========================================
-- Migration 000010 created gorevler_search for an advanced search which was never built
-- on it: no code reads or writes it. The full-text search runs on gorevler_fts, which
-- migration 000011 built. The three indexes of the table go with it.

DROP TABLE IF EXISTS gorevler_search;

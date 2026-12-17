-- ========================================
-- Keep the tags column of the full-text index current
-- ========================================
-- Migration 000011 refreshes gorevler_fts.tags whenever a task row is written. Tags
-- are linked in gorev_etiketleri, which is written after the task row exists, so a
-- tag added to or removed from a task stayed invisible to the full-text search.
-- The triggers below refresh the column whenever a link between a task and a tag is
-- made or removed. A link is only ever inserted or deleted: to move one to another
-- task, delete it and insert it again.

-- Drop the triggers first, so that the migration can run again
DROP TRIGGER IF EXISTS gorev_etiketleri_ai;
DROP TRIGGER IF EXISTS gorev_etiketleri_ad;

-- Bring the index up to date with the tags that exist already. Only the rows whose
-- tags differ are written: writing a row indexes its title and description again.
UPDATE gorevler_fts
SET tags = COALESCE((
    SELECT GROUP_CONCAT(e.name, ' ')
    FROM gorev_etiketleri ge
    JOIN etiketler e ON ge.tag_id = e.id
    WHERE ge.task_id = gorevler_fts.task_id
), '')
WHERE COALESCE(tags, '') <> COALESCE((
    SELECT GROUP_CONCAT(e.name, ' ')
    FROM gorev_etiketleri ge
    JOIN etiketler e ON ge.tag_id = e.id
    WHERE ge.task_id = gorevler_fts.task_id
), '');

CREATE TRIGGER gorev_etiketleri_ai AFTER INSERT ON gorev_etiketleri BEGIN
    UPDATE gorevler_fts
    SET tags = COALESCE((
        SELECT GROUP_CONCAT(e.name, ' ')
        FROM gorev_etiketleri ge
        JOIN etiketler e ON ge.tag_id = e.id
        WHERE ge.task_id = new.task_id
    ), '')
    WHERE task_id = new.task_id;
END;

CREATE TRIGGER gorev_etiketleri_ad AFTER DELETE ON gorev_etiketleri BEGIN
    -- Deleting a task removes its links before the index row goes: nothing to refresh
    SELECT RAISE(IGNORE) WHERE NOT EXISTS (SELECT 1 FROM gorevler WHERE id = old.task_id);

    UPDATE gorevler_fts
    SET tags = COALESCE((
        SELECT GROUP_CONCAT(e.name, ' ')
        FROM gorev_etiketleri ge
        JOIN etiketler e ON ge.tag_id = e.id
        WHERE ge.task_id = old.task_id
    ), '')
    WHERE task_id = old.task_id;
END;

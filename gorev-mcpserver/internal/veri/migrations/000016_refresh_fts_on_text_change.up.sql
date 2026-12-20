-- ========================================
-- Refresh the search index row of a task only when its text changes
-- ========================================
-- The row of the full-text index holds the title, the description and the tags of a
-- task. Its task_id column is unindexed, so every refresh of a row scans the index.
-- gorevler_au (migration 000011) refreshed the row on every update of a task, also for
-- a change of the status, the priority, the due date or the project, which change
-- nothing the index holds. The tags follow their own triggers (migration 000015).

-- Drop the trigger first, so that the migration can run again
DROP TRIGGER IF EXISTS gorevler_au;

CREATE TRIGGER gorevler_au AFTER UPDATE OF title, description ON gorevler BEGIN
    UPDATE gorevler_fts
    SET
        title = new.title,
        description = COALESCE(new.description, ''),
        tags = COALESCE((
            SELECT GROUP_CONCAT(e.name, ' ')
            FROM gorev_etiketleri ge
            JOIN etiketler e ON ge.tag_id = e.id
            WHERE ge.task_id = new.id
        ), '')
    WHERE task_id = old.id;
END;

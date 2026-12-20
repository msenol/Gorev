-- Refresh the search index row of a task on every update of the task again, as
-- migration 000011 defined it.
DROP TRIGGER IF EXISTS gorevler_au;

CREATE TRIGGER gorevler_au AFTER UPDATE ON gorevler BEGIN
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

-- ========================================
-- A subtask whose parent is gone becomes a root task
-- ========================================
-- DELETE /api/v1/tasks/:id deleted a task under its subtasks until now: the route went to
-- the data layer, which removes a task and its links and nothing else. A subtask kept the
-- ID of a parent which no longer existed, so no list showed it any more. The route refuses
-- such a deletion now. This brings the tasks which were lost that way back, as root tasks
-- of their project. Only rows are updated: the migration can run again without harm.

UPDATE gorevler
SET parent_id = NULL
WHERE parent_id IS NOT NULL
  AND parent_id NOT IN (SELECT id FROM gorevler);

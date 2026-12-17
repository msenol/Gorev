import { ImportConflict, ImportResult } from '../api/client';
import { t } from '../utils/l10n';

/**
 * What the import wizard shows about an import file: what the file holds
 * (analysis), what an import would do (dry run) and what an import did.
 * One shape serves the three steps because the webview script reads the
 * fields by name.
 */
export interface ImportSummary {
  totalTasks: number;
  totalProjects: number;
  warnings: string[];
  errors: string[];
  tasksToImport: number;
  projectsToImport: number;
  conflicts: string[];
  tasksImported: number;
  projectsImported: number;
  skipped: number;
}

const CONFLICT_TYPE_KEYS: Record<ImportConflict['type'], string> = {
  task: 'import.conflict.type.task',
  project: 'import.conflict.type.project',
  tag: 'import.conflict.type.tag',
  template: 'import.conflict.type.template',
};

const CONFLICT_RESOLUTION_KEYS: Record<ImportConflict['resolution'], string> = {
  skip: 'import.conflict.resolution.skip',
  overwrite: 'import.conflict.resolution.overwrite',
  rename: 'import.conflict.resolution.rename',
};

/** Title or name of the incoming item of a conflict, when the item has one */
function incomingName(incoming: unknown): string | undefined {
  if (typeof incoming !== 'object' || incoming === null) {
    return undefined;
  }
  const { title, name } = incoming as { title?: unknown; name?: unknown };
  if (typeof title === 'string') {
    return title;
  }
  if (typeof name === 'string') {
    return name;
  }
  return undefined;
}

/** One readable line for a conflict: its type, the incoming item and what happens to it */
export function describeConflict(conflict: ImportConflict): string {
  // A type or resolution the extension does not know is shown as the server sends it
  const type = t(CONFLICT_TYPE_KEYS[conflict.type] ?? conflict.type);
  const resolution = t(CONFLICT_RESOLUTION_KEYS[conflict.resolution] ?? conflict.resolution);
  const name = incomingName(conflict.incoming);

  if (name === undefined) {
    return t('import.conflict.line.unnamed', type, resolution);
  }
  return t('import.conflict.line', type, name, resolution);
}

/**
 * Maps the ImportResult of the server to what the wizard displays.
 * A conflict with the resolution "skip" is an item of the file that will not
 * be imported; overwritten and renamed items are imported.
 */
export function summarizeImportResult(result: ImportResult): ImportSummary {
  const conflicts = result.conflicts ?? [];
  const skippedConflicts = conflicts.filter((conflict) => conflict.resolution === 'skip');
  const skippedTasks = skippedConflicts.filter((conflict) => conflict.type === 'task').length;
  const skippedProjects = skippedConflicts.filter((conflict) => conflict.type === 'project').length;

  return {
    totalTasks: result.total_tasks,
    totalProjects: result.total_projects,
    warnings: result.warnings ?? [],
    errors: result.errors ?? [],
    tasksToImport: result.total_tasks - skippedTasks,
    projectsToImport: result.total_projects - skippedProjects,
    conflicts: conflicts.map(describeConflict),
    tasksImported: result.imported_tasks,
    projectsImported: result.imported_projects,
    skipped: skippedConflicts.length,
  };
}

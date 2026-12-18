import * as vscode from 'vscode';
import { Gorev, GorevDurum, GorevOncelik } from '../models/gorev';
import { COLORS } from '../utils/constants';
import { t } from '../utils/l10n';
import { dueDateBucket, daysUntilDue } from '../utils/date';

/** The pie glyph of a quarter of completed subtasks, from empty to full */
const PROGRESS_GLYPHS = ['○', '◔', '◑', '◕', '●'];

/**
 * A task as the tree shows it: a letter of at most two characters (the
 * workbench drops a longer badge together with its colour), a colour and
 * a tooltip that says everything the badge stands for
 */
export class TaskDecorationProvider implements vscode.FileDecorationProvider {
  private _onDidChangeFileDecorations = new vscode.EventEmitter<vscode.Uri | vscode.Uri[]>();
  readonly onDidChangeFileDecorations = this._onDidChangeFileDecorations.event;

  private decorations = new Map<string, vscode.FileDecoration>();

  /** The uri a task has in the tree, the one its decoration is kept under */
  static taskUri(taskId: string): vscode.Uri {
    return vscode.Uri.parse(`gorev:task/${taskId}`);
  }

  provideFileDecoration(uri: vscode.Uri): vscode.FileDecoration | undefined {
    return this.decorations.get(uri.toString());
  }

  /**
   * Decorates a task: the tree item carries the uri of the task
   */
  updateTaskDecoration(task: Gorev): void {
    const uri = TaskDecorationProvider.taskUri(task.id);

    this.decorations.set(uri.toString(), this.createTaskDecoration(task));
    this._onDidChangeFileDecorations.fire(uri);
  }

  /**
   * The decoration of a task: one badge that names what most needs a look
   * (overdue, due today, blocked by a dependency, due this week, the
   * progress of its subtasks), the colour that goes with it or that of
   * its priority, and a tooltip with every fact
   */
  private createTaskDecoration(task: Gorev): vscode.FileDecoration {
    const tooltip: string[] = [];
    const completed = task.durum === GorevDurum.Tamamlandi;

    if (completed) {
      tooltip.push(t('decoration.completed'));
    } else if (task.durum === GorevDurum.DevamEdiyor) {
      tooltip.push(t('decoration.inProgress'));
    }

    const priority = completed ? undefined : this.getPriority(task);
    if (priority) {
      tooltip.push(priority.tooltip);
    }

    const due = completed ? undefined : this.getDueDate(task);
    if (due) {
      tooltip.push(due.tooltip);
    }

    const dependency = this.getDependency(task);
    if (dependency) {
      tooltip.push(...dependency.tooltips);
    }

    const progress = this.getProgress(task);
    if (progress) {
      tooltip.push(progress.tooltip);
    }

    // The badge is the first fact that needs a look; the colour is the one
    // of that fact, else that of the priority
    const badge = due?.badge ?? dependency?.badge ?? progress?.badge;
    const color = due?.color ?? priority?.color;

    return {
      badge,
      color: color ? new vscode.ThemeColor(color) : undefined,
      tooltip: tooltip.join('\n'),
      propagate: false,
    };
  }

  /**
   * The priority of a task that is not completed
   */
  private getPriority(task: Gorev): { color: string; tooltip: string } | undefined {
    switch (task.oncelik) {
      case GorevOncelik.Yuksek:
        return { color: COLORS.HIGH_PRIORITY, tooltip: t('decoration.highPriority') };
      case GorevOncelik.Orta:
        return { color: COLORS.MEDIUM_PRIORITY, tooltip: t('decoration.mediumPriority') };
      case GorevOncelik.Dusuk:
        return { color: COLORS.LOW_PRIORITY, tooltip: t('decoration.lowPriority') };
    }
  }

  /**
   * When a task is due: a warning for a date that passed or is today, the
   * days left within the week, nothing beyond
   */
  private getDueDate(task: Gorev): { badge?: string; color?: string; tooltip: string } | undefined {
    if (!task.son_tarih) {
      return undefined;
    }

    const days = daysUntilDue(task.son_tarih);
    switch (dueDateBucket(task.son_tarih)) {
      case 'overdue':
        return {
          badge: '!',
          color: 'errorForeground',
          tooltip: t('decoration.daysOverdue', Math.abs(days)),
        };
      case 'today':
        return { badge: '!', color: 'warningForeground', tooltip: t('decoration.dueToday') };
      case 'tomorrow':
        return {
          badge: t('decoration.daysShort', days),
          tooltip: t('decoration.dueTomorrow'),
        };
      case 'this-week':
        return { badge: t('decoration.daysShort', days), tooltip: t('decoration.dueInDays', days) };
      case 'later':
        return { badge: undefined, tooltip: t('decoration.dueInDays', days) };
    }
  }

  /**
   * The dependencies of a task: locked while one it waits on is not
   * completed, and the tasks that wait on it
   */
  private getDependency(
    task: Gorev
  ): { badge: string | undefined; tooltips: string[] } | undefined {
    const tooltips: string[] = [];
    const incomplete = task.tamamlanmamis_bagimlilik_sayisi ?? 0;
    const dependencies = task.bagimli_gorev_sayisi ?? 0;
    if (incomplete > 0) {
      tooltips.push(t('decoration.incompleteDependencies', incomplete));
    } else if (dependencies > 0) {
      tooltips.push(t('decoration.allDependenciesCompleted', dependencies));
    }
    const waiting = task.bu_goreve_bagimli_sayisi ?? 0;
    if (waiting > 0) {
      tooltips.push(t('decoration.tasksWaiting', waiting));
    }
    if (tooltips.length === 0) {
      return undefined;
    }
    return { badge: incomplete > 0 ? '🔒' : undefined, tooltips };
  }

  /**
   * How far the subtasks of a task are, as a pie glyph
   */
  private getProgress(task: Gorev): { badge: string; tooltip: string } | undefined {
    const subtasks = task.alt_gorevler ?? [];
    if (subtasks.length === 0) {
      return undefined;
    }

    const completed = subtasks.filter((subtask) => subtask.durum === GorevDurum.Tamamlandi).length;
    const percentage = Math.round((completed / subtasks.length) * 100);
    // The glyph of the quarter the share lies in; a full task the full one
    const quarter = percentage === 100 ? PROGRESS_GLYPHS.length - 1 : Math.floor(percentage / 25);

    return {
      badge: PROGRESS_GLYPHS[quarter],
      tooltip: t('decoration.subtasksProgress', completed, subtasks.length, percentage),
    };
  }

  dispose(): void {
    this._onDidChangeFileDecorations.dispose();
  }
}

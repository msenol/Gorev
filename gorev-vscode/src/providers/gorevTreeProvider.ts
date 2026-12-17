import * as vscode from 'vscode';
import { Gorev, GorevDurum, GorevOncelik } from '../models/gorev';
import { ICONS, COLORS, CONTEXT_VALUES } from '../utils/constants';
import { parseDueDate } from '../utils/date';

export class GorevTreeItem extends vscode.TreeItem {
  constructor(
    public readonly task: Gorev,
    public readonly collapsibleState: vscode.TreeItemCollapsibleState = vscode
      .TreeItemCollapsibleState.None
  ) {
    super(task.baslik, collapsibleState);

    this.tooltip = this.getTooltip();
    this.description = this.getDescription();
    this.iconPath = this.getIcon();
    this.contextValue = CONTEXT_VALUES.TASK;
  }

  private getTooltip(): string {
    const lines = [
      this.task.baslik,
      `Status: ${this.task.durum}`,
      `Priority: ${this.task.oncelik}`,
    ];

    if (this.task.son_tarih) {
      lines.push(`Due: ${this.task.son_tarih}`);
    }

    if (this.task.aciklama) {
      lines.push('', this.task.aciklama);
    }

    return lines.join('\n');
  }

  private getDescription(): string {
    const parts = [];

    if (this.task.son_tarih) {
      const dueDate = parseDueDate(this.task.son_tarih);
      const today = new Date();
      today.setHours(0, 0, 0, 0);

      if (dueDate < today) {
        parts.push('⚠️ Overdue');
      } else if (dueDate.getTime() - today.getTime() <= 7 * 24 * 60 * 60 * 1000) {
        parts.push('⏰ Due soon');
      }
    }

    if (this.task.etiketler && this.task.etiketler.length > 0) {
      parts.push(`[${this.task.etiketler.map((t) => t.isim).join(', ')}]`);
    }

    return parts.join(' ');
  }

  private getIcon(): vscode.ThemeIcon {
    let iconId: string;

    switch (this.task.durum) {
      case GorevDurum.Tamamlandi:
        iconId = ICONS.TASK_COMPLETED;
        break;
      case GorevDurum.DevamEdiyor:
        iconId = ICONS.TASK_IN_PROGRESS;
        break;
      default:
        iconId = ICONS.TASK_PENDING;
    }

    const icon = new vscode.ThemeIcon(iconId);

    // Apply color based on priority
    let color: string | undefined;
    switch (this.task.oncelik) {
      case GorevOncelik.Yuksek:
        color = COLORS.HIGH_PRIORITY;
        break;
      case GorevOncelik.Orta:
        color = COLORS.MEDIUM_PRIORITY;
        break;
      case GorevOncelik.Dusuk:
        color = COLORS.LOW_PRIORITY;
        break;
    }

    if (color) {
      return new vscode.ThemeIcon(iconId, new vscode.ThemeColor(color));
    }

    return icon;
  }
}

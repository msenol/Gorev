// AI Status Bar Indicator for the Gorev VS Code extension
// Shows whether the active project has an AI configuration, and which provider and
// model it names; opens the AI panel when clicked

import * as vscode from 'vscode';
import { t } from '../utils/l10n';
import { Logger } from '../utils/logger';
import { ProjectAIStatus, callAITool, statusOf, textOf } from '../api/aiTool';

/**
 * What the item shows about the AI of the active project: nothing yet, a
 * configuration, or the lack of one
 */
type AIStatus = 'unknown' | 'configured' | 'not configured';

/**
 * AI Status Bar Indicator
 * - Opens the AI panel when clicked
 * - Asks the server whether the active project has an AI configuration, through the
 *   status action of the AI tool, and shows the provider and the model when it has
 */
export class AIStatusBar {
  private static instance: AIStatusBar;
  private statusBarItem: vscode.StatusBarItem;
  /** The project whose AI the item shows: null when no project is active, undefined
   * until the extension said which one is */
  private currentProjectId?: string | null;
  private status: AIStatus = 'unknown';
  /** The project the item asked the server about last and whose answer did not come
   * yet, null while no answer is on its way */
  private askedProjectId: string | null = null;
  private providerInfo = '';

  private constructor() {
    this.statusBarItem = vscode.window.createStatusBarItem(
      'gorev.aiStatus',
      vscode.StatusBarAlignment.Right,
      100 // Priority: lower than more important items
    );
    this.statusBarItem.name = 'Gorev AI Status';
    this.statusBarItem.command = 'gorev.ai.togglePanel';

    this.setUnknown(t('ai.statusUnknown'));
  }

  /**
   * Get singleton instance
   */
  public static getInstance(): AIStatusBar {
    if (!AIStatusBar.instance) {
      AIStatusBar.instance = new AIStatusBar();
    }
    return AIStatusBar.instance;
  }

  /**
   * Show the status bar item
   */
  public show(): void {
    this.statusBarItem.show();
  }

  /**
   * Hide the status bar item
   */
  public hide(): void {
    this.statusBarItem.hide();
  }

  /**
   * The active project is the one given, or none when null. The AI configuration
   * is kept per project, so the item asks the server for the one of a project it
   * shows nothing about yet: a project it did not ask for, or one whose answer
   * never came
   */
  public update(projectId: string | null): void {
    const changed = projectId !== this.currentProjectId;
    if (changed) {
      this.currentProjectId = projectId;
      this.setUnknown(projectId === null ? t('ai.statusNoProject') : t('ai.statusUnknown'));
    }
    // A project nothing is known about is asked again at every update until an
    // answer comes, but not while its answer is on its way
    if (
      projectId !== null &&
      (changed || this.status === 'unknown') &&
      projectId !== this.askedProjectId
    ) {
      void this.refresh();
    }
  }

  /**
   * Ask the server whether the project of the item has an AI configuration and
   * show what it answers. A call that fails leaves the item as it was and is
   * logged; an answer that arrives after the project changed shows nothing
   */
  public async refresh(): Promise<void> {
    const projectId = this.currentProjectId;
    if (!projectId) {
      return;
    }
    this.askedProjectId = projectId;
    try {
      const result = await callAITool({ action: 'status', project_id: projectId });
      const text = textOf(result);
      const report = result.isError ? undefined : statusOf(text);
      if (!report) {
        throw new Error(`The AI tool reported no status: ${text}`);
      }
      if (projectId !== this.currentProjectId) {
        return;
      }
      this.showReport(report);
    } catch (error) {
      Logger.warn('[Extension] Failed to read the AI status:', error);
    } finally {
      if (this.askedProjectId === projectId) {
        this.askedProjectId = null;
      }
    }
  }

  private showReport(report: ProjectAIStatus): void {
    if (report.configured) {
      this.setConfigured(report.provider, report.model);
    } else {
      this.setNotConfigured();
    }
  }

  private setConfigured(provider: string, model: string): void {
    this.providerInfo = model ? `${provider}: ${model}` : provider;
    this.statusBarItem.text = `$(robot) ${this.providerInfo}`;
    this.statusBarItem.tooltip = t('ai.statusConfigured', this.providerInfo);
    this.statusBarItem.color = new vscode.ThemeColor('terminal.ansiGreen');
    this.status = 'configured';
  }

  private setNotConfigured(): void {
    this.statusBarItem.text = `$(robot) ${t('ai.statusNotConfigured')}`;
    this.statusBarItem.tooltip = t('ai.statusNotConfiguredTooltip');
    this.statusBarItem.color = undefined;
    this.status = 'not configured';
    this.providerInfo = '';
  }

  private setUnknown(tooltip: string): void {
    this.statusBarItem.text = '$(robot) Gorev AI';
    this.statusBarItem.tooltip = tooltip;
    this.statusBarItem.color = undefined;
    this.status = 'unknown';
    this.providerInfo = '';
  }

  /**
   * Whether the active project has an AI configuration, as far as the item knows
   */
  public isAIConfigured(): boolean {
    return this.status === 'configured';
  }

  /**
   * The provider and the model shown, empty while none is configured
   */
  public getProviderInfo(): string {
    return this.providerInfo;
  }

  /**
   * Dispose of resources
   */
  public dispose(): void {
    this.statusBarItem.dispose();
  }
}

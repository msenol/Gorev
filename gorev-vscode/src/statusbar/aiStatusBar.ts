// AI Status Bar Indicator for the Gorev VS Code extension
// Opens the AI panel and shows the provider once one was configured

import * as vscode from 'vscode';
import { t } from '../utils/l10n';

/**
 * What the item knows about the AI of the active project
 */
type AIStatus = 'unknown' | 'configured';

/**
 * AI Status Bar Indicator
 * - Opens the AI panel when clicked
 * - Shows the provider and the model once a provider was configured from
 *   the panel: the server answers a provider only through the configure
 *   call that saves one, so there is nothing to ask it for
 */
export class AIStatusBar {
  private static instance: AIStatusBar;
  private statusBarItem: vscode.StatusBarItem;
  private currentProjectId: string | null = null;
  private status: AIStatus = 'unknown';
  private providerInfo = '';

  private constructor() {
    this.statusBarItem = vscode.window.createStatusBarItem(
      'gorev.aiStatus',
      vscode.StatusBarAlignment.Right,
      100 // Priority: lower than more important items
    );
    this.statusBarItem.name = 'Gorev AI Status';
    this.statusBarItem.command = 'gorev.ai.togglePanel';

    // Initial update
    this.setUnknown();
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
   * The active project changed: the configuration of a provider is kept per
   * project, so another project starts over as unknown
   */
  public update(projectId?: string): void {
    if (projectId && projectId !== this.currentProjectId) {
      this.currentProjectId = projectId;
      this.setUnknown();
    }
  }

  /**
   * A provider was configured for the active project from the AI panel
   */
  public setConfigured(provider: string, model?: string): void {
    this.providerInfo = model ? `${provider}: ${model}` : provider;
    this.statusBarItem.text = `$(robot) ${this.providerInfo}`;
    this.statusBarItem.tooltip = t('ai.statusConfigured', this.providerInfo);
    this.statusBarItem.color = new vscode.ThemeColor('terminal.ansiGreen');
    this.status = 'configured';
  }

  /**
   * The item says nothing about a provider until one was configured
   */
  private setUnknown(): void {
    this.statusBarItem.text = '$(robot) Gorev AI';
    this.statusBarItem.tooltip = t('ai.statusUnknown');
    this.statusBarItem.color = undefined;
    this.status = 'unknown';
    this.providerInfo = '';
  }

  /**
   * Whether a provider was configured for the active project in this session
   */
  public isAIConfigured(): boolean {
    return this.status === 'configured';
  }

  /**
   * The provider and the model shown, empty while nothing is known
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

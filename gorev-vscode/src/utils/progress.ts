import * as vscode from 'vscode';

type Progress = vscode.Progress<{ message?: string; increment?: number }>;

/**
 * The share of a progress bar that one of `total` steps owns, so that one
 * report of it after every step fills the bar exactly.
 */
export function stepShare(total: number): number {
  return 100 / total;
}

export interface ProgressStage {
  message: string;
  /** How much of the bar this stage gets in relation to the others (default 1) */
  weight?: number;
}

/**
 * The stages of a longer operation and their shares of one progress bar:
 * every stage reports its message with a share proportional to its weight,
 * and the shares add up to 100 however many stages there are.
 */
export class ProgressBudget {
  private readonly shares: number[];
  private stage = 0;

  constructor(
    private readonly progress: Progress,
    private readonly stages: ProgressStage[]
  ) {
    const totalWeight = stages.reduce((sum, stage) => sum + (stage.weight ?? 1), 0);
    this.shares = stages.map((stage) => ((stage.weight ?? 1) / totalWeight) * 100);
  }

  /** Reports the next stage of the operation */
  next(): void {
    const index = this.stage;
    this.stage += 1;
    this.progress.report({ message: this.stages[index].message, increment: this.shares[index] });
  }
}

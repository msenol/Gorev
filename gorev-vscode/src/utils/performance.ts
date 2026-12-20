/**
 * Timing of the operations the extension measures: each one is logged with
 * its duration, and one that takes longer than a second is warned about
 */

import * as vscode from 'vscode';
import { Logger } from './logger';

const SLOW_OPERATION_MS = 1000;

/** An operation that was started and has not ended yet */
interface ActiveOperation {
  operation: string;
  startTime: number;
  reason?: string;
}

class PerformanceMonitor {
  private static instance: PerformanceMonitor;
  private activeOperations: Map<string, ActiveOperation> = new Map();
  private enabled = true;

  static getInstance(): PerformanceMonitor {
    if (!PerformanceMonitor.instance) {
      PerformanceMonitor.instance = new PerformanceMonitor();
    }
    return PerformanceMonitor.instance;
  }

  private constructor() {
    this.checkConfiguration();
  }

  private checkConfiguration(): void {
    try {
      const config = vscode.workspace.getConfiguration('gorev');
      this.enabled = config.get('performance.enableMonitoring', true);
    } catch {
      // Fallback if VS Code API not available
      this.enabled = true;
    }
  }

  /** Start timing an operation */
  startOperation(operationId: string, operation: string, reason?: string): void {
    if (!this.enabled) return;

    this.activeOperations.set(operationId, { operation, startTime: performance.now(), reason });

    Logger.debug(
      `[Performance] Started: ${operation} (ID: ${operationId})${reason ? ` - Reason: ${reason}` : ''}`
    );
  }

  /** End timing an operation; an operation that never started is only logged */
  endOperation(operationId: string, success = true): void {
    if (!this.enabled) return;

    const operation = this.activeOperations.get(operationId);
    if (!operation) {
      Logger.warn(`[Performance] Operation not found: ${operationId}`);
      return;
    }
    this.activeOperations.delete(operationId);

    const durationMs = performance.now() - operation.startTime;
    const duration = durationMs.toFixed(2);
    const status = success ? 'SUCCESS' : 'FAILED';

    Logger.debug(
      `[Performance] ${status}: ${operation.operation} (${duration}ms)${operation.reason ? ` - ${operation.reason}` : ''}`
    );

    if (durationMs > SLOW_OPERATION_MS) {
      Logger.warn(
        `[Performance] Slow operation detected: ${operation.operation} took ${duration}ms`
      );
    }
  }
}

/**
 * Runs an async operation and logs how long it took
 */
export async function measureAsync<T>(
  operation: string,
  func: () => Promise<T>,
  reason?: string
): Promise<T> {
  const monitor = PerformanceMonitor.getInstance();
  const operationId = `${operation}-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;

  monitor.startOperation(operationId, operation, reason);

  try {
    const result = await func();
    monitor.endOperation(operationId);
    return result;
  } catch (error) {
    monitor.endOperation(operationId, false);
    throw error;
  }
}

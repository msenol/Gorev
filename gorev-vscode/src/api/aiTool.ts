import * as vscode from 'vscode';
import { MCPToolResult } from './client';
import { COMMANDS } from '../utils/constants';

/**
 * Call the AI tool of the server with the parameters of one of its actions, through
 * the one way to a tool of the server. The result of the tool answers: its `isError`
 * says that the tool refused; a call that fails rejects
 */
export function callAITool(params: Record<string, unknown>): Thenable<MCPToolResult> {
  return vscode.commands.executeCommand<MCPToolResult>(COMMANDS.MCP_CALL, 'gorev_ai', params);
}

/** The text a tool answered */
export function textOf(result: MCPToolResult): string {
  return result.content
    .filter((item) => item.type === 'text')
    .map((item) => item.text)
    .join('\n');
}

/**
 * What the status action reports about a project: whether it has an AI
 * configuration and, when it has, the provider and the model it names
 */
export type ProjectAIStatus =
  | { project: string; configured: false }
  | { project: string; configured: true; provider: string; model: string };

/** The value of the line `Label: value` of a text, undefined when there is none */
function lineValue(text: string, label: string): string | undefined {
  return new RegExp(`^${label}: (.*)$`, 'm').exec(text)?.[1];
}

/**
 * The answer of the status action. Its lines carry the same labels in every
 * language: `Project`, `Configured` as `yes` or `no`, and for a configured project
 * `Provider` and `Model`. undefined when the text is no such answer
 */
export function statusOf(text: string): ProjectAIStatus | undefined {
  const project = lineValue(text, 'Project');
  const configured = lineValue(text, 'Configured');
  if (project === undefined) {
    return undefined;
  }
  if (configured === 'no') {
    return { project, configured: false };
  }
  const provider = configured === 'yes' ? lineValue(text, 'Provider') : undefined;
  const model = provider === undefined ? undefined : lineValue(text, 'Model');
  if (provider === undefined || model === undefined) {
    return undefined;
  }
  return { project, configured: true, provider, model };
}

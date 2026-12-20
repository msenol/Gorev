import * as vscode from 'vscode';
import { Logger } from '../utils/logger';
import { t } from '../utils/l10n';
import { escapeHtml } from '../utils/html';
import { MCPToolResult } from '../api/client';
import { COMMANDS } from '../utils/constants';
import { AIStatusBar } from '../statusbar/aiStatusBar';

/**
 * The tabs of the panel, each one an action of the AI tool of the server
 */
export type AIAction = 'configure' | 'chat' | 'analyze' | 'decompose' | 'estimate' | 'search';

interface ConfigurePayload {
  provider: string;
  apiKey: string;
  model?: string;
  temperature?: number;
  maxTokens?: number;
}

interface ChatPayload {
  message: string;
}

interface AnalyzePayload {
  /** The project to analyze; the active one when left out */
  projectId?: string;
}

interface DecomposePayload {
  taskId: string;
  maxDepth?: number;
}

interface EstimatePayload {
  title: string;
  description: string;
  tags?: string[];
}

interface SearchPayload {
  query: string;
  limit?: number;
}

/** What the webview asks for: an action of the AI tool with what the user entered */
export interface AIRequest {
  type: AIAction;
  payload: unknown;
}

/** A message from the webview: it loaded, or it asks for an action */
type WebviewMessage = { type: 'ready' } | AIRequest;

/** The type of the answer to each action, the name of the box that shows it */
const ANSWER_TYPE: Record<AIAction, string> = {
  chat: 'chatResponse',
  configure: 'configureResult',
  analyze: 'analyzeResult',
  decompose: 'decomposeResult',
  estimate: 'estimateResult',
  search: 'searchResult',
};

/**
 * What the extension posts to the webview: the tab to show, a message of
 * the user to show in the chat, or the answer to an action
 */
type WebviewCommand =
  | { type: 'tab'; tab: AIAction }
  | { type: 'chat'; message: string }
  | { type: string; success: boolean; text: string };

/**
 * The parameters each action of the AI tool takes, with the names the server
 * reads; a parameter without a value is left out
 */
function parameters(request: AIRequest): Record<string, unknown> {
  switch (request.type) {
    case 'configure': {
      const { provider, apiKey, model, temperature, maxTokens } =
        request.payload as ConfigurePayload;
      return compact({
        action: 'configure',
        provider,
        api_key: apiKey,
        model,
        temperature,
        max_tokens: maxTokens,
      });
    }
    case 'chat':
      return { action: 'chat', message: (request.payload as ChatPayload).message };
    case 'analyze':
      return compact({
        action: 'analyze',
        project_id: (request.payload as AnalyzePayload).projectId,
      });
    case 'decompose': {
      const { taskId, maxDepth } = request.payload as DecomposePayload;
      return compact({ action: 'decompose', task_id: taskId, max_depth: maxDepth });
    }
    case 'estimate': {
      const { title, description, tags } = request.payload as EstimatePayload;
      return compact({ action: 'estimate', title, description, tags });
    }
    case 'search': {
      const { query, limit } = request.payload as SearchPayload;
      return compact({ action: 'search', query, limit });
    }
  }
}

const ACTIONS: readonly string[] = Object.keys(ANSWER_TYPE);

function isAction(type: unknown): type is AIAction {
  return typeof type === 'string' && ACTIONS.includes(type);
}

/** The parameters that have a value */
function compact(params: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(params).filter(([, value]) => value !== undefined && value !== '')
  );
}

/** The text a tool answered */
function textOf(result: MCPToolResult): string {
  return result.content
    .filter((item) => item.type === 'text')
    .map((item) => item.text)
    .join('\n');
}

/**
 * The provider and the model the configure action reports, read from the
 * text it answered
 */
function configuredProvider(text: string): { provider: string; model?: string } {
  const provider = /^Provider: (.+)$/m.exec(text)?.[1];
  const model = /^Model: (.+)$/m.exec(text)?.[1];
  return { provider: provider ?? '', model };
}

/**
 * AI Panel Webview Provider
 * Chat with the AI of the project, analyze a project, decompose a task,
 * estimate the time of a task, search tasks and configure the provider;
 * every tab is an action of the AI tool of the server
 */
export class AIPanelProvider {
  private static instance: AIPanelProvider;
  private panel: vscode.WebviewPanel | undefined;
  /** Whether the webview loaded and listens */
  private ready = false;
  /** What to show and to run once the webview listens */
  private queued: { tab: AIAction; request?: AIRequest } | undefined;
  private disposables: vscode.Disposable[] = [];

  private constructor(
    private extensionUri: vscode.Uri,
    private statusBar: AIStatusBar
  ) {}

  static getInstance(extensionUri: vscode.Uri, statusBar: AIStatusBar): AIPanelProvider {
    if (!AIPanelProvider.instance) {
      AIPanelProvider.instance = new AIPanelProvider(extensionUri, statusBar);
    }
    return AIPanelProvider.instance;
  }

  /** Whether the panel is open */
  isVisible(): boolean {
    return !!this.panel?.visible;
  }

  /** Close the panel */
  hide(): void {
    this.panel?.dispose();
  }

  /**
   * Open the panel on a tab, or reveal the open one there, and run a request
   * on it: right away when its webview listens, otherwise once it says so
   */
  show(tab: AIAction = 'chat', request?: AIRequest): void {
    if (this.panel) {
      this.panel.reveal();
    } else {
      this.panel = this.createPanel();
    }

    if (this.ready) {
      this.deliver(tab, request);
    } else {
      this.queued = { tab, request };
    }
  }

  private createPanel(): vscode.WebviewPanel {
    const panel = vscode.window.createWebviewPanel(
      'gorev.aiPanel',
      t('ai.panelTitle'),
      vscode.ViewColumn.Beside,
      {
        enableScripts: true,
        retainContextWhenHidden: true,
        localResourceRoots: [
          vscode.Uri.joinPath(this.extensionUri, 'media'),
          vscode.Uri.joinPath(this.extensionUri, 'dist'),
        ],
      }
    );
    panel.webview.html = this.getWebviewContent();

    panel.webview.onDidReceiveMessage(
      (message: WebviewMessage) => this.onMessage(message),
      null,
      this.disposables
    );
    panel.onDidDispose(
      () => {
        this.panel = undefined;
        this.ready = false;
        this.queued = undefined;
        this.dispose();
      },
      null,
      this.disposables
    );
    return panel;
  }

  /**
   * Show the tab and run the request: a chat message is shown as the
   * user's before the answer comes
   */
  private deliver(tab: AIAction, request?: AIRequest): void {
    this.post({ type: 'tab', tab });
    if (request?.type === 'chat') {
      this.post({ type: 'chat', message: (request.payload as ChatPayload).message });
    }
    if (request) {
      void this.run(request);
    }
  }

  /** Post a command to the webview; the delivery is not waited for */
  private post(command: WebviewCommand): void {
    void this.panel?.webview.postMessage(command);
  }

  /**
   * A message from the webview: its readiness, or an action to run
   */
  private async onMessage(message: WebviewMessage): Promise<void> {
    if (message.type === 'ready') {
      this.ready = true;
      const queued = this.queued;
      this.queued = undefined;
      if (queued) {
        this.deliver(queued.tab, queued.request);
      }
      return;
    }
    if (!isAction(message.type)) {
      Logger.warn(`AI panel asked for ${message.type}, which is no action`);
      return;
    }
    // Never the payload: the configure one holds the API key
    Logger.debug(`AI panel asked for ${message.type}`);
    await this.run(message);
  }

  /**
   * Run an action on the AI tool of the server and post its answer back
   */
  private async run(request: AIRequest): Promise<void> {
    const type = ANSWER_TYPE[request.type];
    try {
      const result = await vscode.commands.executeCommand<MCPToolResult>(
        COMMANDS.MCP_CALL,
        'gorev_ai',
        parameters(request)
      );
      const text = textOf(result);
      if (request.type === 'configure' && !result.isError) {
        const { provider: reported, model: reportedModel } = configuredProvider(text);
        // What the server reports, else what was asked for
        const { provider, model } = request.payload as ConfigurePayload;
        this.statusBar.setConfigured(reported || provider, reportedModel || model);
      }
      await this.panel?.webview.postMessage({ type, success: !result.isError, text });
    } catch (error) {
      const text = error instanceof Error ? error.message : t('ai.unknownError');
      await this.panel?.webview.postMessage({ type, success: false, text });
    }
  }

  /**
   * The HTML of the panel, with its texts in the language of the window
   */
  private getWebviewContent(): string {
    const nonce = this.getNonce();
    const texts = {
      title: t('ai.panelTitle'),
      tabChat: t('ai.tab.chat'),
      tabAnalyze: t('ai.tab.analyze'),
      tabDecompose: t('ai.tab.decompose'),
      tabEstimate: t('ai.tab.estimate'),
      tabSearch: t('ai.tab.search'),
      tabConfigure: t('ai.tab.configure'),
      greeting: t('ai.greeting'),
      chatPlaceholder: t('ai.chatPlaceholder'),
      send: t('ai.send'),
      labelProjectId: t('ai.label.projectId'),
      placeholderProjectId: t('ai.placeholder.projectId'),
      analyze: t('ai.analyzeProject'),
      labelTaskId: t('ai.label.taskId'),
      placeholderTaskId: t('ai.placeholder.taskId'),
      labelMaxDepth: t('ai.label.maxDepth'),
      decompose: t('ai.decomposeTask'),
      labelTaskTitle: t('ai.label.taskTitle'),
      placeholderTaskTitle: t('ai.placeholder.taskTitle'),
      labelTaskDescription: t('ai.label.taskDescription'),
      placeholderTaskDescription: t('ai.placeholder.taskDescription'),
      labelTags: t('ai.label.tags'),
      placeholderTags: t('ai.placeholder.tags'),
      estimate: t('ai.estimateTime'),
      labelQuery: t('ai.label.query'),
      placeholderQuery: t('ai.placeholder.query'),
      labelLimit: t('ai.label.limit'),
      search: t('ai.search'),
      labelProvider: t('ai.label.provider'),
      labelApiKey: t('ai.label.apiKey'),
      placeholderApiKey: t('ai.placeholder.apiKey'),
      labelModel: t('ai.label.model'),
      placeholderModel: t('ai.placeholder.model'),
      configure: t('ai.configureAI'),
      analyzing: t('ai.status.analyzing'),
      decomposing: t('ai.status.decomposing'),
      estimating: t('ai.status.estimating'),
      searching: t('ai.status.searching'),
      configuring: t('ai.status.configuring'),
    };
    const html = (text: string) => escapeHtml(text);

    return `<!DOCTYPE html>
<html lang="${html(vscode.env.language)}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta http-equiv="Content-Security-Policy" content="
    default-src 'none';
    script-src 'nonce-${nonce}';
    style-src 'nonce-${nonce}';
  ">
  <title>${html(texts.title)}</title>
  <style nonce="${nonce}">
    body {
      font-family: var(--vscode-font-family);
      color: var(--vscode-foreground);
      background-color: var(--vscode-editor-background);
      padding: 16px;
      margin: 0;
    }
    .container {
      max-width: 800px;
      margin: 0 auto;
    }
    .header {
      display: flex;
      align-items: center;
      margin-bottom: 20px;
      padding-bottom: 10px;
      border-bottom: 1px solid var(--vscode-panel-border);
    }
    .header h1 {
      font-size: 18px;
      margin: 0;
      flex: 1;
    }
    .tabs {
      display: flex;
      gap: 10px;
      margin-bottom: 20px;
    }
    .tab {
      padding: 8px 16px;
      background: var(--vscode-button-secondaryBackground);
      border: none;
      color: var(--vscode-button-secondaryForeground);
      cursor: pointer;
      border-radius: 4px;
    }
    .tab.active {
      background: var(--vscode-button-background);
      color: var(--vscode-button-foreground);
    }
    .tab-content {
      display: none;
    }
    .tab-content.active {
      display: block;
    }
    .form-group {
      margin-bottom: 16px;
    }
    label {
      display: block;
      margin-bottom: 8px;
      font-weight: 500;
    }
    input, select {
      width: 100%;
      padding: 8px;
      background: var(--vscode-input-background);
      border: 1px solid var(--vscode-input-border);
      color: var(--vscode-input-foreground);
      border-radius: 4px;
      box-sizing: border-box;
    }
    textarea {
      width: 100%;
      padding: 8px;
      background: var(--vscode-input-background);
      border: 1px solid var(--vscode-input-border);
      color: var(--vscode-input-foreground);
      border-radius: 4px;
      box-sizing: border-box;
      resize: vertical;
    }
    button {
      padding: 8px 16px;
      background: var(--vscode-button-background);
      color: var(--vscode-button-foreground);
      border: none;
      border-radius: 4px;
      cursor: pointer;
    }
    button:hover {
      background: var(--vscode-button-hoverBackground);
    }
    .chat-container {
      height: 400px;
      display: flex;
      flex-direction: column;
      border: 1px solid var(--vscode-panel-border);
      border-radius: 4px;
      overflow: hidden;
    }
    .chat-messages {
      flex: 1;
      overflow-y: auto;
      padding: 16px;
    }
    .message {
      margin-bottom: 12px;
      padding: 8px 12px;
      border-radius: 8px;
      max-width: 80%;
      white-space: pre-wrap;
    }
    .message.user {
      background: var(--vscode-button-background);
      margin-left: auto;
    }
    .message.assistant {
      background: var(--vscode-editor-selectionBackground);
    }
    .message.error, .error {
      color: var(--vscode-errorForeground);
    }
    .chat-input {
      display: flex;
      gap: 8px;
      padding: 8px;
      border-top: 1px solid var(--vscode-panel-border);
    }
    .chat-input input {
      flex: 1;
    }
    .result-box {
      margin-top: 16px;
    }
    .result-box pre {
      padding: 12px;
      background: var(--vscode-textBlockQuote-background);
      border-left: 4px solid var(--vscode-textBlockQuote-border);
      border-radius: 4px;
      white-space: pre-wrap;
    }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>🤖 ${html(texts.title)}</h1>
    </div>

    <div class="tabs">
      <button class="tab active" data-tab="chat">${html(texts.tabChat)}</button>
      <button class="tab" data-tab="analyze">${html(texts.tabAnalyze)}</button>
      <button class="tab" data-tab="decompose">${html(texts.tabDecompose)}</button>
      <button class="tab" data-tab="estimate">${html(texts.tabEstimate)}</button>
      <button class="tab" data-tab="search">${html(texts.tabSearch)}</button>
      <button class="tab" data-tab="configure">${html(texts.tabConfigure)}</button>
    </div>

    <div id="chat-tab" class="tab-content active">
      <div class="chat-container">
        <div class="chat-messages" id="chatMessages">
          <div class="message assistant">${html(texts.greeting)}</div>
        </div>
        <div class="chat-input">
          <input type="text" id="chatInput" placeholder="${html(texts.chatPlaceholder)}">
          <button id="sendButton">${html(texts.send)}</button>
        </div>
      </div>
    </div>

    <div id="analyze-tab" class="tab-content">
      <div class="form-group">
        <label for="analyzeProjectId">${html(texts.labelProjectId)}</label>
        <input type="text" id="analyzeProjectId" placeholder="${html(texts.placeholderProjectId)}">
      </div>
      <button id="analyzeButton">${html(texts.analyze)}</button>
      <div id="analyzeResult" class="result-box"></div>
    </div>

    <div id="decompose-tab" class="tab-content">
      <div class="form-group">
        <label for="decomposeTaskId">${html(texts.labelTaskId)}</label>
        <input type="text" id="decomposeTaskId" placeholder="${html(texts.placeholderTaskId)}">
      </div>
      <div class="form-group">
        <label for="decomposeMaxDepth">${html(texts.labelMaxDepth)}</label>
        <input type="number" id="decomposeMaxDepth" value="3" min="1" max="5">
      </div>
      <button id="decomposeButton">${html(texts.decompose)}</button>
      <div id="decomposeResult" class="result-box"></div>
    </div>

    <div id="estimate-tab" class="tab-content">
      <div class="form-group">
        <label for="estimateTitle">${html(texts.labelTaskTitle)}</label>
        <input type="text" id="estimateTitle" placeholder="${html(texts.placeholderTaskTitle)}">
      </div>
      <div class="form-group">
        <label for="estimateDescription">${html(texts.labelTaskDescription)}</label>
        <textarea id="estimateDescription" rows="4" placeholder="${html(texts.placeholderTaskDescription)}"></textarea>
      </div>
      <div class="form-group">
        <label for="estimateTags">${html(texts.labelTags)}</label>
        <input type="text" id="estimateTags" placeholder="${html(texts.placeholderTags)}">
      </div>
      <button id="estimateButton">${html(texts.estimate)}</button>
      <div id="estimateResult" class="result-box"></div>
    </div>

    <div id="search-tab" class="tab-content">
      <div class="form-group">
        <label for="searchQuery">${html(texts.labelQuery)}</label>
        <input type="text" id="searchQuery" placeholder="${html(texts.placeholderQuery)}">
      </div>
      <div class="form-group">
        <label for="searchLimit">${html(texts.labelLimit)}</label>
        <input type="number" id="searchLimit" value="10" min="1" max="50">
      </div>
      <button id="searchButton">${html(texts.search)}</button>
      <div id="searchResult" class="result-box"></div>
    </div>

    <div id="configure-tab" class="tab-content">
      <div class="form-group">
        <label for="configProvider">${html(texts.labelProvider)}</label>
        <select id="configProvider">
          <option value="openrouter">OpenRouter</option>
          <option value="anannas">Anannas</option>
        </select>
      </div>
      <div class="form-group">
        <label for="configApiKey">${html(texts.labelApiKey)}</label>
        <input type="password" id="configApiKey" autocomplete="off" placeholder="${html(texts.placeholderApiKey)}">
      </div>
      <div class="form-group">
        <label for="configModel">${html(texts.labelModel)}</label>
        <input type="text" id="configModel" placeholder="${html(texts.placeholderModel)}">
      </div>
      <button id="configureButton">${html(texts.configure)}</button>
      <div id="configureResult" class="result-box"></div>
    </div>
  </div>

  <script nonce="${nonce}">
    const vscode = acquireVsCodeApi();
    const TEXTS = ${JSON.stringify({
      chatAnswer: ANSWER_TYPE.chat,
      analyzing: texts.analyzing,
      decomposing: texts.decomposing,
      estimating: texts.estimating,
      searching: texts.searching,
      configuring: texts.configuring,
    })};

    function element(id) {
      return document.getElementById(id);
    }

    function value(id) {
      return element(id).value.trim();
    }

    /** A whole number from an input, undefined when it holds none */
    function number(id) {
      const parsed = parseInt(value(id), 10);
      return Number.isNaN(parsed) ? undefined : parsed;
    }

    function switchTab(name) {
      document.querySelectorAll('.tab').forEach((tab) => {
        tab.classList.toggle('active', tab.dataset.tab === name);
      });
      document.querySelectorAll('.tab-content').forEach((content) => {
        content.classList.toggle('active', content.id === name + '-tab');
      });
    }

    /** A line of the chat: of the user, of the assistant, or a failure */
    function addMessage(content, kind) {
      const messages = element('chatMessages');
      const message = document.createElement('div');
      message.className = 'message ' + kind;
      message.textContent = content;
      messages.appendChild(message);
      messages.scrollTop = messages.scrollHeight;
    }

    /** What the extension says while a request is on its way */
    function showStatus(id, text) {
      const box = element(id);
      box.innerHTML = '';
      const line = document.createElement('p');
      line.textContent = text;
      box.appendChild(line);
    }

    /** The answer of an action: the text the tool answered, a failure in red */
    function showAnswer(type, success, text) {
      if (type === TEXTS.chatAnswer) {
        addMessage(text, success ? 'assistant' : 'error');
        return;
      }
      const box = element(type);
      box.innerHTML = '';
      const pre = document.createElement('pre');
      if (!success) {
        pre.className = 'error';
      }
      pre.textContent = text;
      box.appendChild(pre);
    }

    function ask(type, payload) {
      vscode.postMessage({ type, payload });
    }

    function sendChat() {
      const message = value('chatInput');
      if (!message) {
        return;
      }
      addMessage(message, 'user');
      element('chatInput').value = '';
      ask('chat', { message });
    }

    function analyzeProject() {
      showStatus('analyzeResult', TEXTS.analyzing);
      ask('analyze', { projectId: value('analyzeProjectId') });
    }

    function decomposeTask() {
      showStatus('decomposeResult', TEXTS.decomposing);
      ask('decompose', { taskId: value('decomposeTaskId'), maxDepth: number('decomposeMaxDepth') });
    }

    function estimateTime() {
      showStatus('estimateResult', TEXTS.estimating);
      const tags = value('estimateTags').split(',').map((tag) => tag.trim()).filter((tag) => tag);
      ask('estimate', {
        title: value('estimateTitle'),
        description: element('estimateDescription').value.trim(),
        tags: tags,
      });
    }

    function semanticSearch() {
      showStatus('searchResult', TEXTS.searching);
      ask('search', { query: value('searchQuery'), limit: number('searchLimit') });
    }

    function configureAI() {
      showStatus('configureResult', TEXTS.configuring);
      ask('configure', {
        provider: value('configProvider'),
        apiKey: element('configApiKey').value,
        model: value('configModel'),
      });
    }

    document.querySelectorAll('.tab').forEach((tab) => {
      tab.addEventListener('click', () => switchTab(tab.dataset.tab));
    });
    element('sendButton').addEventListener('click', sendChat);
    element('analyzeButton').addEventListener('click', analyzeProject);
    element('decomposeButton').addEventListener('click', decomposeTask);
    element('estimateButton').addEventListener('click', estimateTime);
    element('searchButton').addEventListener('click', semanticSearch);
    element('configureButton').addEventListener('click', configureAI);
    element('chatInput').addEventListener('keydown', (event) => {
      if (event.key === 'Enter') {
        sendChat();
      }
    });

    // What the extension posts back: the tab to show, a message of the
    // user to show, or the answer to an action
    window.addEventListener('message', (event) => {
      const message = event.data;
      switch (message.type) {
        case 'tab':
          switchTab(message.tab);
          break;
        case 'chat':
          addMessage(message.message, 'user');
          break;
        default:
          showAnswer(message.type, message.success, message.text);
      }
    });

    // Tell the extension that its messages are heard
    vscode.postMessage({ type: 'ready' });
  </script>
</body>
</html>`;
  }

  /**
   * Generate a nonce for CSP
   */
  private getNonce(): string {
    let text = '';
    const possible = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
    for (let i = 0; i < 32; i++) {
      text += possible.charAt(Math.floor(Math.random() * possible.length));
    }
    return text;
  }

  /**
   * Dispose resources
   */
  dispose(): void {
    this.panel?.dispose();
    while (this.disposables.length) {
      const disposable = this.disposables.pop();
      if (disposable) {
        disposable.dispose();
      }
    }
  }
}

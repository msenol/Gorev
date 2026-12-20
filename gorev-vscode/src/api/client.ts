import axios, { AxiosError, AxiosResponse, InternalAxiosRequestConfig } from 'axios';
import { EventEmitter } from 'events';
import { Logger } from '../utils/logger';
import {
  WorkspaceContext,
  WorkspaceInfo,
  WorkspaceRegistration,
  WorkspaceRegistrationResponse,
  WorkspaceListResponse,
} from '../models/workspace';
import { Bagimlilik, GorevDurum } from '../models/gorev';

interface ApiResponse<T = unknown> {
  data: T;
  success: boolean;
  message?: string;
  total?: number;
}

/**
 * The result of a tool call over the MCP bridge: the text the tool
 * answered, and `isError` when it refused (a missing parameter, a task it
 * could not find, an AI that is not configured)
 */
export interface MCPToolResult {
  content: {
    type: string;
    text: string;
  }[];
  isError?: boolean;
}

export interface Task {
  id: string;
  baslik: string;
  aciklama: string;
  durum: 'beklemede' | 'devam_ediyor' | 'tamamlandi';
  oncelik: 'dusuk' | 'orta' | 'yuksek';
  olusturma_tarihi: string;
  guncelleme_tarihi: string;
  son_tarih?: string;
  proje_id?: string;
  proje_name?: string;
  etiketler?: { id: string; isim: string }[];
  // Hierarchy fields
  parent_id?: string;
  alt_gorevler?: Task[];
  seviye?: number;
  // Dependency count fields
  bagimli_gorev_sayisi?: number;
  tamamlanmamis_bagimlilik_sayisi?: number;
  bu_goreve_bagimli_sayisi?: number;
  // Dependencies from getTask endpoint
  bagimliliklar?: Bagimlilik[];
}

// API response with English field names (v0.17.0+)
interface ApiTask {
  id: string;
  title: string;
  description: string;
  status: string;
  priority: string;
  created_at: string;
  updated_at: string;
  due_date?: string;
  project_id?: string;
  proje_id?: string; // Some endpoints still use this
  proje_name?: string;
  parent_id?: string;
  workspace_id?: string;
  tags?: { id: string; name: string }[];
  subtasks?: ApiTask[]; // Nested subtasks from API
  dependency_count?: number;
  uncompleted_dependency_count?: number;
  dependent_on_this_count?: number;
  bagimliliklar?: ApiDependency[]; // Dependencies from getTask endpoint
}

// Dependency info from API (Turkish field names)
interface ApiDependency {
  kaynak_id: string;
  hedef_id: string;
  baglanti_tip: string;
  hedef_baslik?: string;
  hedef_durum?: string;
}

// Map API task (English fields) to frontend Task (Turkish fields)
function mapApiTaskToTask(apiTask: ApiTask): Task {
  return {
    id: apiTask.id,
    baslik: apiTask.title,
    aciklama: apiTask.description,
    durum: apiTask.status as Task['durum'],
    oncelik: apiTask.priority as Task['oncelik'],
    olusturma_tarihi: apiTask.created_at,
    guncelleme_tarihi: apiTask.updated_at,
    son_tarih: apiTask.due_date,
    proje_id: apiTask.project_id || apiTask.proje_id,
    proje_name: apiTask.proje_name,
    parent_id: apiTask.parent_id,
    etiketler: apiTask.tags?.map((t) => ({ id: t.id, isim: t.name })),
    alt_gorevler: apiTask.subtasks?.map(mapApiTaskToTask), // Map nested subtasks
    bagimli_gorev_sayisi: apiTask.dependency_count,
    tamamlanmamis_bagimlilik_sayisi: apiTask.uncompleted_dependency_count,
    bu_goreve_bagimli_sayisi: apiTask.dependent_on_this_count,
    bagimliliklar: apiTask.bagimliliklar?.map((dep): Bagimlilik => ({
      kaynak_id: dep.kaynak_id,
      hedef_id: dep.hedef_id,
      baglanti_tip: dep.baglanti_tip,
      hedef_baslik: dep.hedef_baslik,
      hedef_durum: dep.hedef_durum as GorevDurum | undefined,
    })),
  };
}

export interface Project {
  id: string;
  name: string;
  definition?: string;
  created_at: string;
  updated_at?: string;
  is_active?: boolean;
  task_count: number;
}

export interface Template {
  id: string;
  name: string;
  definition: string;
  alias?: string;
  default_title?: string;
  description_template?: string;
  category: string;
  fields: TemplateField[];
  sample_values?: Record<string, string> | null;
  active: boolean;
  language_code?: string;
  base_template_id?: string;
}

export interface TemplateField {
  name: string;
  type: 'text' | 'select' | 'date';
  required: boolean;
  default?: string;
  options?: string[] | null;
  description?: string;
}

interface CreateTaskFromTemplateRequest {
  template_id: string;
  degerler: Record<string, string>;
}

interface TaskFilter {
  durum?: string;
  oncelik?: string;
  proje_id?: string;
  etiket?: string;
  limit?: number;
  offset?: number;
  sirala?: string;
  filtre?: string;
  tum_projeler?: boolean;
}

interface SubtaskData {
  baslik: string;
  aciklama?: string;
  oncelik?: string;
  son_tarih?: string;
  etiketler?: string;
}

// API response from backend (uses English field names)
interface ApiTaskHierarchy {
  gorev: ApiTask;
  parent_tasks: ApiTask[];
  total_subtasks: number;
  completed_subtasks: number;
  in_progress_subtasks: number;
  pending_subtasks: number;
  progress_percentage: number;
}

// Frontend model (uses Turkish field names for consistency)
interface TaskHierarchy {
  gorev: Task;
  parent_tasks: Task[];
  total_subtasks: number;
  completed_subtasks: number;
  in_progress_subtasks: number;
  pending_subtasks: number;
  progress_percentage: number;
}

interface DependencyRequest {
  kaynak_id: string;
  baglanti_tipi?: string;
}

// Dependency info returned from backend
interface DependencyInfo {
  source_id: string;
  target_id: string;
  connection_type: string;
  source_title?: string;
  source_status?: string;
  target_title?: string;
  target_status?: string;
}

export interface ExportRequest {
  output_path: string;
  format?: string;
  include_completed?: boolean;
  include_dependencies?: boolean;
  include_templates?: boolean;
  include_ai_context?: boolean;
  project_filter?: string[];
}

export interface ImportRequest {
  file_path: string;
  import_mode?: string;
  conflict_resolution?: string;
  dry_run?: boolean;
  preserve_ids?: boolean;
  project_mapping?: Record<string, string>;
}

/** Answer of POST /export: where the file was written and what it holds */
interface ExportResult {
  path: string;
  format: 'json' | 'csv';
  tasks: number;
  projects: number;
  tags: number;
  templates: number;
}

/**
 * Answer of POST /import. `total_tasks` and `total_projects` are what the
 * file holds; in a dry run nothing is imported, so the `imported_*` counts
 * are 0 and `conflicts` names what exists in the workspace already.
 */
export interface ImportResult {
  success: boolean;
  total_tasks: number;
  total_projects: number;
  imported_tasks: number;
  imported_projects: number;
  imported_tags: number;
  imported_templates: number;
  conflicts?: ImportConflict[];
  errors?: string[];
  warnings?: string[];
}

/** An item of the file that exists in the workspace already */
export interface ImportConflict {
  type: 'task' | 'project' | 'tag' | 'template';
  existing: unknown;
  incoming: unknown;
  resolution: 'skip' | 'overwrite' | 'rename';
  new_value?: unknown;
}

// Custom error class for API errors
export class ApiError extends Error {
  constructor(
    public statusCode: number,
    public apiError: string,
    public endpoint: string
  ) {
    super(`API Error ${statusCode} at ${endpoint}: ${apiError}`);
    this.name = 'ApiError';

    // Maintain proper stack trace for where our error was thrown (only available on V8)
    if (Error.captureStackTrace) {
      Error.captureStackTrace(this, ApiError);
    }
  }

  isNotFound(): boolean {
    return this.statusCode === 404;
  }

  isBadRequest(): boolean {
    return this.statusCode === 400;
  }

  isServerError(): boolean {
    return this.statusCode >= 500;
  }
}

export class ApiClient extends EventEmitter {
  private axiosInstance: ReturnType<typeof axios.create>;
  private connected = false;
  private baseURL: string;
  private workspaceContext: WorkspaceContext | undefined;

  constructor(baseURL = 'http://localhost:5082') {
    super();
    this.baseURL = baseURL;

    this.axiosInstance = axios.create({
      baseURL: `${baseURL}/api/v1`,
      timeout: 10000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    this.setupInterceptors();
  }

  isConnected(): boolean {
    return this.connected;
  }

  async connect(): Promise<void> {
    try {
      const health = await this.checkHealth();
      if (!health.healthy) {
        // A server that answers but is not healthy is not a connection
        throw new Error(`Server is not healthy: ${health.status ?? 'no status'}`);
      }
      this.connected = true;
      this.emit('connected');
      Logger.info('[ApiClient] Connected to API server');
    } catch (error) {
      this.connected = false;
      Logger.error('[ApiClient] Failed to connect:', error);
      throw error;
    }
  }

  disconnect(): void {
    this.connected = false;
    this.emit('disconnected');
    Logger.info('[ApiClient] Disconnected from API server');
  }

  private setupInterceptors(): void {
    // Request interceptor for logging and workspace header injection
    this.axiosInstance.interceptors.request.use(
      (config: InternalAxiosRequestConfig) => {
        // Inject workspace headers if context is set
        if (this.workspaceContext) {
          config.headers['X-Workspace-Id'] = this.workspaceContext.workspaceId;
          config.headers['X-Workspace-Path'] = this.workspaceContext.workspacePath;
          config.headers['X-Workspace-Name'] = this.workspaceContext.workspaceName;
        }

        Logger.debug(
          `[ApiClient] Request: ${config.method?.toUpperCase()} ${config.url}`,
          config.data
        );
        return config;
      },
      (error: unknown) => {
        Logger.error('[ApiClient] Request Error:', error);
        return Promise.reject(error);
      }
    );

    // Response interceptor for logging and error handling
    this.axiosInstance.interceptors.response.use(
      (response: AxiosResponse) => {
        Logger.debug(
          `[ApiClient] Response: ${response.status} ${response.config.url}`,
          response.data
        );
        return response;
      },
      (error: AxiosError) => {
        // Convert axios error to ApiError
        if (error.response) {
          const statusCode = error.response.status;
          const endpoint = error.config?.url || 'unknown';
          const responseData = error.response.data as {
            error?: boolean | string;
            message?: string;
          };
          // Backend returns { error: true, message: "..." } - use message field
          const errorMessage =
            responseData?.message ||
            (typeof responseData?.error === 'string' ? responseData.error : null) ||
            error.message;

          Logger.error(`[ApiClient] API Error ${statusCode} at ${endpoint}:`, errorMessage);

          const apiError = new ApiError(statusCode, errorMessage, endpoint);
          return Promise.reject(apiError);
        }

        // Network error or other error
        Logger.error('[ApiClient] Response Error:', error.message);
        return Promise.reject(error);
      }
    );
  }

  /**
   * Asks the server how it is: `healthy` is the one rule for a server that
   * can be worked with (it answers /health with status "ok"); `status` is
   * what it said, undefined when it said nothing. A server that cannot be
   * reached rejects.
   */
  async checkHealth(): Promise<{ status?: string; healthy: boolean }> {
    const response = await this.axiosInstance.get('/health');
    const health = response.data as { status?: string } | undefined;
    return { status: health?.status, healthy: health?.status === 'ok' };
  }

  // Client tracking for smart shutdown
  async getActiveClientCount(): Promise<number> {
    try {
      const response = await this.axiosInstance.get('/daemon/clients/count');
      const data = response.data as { success: boolean; client_count: number };
      return data.client_count;
    } catch (error) {
      Logger.warn('[ApiClient] Failed to get client count:', error);
      return -1;
    }
  }

  async registerClient(
    clientId: string,
    clientType: string,
    workspaceId: string,
    ttlSeconds = 300
  ): Promise<boolean> {
    try {
      const response = await this.axiosInstance.post('/daemon/clients/register', {
        client_id: clientId,
        client_type: clientType,
        workspace_id: workspaceId,
        ttl_seconds: ttlSeconds,
      });
      const data = response.data as { success: boolean; client_id: string };
      return data.success === true;
    } catch (error) {
      Logger.warn('[ApiClient] Failed to register client:', error);
      return false;
    }
  }

  async unregisterClient(clientId: string): Promise<boolean> {
    try {
      const response = await this.axiosInstance.post('/daemon/clients/unregister', {
        client_id: clientId,
      });
      const data = response.data as { success: boolean; client_id: string };
      return data.success === true;
    } catch (error) {
      Logger.warn('[ApiClient] Failed to unregister client:', error);
      return false;
    }
  }

  async sendHeartbeat(clientId: string, ttlSeconds = 300): Promise<boolean> {
    try {
      const response = await this.axiosInstance.post('/daemon/heartbeat', {
        client_id: clientId,
        ttl_seconds: ttlSeconds,
      });
      const data = response.data as { success: boolean; client_id: string };
      return data.success === true;
    } catch (error) {
      Logger.warn('[ApiClient] Failed to send heartbeat:', error);
      return false;
    }
  }

  // Tasks API
  async getTasks(filters?: TaskFilter): Promise<ApiResponse<Task[]>> {
    const params = new URLSearchParams();

    if (filters?.durum) params.append('durum', filters.durum);
    if (filters?.oncelik) params.append('oncelik', filters.oncelik);
    if (filters?.proje_id) params.append('proje_id', filters.proje_id);
    if (filters?.etiket) params.append('etiket', filters.etiket);
    if (filters?.limit !== undefined) params.append('limit', filters.limit.toString());
    if (filters?.offset !== undefined) params.append('offset', filters.offset.toString());
    if (filters?.sirala) params.append('sirala', filters.sirala);
    if (filters?.filtre) params.append('filtre', filters.filtre);
    if (filters?.tum_projeler) params.append('tum_projeler', 'true');

    const response = await this.axiosInstance.get(`/tasks?${params.toString()}`);
    const apiResponse = response.data as ApiResponse<ApiTask[]>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data?.map(mapApiTaskToTask) || [],
    };
  }

  async getTask(id: string): Promise<ApiResponse<Task>> {
    const response = await this.axiosInstance.get(`/tasks/${id}`);
    const apiResponse = response.data as ApiResponse<ApiTask>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data
        ? mapApiTaskToTask(apiResponse.data)
        : (apiResponse.data as unknown as Task),
    };
  }

  async createTaskFromTemplate(request: CreateTaskFromTemplateRequest): Promise<ApiResponse<Task>> {
    const response = await this.axiosInstance.post('/tasks/from-template', request);
    const apiResponse = response.data as ApiResponse<ApiTask>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data
        ? mapApiTaskToTask(apiResponse.data)
        : (apiResponse.data as unknown as Task),
    };
  }

  async post<T>(endpoint: string, data?: unknown): Promise<ApiResponse<T>> {
    const response = await this.axiosInstance.post(endpoint, data);
    return response.data as ApiResponse<T>;
  }

  async updateTask(id: string, updates: Partial<Task>): Promise<ApiResponse<Task>> {
    const response = await this.axiosInstance.put(`/tasks/${id}`, updates);
    const apiResponse = response.data as ApiResponse<ApiTask>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data
        ? mapApiTaskToTask(apiResponse.data)
        : (apiResponse.data as unknown as Task),
    };
  }

  async deleteTask(id: string): Promise<ApiResponse<void>> {
    const response = await this.axiosInstance.delete(`/tasks/${id}`);
    return response.data as ApiResponse<void>;
  }

  // Projects API
  async getProjects(): Promise<ApiResponse<Project[]>> {
    const response = await this.axiosInstance.get('/projects');
    return response.data as ApiResponse<Project[]>;
  }

  async getProject(id: string): Promise<ApiResponse<Project>> {
    const response = await this.axiosInstance.get(`/projects/${id}`);
    return response.data as ApiResponse<Project>;
  }

  async createProject(project: { isim: string; tanim?: string }): Promise<ApiResponse<Project>> {
    const response = await this.axiosInstance.post('/projects', project);
    return response.data as ApiResponse<Project>;
  }

  async getProjectTasks(projectId: string, filters?: TaskFilter): Promise<ApiResponse<Task[]>> {
    const params = new URLSearchParams();

    if (filters?.durum) params.append('durum', filters.durum);
    if (filters?.oncelik) params.append('oncelik', filters.oncelik);

    const response = await this.axiosInstance.get(
      `/projects/${projectId}/tasks?${params.toString()}`
    );
    const apiResponse = response.data as ApiResponse<ApiTask[]>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data?.map(mapApiTaskToTask) || [],
    };
  }

  async activateProject(id: string): Promise<ApiResponse<Project>> {
    const response = await this.axiosInstance.put(`/projects/${id}/activate`);
    return response.data as ApiResponse<Project>;
  }

  // Templates API
  async getTemplates(kategori?: string): Promise<ApiResponse<Template[]>> {
    const params = kategori ? `?kategori=${encodeURIComponent(kategori)}` : '';
    const response = await this.axiosInstance.get(`/templates${params}`);
    const apiResponse = response.data as ApiResponse<Template[]>;
    // The server sends "fields": null for a template defined without fields
    return {
      ...apiResponse,
      data: apiResponse.data?.map((template) => ({ ...template, fields: template.fields ?? [] })),
    };
  }

  // Summary API
  async getSummary(): Promise<
    ApiResponse<{
      projects: number;
      tasks: number;
      templates: number;
    }>
  > {
    const response = await this.axiosInstance.get('/summary');
    return response.data as ApiResponse<{ projects: number; tasks: number; templates: number }>;
  }

  // Export/Import API
  // A 400 or 500 answer is rejected by the response interceptor as an
  // ApiError that carries the server's message.
  async exportData(request: ExportRequest): Promise<ApiResponse<ExportResult>> {
    const response = await this.axiosInstance.post('/export', request);
    return response.data as ApiResponse<ExportResult>;
  }

  async importData(request: ImportRequest): Promise<ApiResponse<ImportResult>> {
    const response = await this.axiosInstance.post('/import', request);
    return response.data as ApiResponse<ImportResult>;
  }

  // Subtask API
  async createSubtask(parentId: string, data: SubtaskData): Promise<ApiResponse<Task>> {
    // Map Turkish field names to English for API (v0.17.0+ migration)
    const apiData = {
      title: data.baslik,
      description: data.aciklama,
      priority: data.oncelik,
      due_date: data.son_tarih,
      etiketler: data.etiketler, // Backend still uses Turkish for tags
    };
    const response = await this.axiosInstance.post(`/tasks/${parentId}/subtasks`, apiData);
    const apiResponse = response.data as ApiResponse<ApiTask>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data
        ? mapApiTaskToTask(apiResponse.data)
        : (apiResponse.data as unknown as Task),
    };
  }

  async changeParent(taskId: string, newParentId: string): Promise<ApiResponse<Task>> {
    const response = await this.axiosInstance.put(`/tasks/${taskId}/parent`, {
      new_parent_id: newParentId,
    });
    const apiResponse = response.data as ApiResponse<ApiTask>;

    // Map API response (English fields) to frontend format (Turkish fields)
    return {
      ...apiResponse,
      data: apiResponse.data
        ? mapApiTaskToTask(apiResponse.data)
        : (apiResponse.data as unknown as Task),
    };
  }

  async getHierarchy(taskId: string): Promise<ApiResponse<TaskHierarchy>> {
    const response = await this.axiosInstance.get(`/tasks/${taskId}/hierarchy`);
    const apiResponse = response.data as ApiResponse<ApiTaskHierarchy>;

    // Map API response to frontend format
    if (apiResponse.success && apiResponse.data) {
      const mappedData: TaskHierarchy = {
        gorev: mapApiTaskToTask(apiResponse.data.gorev),
        parent_tasks: (apiResponse.data.parent_tasks || []).map(mapApiTaskToTask),
        total_subtasks: apiResponse.data.total_subtasks || 0,
        completed_subtasks: apiResponse.data.completed_subtasks || 0,
        in_progress_subtasks: apiResponse.data.in_progress_subtasks || 0,
        pending_subtasks: apiResponse.data.pending_subtasks || 0,
        progress_percentage: apiResponse.data.progress_percentage || 0,
      };
      return {
        ...apiResponse,
        data: mappedData,
      };
    }

    return apiResponse as unknown as ApiResponse<TaskHierarchy>;
  }

  // Dependency API
  async getDependencies(taskId: string): Promise<ApiResponse<DependencyInfo[]>> {
    const response = await this.axiosInstance.get(`/tasks/${taskId}/dependencies`);
    return response.data as ApiResponse<DependencyInfo[]>;
  }

  async addDependency(targetId: string, dependency: DependencyRequest): Promise<ApiResponse<void>> {
    const response = await this.axiosInstance.post(`/tasks/${targetId}/dependencies`, dependency);
    return response.data as ApiResponse<void>;
  }

  async removeDependency(targetId: string, sourceId: string): Promise<ApiResponse<void>> {
    const response = await this.axiosInstance.delete(`/tasks/${targetId}/dependencies/${sourceId}`);
    return response.data as ApiResponse<void>;
  }

  // Active Project API
  async getActiveProject(): Promise<ApiResponse<Project | null>> {
    const response = await this.axiosInstance.get('/active-project');
    return response.data as ApiResponse<Project | null>;
  }

  async removeActiveProject(): Promise<ApiResponse<void>> {
    const response = await this.axiosInstance.delete('/active-project');
    return response.data as ApiResponse<void>;
  }

  // Language API
  async getLanguage(): Promise<{ success: boolean; language: string }> {
    const response = await this.axiosInstance.get('/language');
    return response.data as { success: boolean; language: string };
  }

  async setLanguage(
    language: 'tr' | 'en'
  ): Promise<{ success: boolean; language: string; message: string }> {
    const response = await this.axiosInstance.post('/language', { language });
    return response.data as { success: boolean; language: string; message: string };
  }

  /**
   * Call a tool of the server the way its MCP bridge takes it: the name in
   * the path and the parameters as the body. Answers the result of the tool,
   * whose `isError` says that the tool refused; a call the server could not
   * make at all rejects with an ApiError.
   */
  async callTool(name: string, params: Record<string, unknown> = {}): Promise<MCPToolResult> {
    // The names of the parameters, never their values: one can carry a key
    Logger.info(`[ApiClient] Calling tool: ${name}`, Object.keys(params));

    const response = await this.axiosInstance.post(`/mcp/${name}`, params);
    return response.data as MCPToolResult;
  }

  // Workspace Management API

  /**
   * Set workspace context for header injection
   */
  setWorkspaceHeaders(context: WorkspaceContext): void {
    this.workspaceContext = context;
    Logger.info(
      `[ApiClient] Workspace context set: ${context.workspaceName} (${context.workspaceId})`
    );
  }

  /**
   * Clear workspace context
   */
  clearWorkspaceHeaders(): void {
    this.workspaceContext = undefined;
    Logger.info('[ApiClient] Workspace context cleared');
  }

  /**
   * Get current workspace context
   */
  getWorkspaceContext(): WorkspaceContext | undefined {
    return this.workspaceContext;
  }

  /**
   * Register a workspace with the server
   */
  async registerWorkspace(
    registration: WorkspaceRegistration
  ): Promise<WorkspaceRegistrationResponse> {
    const response = await this.axiosInstance.post('/workspaces/register', registration);
    return response.data as WorkspaceRegistrationResponse;
  }

  /**
   * List all registered workspaces
   */
  async listWorkspaces(): Promise<WorkspaceListResponse> {
    const response = await this.axiosInstance.get('/workspaces');
    return response.data as WorkspaceListResponse;
  }

  /**
   * Get workspace details by ID
   */
  async getWorkspace(workspaceId: string): Promise<ApiResponse<WorkspaceInfo>> {
    const response = await this.axiosInstance.get(`/workspaces/${workspaceId}`);
    return response.data as ApiResponse<WorkspaceInfo>;
  }

  /**
   * Unregister a workspace
   */
  async unregisterWorkspace(workspaceId: string): Promise<ApiResponse<void>> {
    const response = await this.axiosInstance.delete(`/workspaces/${workspaceId}`);
    return response.data as ApiResponse<void>;
  }

  // AI API Endpoints

  /**
   * Configure AI for a project
   */
  async configureAI(config: {
    project_id: string;
    provider: string;
    api_key: string;
    model?: string;
    temperature?: number;
    max_tokens?: number;
  }): Promise<ApiResponse<{ success: boolean; message: string }>> {
    const response = await this.axiosInstance.post('/ai/configure', config);
    return response.data as ApiResponse<{ success: boolean; message: string }>;
  }

  /**
   * Get AI configuration for a project
   */
  async getAIConfig(projectId: string): Promise<
    ApiResponse<{
      provider?: string;
      model?: string;
      configured: boolean;
    }>
  > {
    const response = await this.axiosInstance.get(
      `/ai/config?project_id=${encodeURIComponent(projectId)}`
    );
    return response.data as ApiResponse<{ provider?: string; model?: string; configured: boolean }>;
  }

  /**
   * Send chat message to AI
   */
  async aiChat(
    message: string,
    projectId?: string
  ): Promise<
    ApiResponse<{
      response: string;
      provider?: string;
      model?: string;
    }>
  > {
    const response = await this.axiosInstance.post('/ai/chat', {
      message,
      project_id: projectId,
    });
    return response.data as ApiResponse<{ response: string; provider?: string; model?: string }>;
  }

  /**
   * Get AI-powered task suggestions
   */
  async aiSuggest(params: { project_id: string; max_results?: number; context?: string }): Promise<
    ApiResponse<
      {
        title: string;
        description: string;
        priority: string;
        estimated_hours?: number;
        tags?: string[];
      }[]
    >
  > {
    const response = await this.axiosInstance.post('/ai/suggest', params);
    return response.data as ApiResponse<
      {
        title: string;
        description: string;
        priority: string;
        estimated_hours?: number;
        tags?: string[];
      }[]
    >;
  }

  /**
   * Analyze project with AI
   */
  async aiAnalyze(params: {
    project_id: string;
    project_name: string;
    task_count: number;
    completed_count: number;
    pending_count: number;
  }): Promise<
    ApiResponse<{
      critical_path: string[];
      risk_level: string;
      risk_factors: string[];
      recommendations: string[];
      bottlenecks: string[];
    }>
  > {
    const response = await this.axiosInstance.post('/ai/analyze', params);
    return response.data as ApiResponse<{
      critical_path: string[];
      risk_level: string;
      risk_factors: string[];
      recommendations: string[];
      bottlenecks: string[];
    }>;
  }

  /**
   * Decompose task into subtasks with AI
   */
  async aiDecompose(params: {
    task_id: string;
    title: string;
    description: string;
    max_depth?: number;
  }): Promise<
    ApiResponse<{
      subtasks: {
        title: string;
        description: string;
        estimated_hours: number;
        dependencies: string[];
      }[];
    }>
  > {
    const response = await this.axiosInstance.post('/ai/decompose', params);
    return response.data as ApiResponse<{
      subtasks: {
        title: string;
        description: string;
        estimated_hours: number;
        dependencies: string[];
      }[];
    }>;
  }

  /**
   * Full-text search of the tasks through the AI tool
   */
  async aiSearch(params: { query: string; project_id?: string; limit?: number }): Promise<
    ApiResponse<{
      total: number;
      results: {
        task_id: string;
        title: string;
        relevance: number;
        match_reason: string;
      }[];
      strategy: string;
    }>
  > {
    const response = await this.axiosInstance.post('/ai/search', params);
    return response.data as ApiResponse<{
      total: number;
      results: {
        task_id: string;
        title: string;
        relevance: number;
        match_reason: string;
      }[];
      strategy: string;
    }>;
  }

  /**
   * Estimate task time with AI
   */
  async aiEstimate(params: {
    task_id: string;
    title: string;
    description: string;
    tags?: string[];
  }): Promise<
    ApiResponse<{
      estimated_hours: number;
      confidence: number;
      reasoning: string;
      method: string;
    }>
  > {
    const response = await this.axiosInstance.post('/ai/estimate', params);
    return response.data as ApiResponse<{
      estimated_hours: number;
      confidence: number;
      reasoning: string;
      method: string;
    }>;
  }

  /**
   * Test AI connection
   */
  async testAIConnection(
    projectId: string
  ): Promise<ApiResponse<{ success: boolean; message: string }>> {
    const response = await this.axiosInstance.post('/ai/test', { project_id: projectId });
    return response.data as ApiResponse<{ success: boolean; message: string }>;
  }

  /**
   * Get available AI models
   */
  async getAIModels(): Promise<
    ApiResponse<
      {
        id: string;
        name: string;
        provider: string;
        context_window?: number;
        pricing?: string;
      }[]
    >
  > {
    const response = await this.axiosInstance.get('/ai/models');
    return response.data as ApiResponse<
      {
        id: string;
        name: string;
        provider: string;
        context_window?: number;
        pricing?: string;
      }[]
    >;
  }
}

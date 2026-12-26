# API Integration Examples - Gorev MCP Server

**Version:** v0.18.1 | **Last Updated:** December 26, 2026

Complete integration examples for connecting to Gorev MCP Server from different programming languages and platforms.

---

## Table of Contents

1. [Python Integration](#python-integration)
2. [TypeScript/Node.js Integration](#typescriptnodejs-integration)
3. [Go Integration](#go-integration)
4. [REST API Direct Access](#rest-api-direct-access)
5. [WebSocket Real-Time Updates](#websocket-real-time-updates)

---

## Python Integration

### Using MCP Python SDK

```python
#!/usr/bin/env python3
"""
Gorev MCP Client - Python Example
Demonstrates task management using MCP protocol
"""

import asyncio
import re

from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

UUID = re.compile(r"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}")


def id_of(result):
    """Return the ID the answer of a creation ends with"""
    return UUID.findall(result.content[0].text)[-1]


async def main():
    # Connect to Gorev MCP Server
    server_params = StdioServerParameters(
        command="npx",
        args=["-y", "@mehmetsenol/gorev-mcp-server@latest"],
        env={"GOREV_LANG": "en"}
    )

    async with stdio_client(server_params) as (read, write):
        async with ClientSession(read, write) as session:
            # Initialize connection
            await session.initialize()

            # List all tools
            tools_result = await session.list_tools()
            print(f"Available tools: {len(tools_result.tools)}")

            # A project to work in; a task from a template goes to the active project
            project = await session.call_tool("proje_olustur", {
                "name": "Web App",
                "definition": "Tasks of the web application"
            })
            await session.call_tool("aktif_proje", {
                "action": "set",
                "project_id": id_of(project)
            })

            # List tasks
            tasks = await session.call_tool("gorev_listele", {
                "status": "devam_ediyor",
                "limit": 10
            })
            print(f"Active tasks: {tasks.content[0].text}")

            # Create a new task from the feature template
            new_task = await session.call_tool("templateden_gorev_olustur", {
                "template_id": "feature",
                "values": {
                    "title": "User Authentication",
                    "description": "Implement JWT-based authentication",
                    "purpose": "Let users sign in once and keep their session",
                    "users": "Every user of the workspace",
                    "criteria": "The token is issued and checked on each request",
                    "priority": "yuksek"
                }
            })
            task_id = id_of(new_task)
            print(f"Created task: {new_task.content[0].text}")

            # Update task status
            update = await session.call_tool("gorev_guncelle", {
                "id": task_id,
                "status": "devam_ediyor",
                "priority": "yuksek"
            })
            print(f"Task updated: {update.content[0].text}")

            # Get task details
            details = await session.call_tool("gorev_detay", {
                "id": task_id
            })
            print(f"Task details: {details.content[0].text}")

if __name__ == "__main__":
    asyncio.run(main())
```

### Using REST API (Python Requests)

```python
#!/usr/bin/env python3
"""
Gorev REST API Client - Python Example
Direct HTTP access to daemon REST API
"""

import requests
import json

PROJECT_ID = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

class GorevClient:
    def __init__(self, base_url="http://localhost:5082"):
        self.base_url = base_url
        self.session = requests.Session()

    def health_check(self):
        """Check daemon health"""
        response = self.session.get(f"{self.base_url}/api/health")
        return response.json()

    def list_tasks(self, status=None, limit=50):
        """List tasks with optional filtering"""
        params = {"limit": limit}
        if status:
            params["status"] = status

        response = self.session.get(
            f"{self.base_url}/api/v1/tasks",
            params=params
        )
        return response.json()["data"]

    def create_task(self, title, description, priority="orta", project_id=None):
        """Create a task from the feature template"""
        data = {
            "template_id": "feature",
            "values": {
                "title": title,
                "description": description,
                "purpose": "Deliver the requested change",
                "users": "Workspace users",
                "criteria": "The change is reviewed and tested",
                "priority": priority
            }
        }
        if project_id:
            data["proje_id"] = project_id

        response = self.session.post(
            f"{self.base_url}/api/v1/tasks/from-template",
            json=data
        )
        return response.json()["data"]

    def update_task(self, task_id, status=None, priority=None):
        """Update task status or priority"""
        data = {}
        if status:
            data["status"] = status
        if priority:
            data["priority"] = priority

        response = self.session.put(
            f"{self.base_url}/api/v1/tasks/{task_id}",
            json=data
        )
        return response.json()["data"]

    def search_tasks(self, query, priority=None):
        """Search tasks in the title or the description"""
        params = {"search": query}
        if priority:
            params["priority"] = priority

        response = self.session.get(
            f"{self.base_url}/api/v1/tasks",
            params=params
        )
        return response.json()["data"]

# Usage example
if __name__ == "__main__":
    client = GorevClient()

    # Check health
    health = client.health_check()
    print(f"Daemon status: {health['status']}")

    # List active tasks
    tasks = client.list_tasks(status="devam_ediyor")
    print(f"Active tasks: {len(tasks)}")

    # Create task
    new_task = client.create_task(
        title="Implement caching layer",
        description="Add Redis caching for API responses",
        priority="yuksek",
        project_id=PROJECT_ID
    )
    print(f"Created task ID: {new_task['id']}")

    # Search tasks
    results = client.search_tasks(
        query="API",
        priority="yuksek"
    )
    print(f"Search results: {len(results)}")
```

---

## TypeScript/Node.js Integration

### Using MCP TypeScript SDK

```typescript
/**
 * Gorev MCP Client - TypeScript Example
 * Demonstrates task management through the MCP tools
 */

import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js";

function idOf(text: string): string {
  const ids = text.match(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/g);
  return ids && ids.length > 0 ? ids[ids.length - 1] : "";
}

class GorevMCPClient {
  private client: Client;
  private transport: StdioClientTransport;

  constructor() {
    this.transport = new StdioClientTransport({
      command: "npx",
      args: ["-y", "@mehmetsenol/gorev-mcp-server", "serve"],
      env: { GOREV_LANG: "en" },
    });

    this.client = new Client(
      {
        name: "gorev-typescript-client",
        version: "1.0.0",
      },
      {
        capabilities: {},
      }
    );
  }

  async connect(): Promise<void> {
    await this.client.connect(this.transport);
    console.log("Connected to Gorev MCP Server");
  }

  private async callToolText(
    name: string,
    args: Record<string, unknown>
  ): Promise<string> {
    const result = await this.client.callTool({ name, arguments: args });
    for (const content of result.content) {
      if (content.type === "text") {
        return content.text;
      }
    }
    return "";
  }

  async listTools(): Promise<void> {
    const tools = await this.client.listTools();
    console.log(`Available tools: ${tools.tools.length}`);
    tools.tools.forEach((tool) => {
      console.log(`  - ${tool.name}: ${tool.description}`);
    });
  }

  async createProject(name: string, definition: string): Promise<string> {
    const text = await this.callToolText("proje_olustur", { name, definition });
    return idOf(text);
  }

  async setActiveProject(projectId: string): Promise<void> {
    await this.callToolText("aktif_proje", { action: "set", project_id: projectId });
  }

  async listTasks(status?: string): Promise<string> {
    return this.callToolText("gorev_listele", {
      status,
      limit: 50,
    });
  }

  async createTask(
    title: string,
    description: string,
    priority: "dusuk" | "orta" | "yuksek" = "orta"
  ): Promise<string> {
    const text = await this.callToolText("templateden_gorev_olustur", {
      template_id: "feature",
      values: {
        title,
        description,
        purpose: "Deliver the requested change",
        users: "Workspace users",
        criteria: "The change is reviewed and tested",
        priority,
      },
    });

    return idOf(text);
  }

  async updateTask(
    taskId: string,
    status?: string,
    priority?: string
  ): Promise<void> {
    const params: Record<string, string> = { id: taskId };
    if (status) params.status = status;
    if (priority) params.priority = priority;

    await this.callToolText("gorev_guncelle", params);
  }

  async bulkUpdate(
    taskIds: string[],
    data: { status?: string; priority?: string }
  ): Promise<void> {
    await this.callToolText("gorev_bulk", {
      operation: "update",
      ids: taskIds,
      data: data,
    });
  }

  async disconnect(): Promise<void> {
    await this.client.close();
    console.log("Disconnected from Gorev MCP Server");
  }
}

// Usage example
async function main() {
  const client = new GorevMCPClient();

  try {
    await client.connect();
    await client.listTools();

    // A project to work in; a task from a template goes to the active project
    const projectId = await client.createProject("Web App", "Tasks of the web application");
    await client.setActiveProject(projectId);

    // List tasks
    const tasks = await client.listTasks("devam_ediyor");
    console.log(tasks);

    // Create task
    const newTaskId = await client.createTask(
      "Implement WebSocket notifications",
      "Add real-time notifications via WebSocket",
      "yuksek"
    );
    console.log(`Created task: ${newTaskId}`);

    // Bulk update
    await client.bulkUpdate([newTaskId], {
      status: "devam_ediyor",
      priority: "yuksek",
    });
    console.log("Bulk update completed");
  } finally {
    await client.disconnect();
  }
}

main().catch(console.error);
```

### Using Axios (REST API)

```typescript
/**
 * Gorev REST API Client - TypeScript/Axios Example
 */

import axios, { AxiosInstance } from "axios";

interface GorevTask {
  id: string;
  title: string;
  description: string;
  status: string;
  priority: string;
}

const PROJECT_ID = "6ba7b810-9dad-11d1-80b4-00c04fd430c8";

class GorevAPIClient {
  private client: AxiosInstance;

  constructor(baseURL: string = "http://localhost:5082") {
    this.client = axios.create({
      baseURL,
      headers: {
        "Content-Type": "application/json",
      },
    });
  }

  async healthCheck(): Promise<boolean> {
    const { data } = await this.client.get("/api/health");
    return data.status === "healthy";
  }

  async listTasks(filters?: {
    status?: string;
    priority?: string;
    limit?: number;
  }): Promise<GorevTask[]> {
    const { data } = await this.client.get("/api/v1/tasks", {
      params: filters,
    });
    return data.data;
  }

  async createTask(task: {
    title: string;
    description: string;
    priority?: string;
    projectId?: string;
  }): Promise<GorevTask> {
    const { data } = await this.client.post("/api/v1/tasks/from-template", {
      template_id: "feature",
      values: {
        title: task.title,
        description: task.description,
        purpose: "Deliver the requested change",
        users: "Workspace users",
        criteria: "The change is reviewed and tested",
        priority: task.priority ?? "orta",
      },
      proje_id: task.projectId,
    });
    return data.data;
  }

  async updateTask(
    id: string,
    updates: { status?: string; priority?: string }
  ): Promise<GorevTask> {
    const { data } = await this.client.put(`/api/v1/tasks/${id}`, updates);
    return data.data;
  }

  async deleteTask(id: string): Promise<void> {
    await this.client.delete(`/api/v1/tasks/${id}`);
  }

  async searchTasks(query: string, priority?: string): Promise<GorevTask[]> {
    const { data } = await this.client.get("/api/v1/tasks", {
      params: { search: query, priority },
    });
    return data.data;
  }
}

// Usage
const client = new GorevAPIClient();

async function demo() {
  // Check health
  const isHealthy = await client.healthCheck();
  console.log(`Daemon healthy: ${isHealthy}`);

  // Create task
  const task = await client.createTask({
    title: "Optimize database queries",
    description: "Add indexes and query optimization",
    priority: "yuksek",
    projectId: PROJECT_ID,
  });

  // Update task
  await client.updateTask(task.id, { status: "devam_ediyor" });

  // Search
  const results = await client.searchTasks("database", "yuksek");
  console.log(`Found ${results.length} tasks`);
}

demo().catch(console.error);
```

---

## Go Integration

### Using Go HTTP Client

```go
package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
)

// GorevClient represents a client for Gorev REST API
type GorevClient struct {
 BaseURL string
 Client  *http.Client
}

// Task represents a Gorev task
type Task struct {
 ID        string `json:"id"`
 Baslik    string `json:"title"`
 Aciklama  string `json:"description"`
 Durum     string `json:"status"`
 Oncelik   string `json:"priority"`
 ProjeID   string `json:"proje_id,omitempty"`
 SonTarih  string `json:"due_date,omitempty"`
}

// CreateTaskRequest is the body of POST /api/v1/tasks/from-template
type CreateTaskRequest struct {
 TemplateID string            `json:"template_id"`
 Values     map[string]string `json:"values"`
 ProjeID    string            `json:"proje_id,omitempty"`
}

// NewGorevClient creates a new Gorev API client
func NewGorevClient(baseURL string) *GorevClient {
 return &GorevClient{
  BaseURL: baseURL,
  Client:  &http.Client{},
 }
}

// HealthCheck checks daemon health
func (c *GorevClient) HealthCheck() (bool, error) {
 resp, err := c.Client.Get(c.BaseURL + "/api/health")
 if err != nil {
  return false, err
 }
 defer resp.Body.Close()

 var health struct {
  Status string `json:"status"`
 }
 if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
  return false, err
 }

 return health.Status == "healthy", nil
}

// ListTasks retrieves tasks with optional filtering
func (c *GorevClient) ListTasks(filters map[string]string) ([]Task, error) {
 req, err := http.NewRequest("GET", c.BaseURL+"/api/v1/tasks", nil)
 if err != nil {
  return nil, err
 }

 // Add query parameters
 q := req.URL.Query()
 for key, value := range filters {
  q.Add(key, value)
 }
 req.URL.RawQuery = q.Encode()

 resp, err := c.Client.Do(req)
 if err != nil {
  return nil, err
 }
 defer resp.Body.Close()

 // The answer wraps the tasks in data
 var response struct {
  Data []Task `json:"data"`
 }
 if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
  return nil, err
 }

 return response.Data, nil
}

// CreateTask creates a new task from a template
func (c *GorevClient) CreateTask(reqBody CreateTaskRequest) (*Task, error) {
 body, err := json.Marshal(reqBody)
 if err != nil {
  return nil, err
 }

 resp, err := c.Client.Post(
  c.BaseURL+"/api/v1/tasks/from-template",
  "application/json",
  bytes.NewBuffer(body),
 )
 if err != nil {
  return nil, err
 }
 defer resp.Body.Close()

 var response struct {
  Data Task `json:"data"`
 }
 if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
  return nil, err
 }

 return &response.Data, nil
}

// UpdateTask updates an existing task
func (c *GorevClient) UpdateTask(id string, updates map[string]string) error {
 body, err := json.Marshal(updates)
 if err != nil {
  return err
 }

 req, err := http.NewRequest(
  "PUT",
  c.BaseURL+"/api/v1/tasks/"+id,
  bytes.NewBuffer(body),
 )
 if err != nil {
  return err
 }
 req.Header.Set("Content-Type", "application/json")

 resp, err := c.Client.Do(req)
 if err != nil {
  return err
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusOK {
  body, _ := io.ReadAll(resp.Body)
  return fmt.Errorf("update failed: %s", string(body))
 }

 return nil
}

// SearchTasks searches the titles and descriptions of the tasks
func (c *GorevClient) SearchTasks(query, priority string) ([]Task, error) {
 req, err := http.NewRequest("GET", c.BaseURL+"/api/v1/tasks", nil)
 if err != nil {
  return nil, err
 }

 q := req.URL.Query()
 q.Set("search", query)
 if priority != "" {
  q.Set("priority", priority)
 }
 req.URL.RawQuery = q.Encode()

 resp, err := c.Client.Do(req)
 if err != nil {
  return nil, err
 }
 defer resp.Body.Close()

 var response struct {
  Data []Task `json:"data"`
 }
 if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
  return nil, err
 }

 return response.Data, nil
}

func main() {
 client := NewGorevClient("http://localhost:5082")

 // Health check
 healthy, err := client.HealthCheck()
 if err != nil {
  panic(err)
 }
 fmt.Printf("Daemon healthy: %v\n", healthy)

 // List tasks
 tasks, err := client.ListTasks(map[string]string{
  "status": "devam_ediyor",
  "limit":  "10",
 })
 if err != nil {
  panic(err)
 }
 fmt.Printf("Active tasks: %d\n", len(tasks))

 // Create task from the feature template
 newTask, err := client.CreateTask(CreateTaskRequest{
  TemplateID: "feature",
  Values: map[string]string{
   "title":       "Implement health metrics",
   "description": "Add Prometheus metrics endpoints",
   "purpose":     "Observe the health of the service",
   "users":       "Operations team",
   "criteria":    "The metrics are exposed for scraping",
   "priority":    "yuksek",
  },
  ProjeID: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
 })
 if err != nil {
  panic(err)
 }
 fmt.Printf("Created task ID: %s\n", newTask.ID)

 // Update task
 err = client.UpdateTask(newTask.ID, map[string]string{
  "status":   "devam_ediyor",
  "priority": "yuksek",
 })
 if err != nil {
  panic(err)
 }
 fmt.Println("Task updated successfully")

 // Search tasks
 results, err := client.SearchTasks("metrics", "yuksek")
 if err != nil {
  panic(err)
 }
 fmt.Printf("Search results: %d tasks\n", len(results))
}
```

---

## REST API Direct Access

### cURL Examples

```bash
#!/bin/bash
# Gorev REST API - cURL Examples

BASE_URL="http://localhost:5082"

# Health check
curl -X GET "$BASE_URL/api/health" | jq

# List tasks
curl -X GET "$BASE_URL/api/v1/tasks?status=devam_ediyor&limit=10" | jq

# Create a task from the feature template
curl -X POST "$BASE_URL/api/v1/tasks/from-template" \
  -H "Content-Type: application/json" \
  -d '{
    "template_id": "feature",
    "values": {
      "title": "Fix memory leak",
      "description": "Profile and fix memory leak in API server",
      "purpose": "Keep the API server memory flat",
      "users": "API clients",
      "criteria": "Memory stays flat under load",
      "priority": "yuksek"
    },
    "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
  }' | jq

# Update task
TASK_ID="550e8400-e29b-41d4-a716-446655440000"
curl -X PUT "$BASE_URL/api/v1/tasks/$TASK_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "devam_ediyor",
    "priority": "yuksek"
  }' | jq

# Search tasks
curl -X GET "$BASE_URL/api/v1/tasks?search=API&priority=yuksek" | jq

# Export tasks
curl -X POST "$BASE_URL/api/v1/export" \
  -H "Content-Type: application/json" \
  -d '{
    "output_path": "/home/user/gorev-backup.json",
    "format": "json"
  }' | jq

# Get workspace summary
curl -X GET "$BASE_URL/api/v1/summary" | jq
```

---

## WebSocket Real-Time Updates

The endpoint reads the workspace from the `workspace_id` query parameter (or the `X-Workspace-Id` header)
and closes a connection that names none.

### JavaScript/TypeScript WebSocket Client

```typescript
/**
 * Gorev WebSocket Client - Real-time updates
 */

class GorevWebSocketClient {
  private ws?: WebSocket;
  private url: string;
  private reconnectInterval: number = 5000;
  private reconnectAttempts: number = 0;
  private maxReconnectAttempts: number = 10;

  constructor(
    workspaceId: string,
    baseUrl: string = "ws://localhost:5082/ws"
  ) {
    // The endpoint takes the workspace from workspace_id or X-Workspace-Id
    this.url = `${baseUrl}?workspace_id=${encodeURIComponent(workspaceId)}`;
    this.connect();
  }

  private connect(): void {
    console.log("Connecting to Gorev WebSocket...");
    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      console.log("WebSocket connected");
      this.reconnectAttempts = 0;
    };

    this.ws.onmessage = (event) => {
      try {
        const update = JSON.parse(event.data);
        this.handleUpdate(update);
      } catch (error) {
        console.error("Failed to parse WebSocket message:", error);
      }
    };

    this.ws.onerror = (error) => {
      console.error("WebSocket error:", error);
    };

    this.ws.onclose = () => {
      console.log("WebSocket disconnected");
      this.attemptReconnect();
    };
  }

  private handleUpdate(update: {
    type: string;
    workspace_id: string;
    entity_id?: string;
    entity_type?: string;
    action?: string;
    data?: Record<string, unknown>;
    timestamp: number;
  }): void {
    switch (update.type) {
      case "task_created":
        console.log("New task created:", update.entity_id, update.data);
        break;
      case "task_updated":
        console.log("Task updated:", update.entity_id);
        break;
      case "task_deleted":
        console.log("Task deleted:", update.entity_id);
        break;
      case "workspace_sync":
        console.log("Workspace sync:", update.action);
        break;
      default:
        console.log("Event:", update.type, update.entity_id);
    }
  }

  private attemptReconnect(): void {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error("Max reconnection attempts reached");
      return;
    }

    this.reconnectAttempts++;
    console.log(
      `Reconnecting in ${this.reconnectInterval}ms (attempt ${this.reconnectAttempts})`
    );

    setTimeout(() => {
      this.connect();
    }, this.reconnectInterval);
  }

  public disconnect(): void {
    if (this.ws) {
      this.ws.close();
    }
  }
}

// Usage: pass the ID of the workspace whose changes to receive
const wsClient = new GorevWebSocketClient("default");

// Keep connection alive
process.on("SIGINT", () => {
  console.log("Disconnecting...");
  wsClient.disconnect();
  process.exit(0);
});
```

---

## Error Handling Best Practices

### Comprehensive Error Handling Example

```typescript
import { GorevAPIClient } from "./gorev-client";

async function robustTaskCreation() {
  const client = new GorevAPIClient();

  try {
    // Verify daemon is running
    const isHealthy = await client.healthCheck();
    if (!isHealthy) {
      throw new Error("Gorev daemon is not healthy");
    }

    // Create task with retry logic
    let task;
    let retries = 3;

    while (retries > 0) {
      try {
        task = await client.createTask({
          title: "Critical task",
          description: "Important work",
          priority: "yuksek",
          projectId: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
        });
        break;
      } catch (error) {
        retries--;
        if (retries === 0) throw error;
        console.log(`Retry attempt ${3 - retries}...`);
        await new Promise((resolve) => setTimeout(resolve, 1000));
      }
    }

    console.log(`Task created successfully: ${task.id}`);
    return task;
  } catch (error) {
    if (error.response) {
      // Server responded with error
      console.error(`API Error: ${error.response.status}`);
      console.error(error.response.data);
    } else if (error.request) {
      // No response received
      console.error("No response from server. Is daemon running?");
      console.error("Start daemon: gorev daemon --detach");
    } else {
      // Other errors
      console.error("Error:", error.message);
    }
    throw error;
  }
}
```

---

## Performance Optimization Tips

1. **Connection Pooling**: Reuse HTTP clients instead of creating new ones
2. **Batch Operations**: Use `gorev_bulk` for multiple updates
3. **Pagination**: Always use `limit` and `offset` for large datasets
4. **Caching**: Cache frequently accessed data locally
5. **WebSocket**: Use WebSocket for real-time updates instead of polling

---

## See Also

- [MCP Tools Reference](./MCP_TOOLS_REFERENCE.md) - Complete tool documentation
- [REST API Reference](./rest-api-reference.md) - Detailed API endpoints
- [Daemon Architecture](../architecture/daemon-architecture.md) - System architecture
- [NPM Package](https://www.npmjs.com/package/@mehmetsenol/gorev-mcp-server) - Official package

---

**Last Updated:** December 26, 2026 | **Version:** v0.18.1

# AI Context Management Guide

**Applies to**: v0.18.0
**Last Updated**: December 18, 2026

How an AI assistant keeps its bearings in Gorev across a session: the task it works on, the tasks it
dealt with, and what it did. All of it is one tool, `gorev_context`, with four actions.

---

## Overview

An assistant that manages tasks loses the thread quickly: a conversation names a task by its ID once,
then never again. The **AI context** of a workspace remembers for it:

- the **active task**: the one the session works on now
- the **recent tasks**: the last ten the session viewed or set active
- the **interactions**: what the session did to which task

The context belongs to the workspace, the way tasks do, and lives in the database, so it survives a
restart of the server and is the same for every assistant that connects to the workspace.

### What the Context Does on Its Own

Two actions of the assistant change the status of a task without being asked:

- Setting a task as active moves it from `beklemede` to `devam_ediyor`.
- Viewing a task with `gorev_detay` does the same.

This keeps the status in step with the work: a task the assistant looks at is a task being worked on. A
task in any other status is left alone.

### The Tool

`gorev_context` with `action`:

| Action       | What it does                                           | Parameters                       |
|--------------|--------------------------------------------------------|----------------------------------|
| `set_active` | Sets the active task and records that it was viewed    | `task_id` (required)             |
| `get_active` | Shows the active task, or that there is none           |                                  |
| `recent`     | Lists the tasks the session dealt with most recently   | `limit` (optional, default 5)    |
| `summary`    | The active task, the working project, what the session did, what comes next and what blocks | |

`task_id` is the full ID of the task, or its first eight characters when no other task shares them. The
schemas are in the [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md); this guide shows how to reach
a goal with them.

---

## Concepts

### Active Task

The active task is the one the session works on. `set_active` does five things, in this order:

1. Checks that the task exists; otherwise it answers that the task was not found and nothing changes.
2. Makes the task the active task of the workspace.
3. Puts the task at the front of the recent tasks.
4. Records a `set_active` interaction.
5. Moves the task from `beklemede` to `devam_ediyor`, when it is `beklemede`; a task in any other status
   keeps it.

Then it records that the task was viewed, which adds a second interaction, `viewed`. The task is at the
front of the recent tasks once.

**What it does not do**: it does not complete the task that was active before, and it does not clear the
active task. A new `set_active` replaces the active task; nothing else does.

### Recent Tasks

The recent tasks are the last ten the session viewed or set active, the most recent first. `recent`
lists them with their status, priority and project. A task that was deleted since is left out.

`gorev_detay` adds a task to the recent tasks as well, so a session that only reads tasks still has a
history.

### Interactions and the Session Summary

Every view, every `set_active` and every bulk update records an interaction with the task and the
action. The `summary` action reads the last 50 of them and counts the `updated` ones: a `beklemede`
task that moved to `devam_ediyor` because `gorev_detay` was called on it counts as updated. A task that
moved because it was set active does not, since the view recorded after it finds it already in progress.
The lines `Created` and `Completed` of the summary exist in the answer, but no tool records an
interaction of those types today, so they stay at 0.

The summary also lists:

- **Next Priorities**: at most five `beklemede` tasks of `yuksek` priority
- **Blockers**: at most five `beklemede` tasks that wait for a task that is not completed

The data models are in the [API Reference](../../api/reference.md#ai-context).

---

## Using the Tool

### set_active: Starting Work on a Task

```json
{
  "name": "gorev_context",
  "arguments": {
    "action": "set_active",
    "task_id": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

**Response**:

```text
✓ active task set: 550e8400-e29b-41d4-a716-446655440000
```

The answer names the ID only. Call `gorev_detay` for the description when you need it.

### get_active: The Task Being Worked On

```json
{
  "name": "gorev_context",
  "arguments": {
    "action": "get_active"
  }
}
```

**Response** (with `GOREV_LANG=en`):

```markdown
# Active Task: API authentication implementation

- **ID:** 550e8400-e29b-41d4-a716-446655440000
- **Status:** In Progress
- **Priority:** High
- **Project:** 6ba7b810-9dad-11d1-80b4-00c04fd430c8

## 📝 Description
JWT based authentication with refresh tokens.
```

**No active task**:

```text
No active task currently
```

### recent: The Tasks Dealt With

```json
{
  "name": "gorev_context",
  "arguments": {
    "action": "recent",
    "limit": 10
  }
}
```

**Response**:

```markdown
## 📋 Recent Tasks

### 1. API authentication implementation (ID: 550e8400-e29b-41d4-a716-446655440000)
- **ID:** 550e8400-e29b-41d4-a716-446655440000
- **Status:** In Progress
- **Priority:** High
- **Project:** 6ba7b810-9dad-11d1-80b4-00c04fd430c8

### 2. Database schema design (ID: 7c9e6679-7425-40de-944b-e07fc1f90ae7)
- **ID:** 7c9e6679-7425-40de-944b-e07fc1f90ae7
- **Status:** Completed
- **Priority:** Medium
- **Project:** 6ba7b810-9dad-11d1-80b4-00c04fd430c8
```

**Nothing recent**:

```text
ℹ️ No task was interacted with recently.
```

### summary: The Session at a Glance

```json
{
  "name": "gorev_context",
  "arguments": {
    "action": "summary"
  }
}
```

**Response**:

```markdown
## 🤖 AI Session Summary

### 🎯 Active Task
**API authentication implementation** (ID: 550e8400-e29b-41d4-a716-446655440000)
- **Status:** In Progress | **Priority:** High

### 📁 Working Project
**E-commerce Site**

### 📊 Session Statistics
**Created:** 0
**Updated:** 3
**Completed:** 0

### 🔥 Next Priorities
- **Session expires early** (ID: d7f4e8b9-2a1c-4f5e-9d3b-8c1a2e3f4d5b)

### 🚫 Blockers
- **Frontend login form** (ID: 9f1a2b3c-4d5e-6f7a-8b9c-0d1e2f3a4b5c) - waiting on 1 dependencies
```

The sections `Working Project`, `Next Priorities` and `Blockers` are left out when they are empty; without
an active task the first section says `None`.

---

## Workflows

### Starting Work

**User**: "I'm going to work on the authentication feature."

**Assistant**:

1. Finds the task: `gorev_search` with `mode=nlp` and `query="authentication"`.
2. When several match, asks which one.
3. Calls `gorev_context` with `action=set_active` and the ID of the task.
4. Calls `gorev_detay` for the description and the subtasks, and names the next step.

The task is now `devam_ediyor`, and every later "what am I working on" has an answer.

### Coming Back

**User**: "What was I doing?"

**Assistant**:

1. Calls `gorev_context` with `action=get_active`.
2. Calls `gorev_context` with `action=recent` to show what else was touched.
3. Names the active task and its status.

### Finishing

**User**: "Mark the three tasks I did this morning as completed."

**Assistant**:

1. Finds them with `gorev_context` `action=recent` or `gorev_listele` with `status=devam_ediyor`.
2. Calls `gorev_bulk` with `operation=transition` and `data={"status": "tamamlandi"}` for the IDs. A task
   whose move the server does not allow is refused and the answer names it; `force` skips that check, and
   `check_dependencies=true` refuses a move to `devam_ediyor` while the task waits for one that is not
   completed.
3. Sets the next task as active with `gorev_context` `action=set_active`, when the user names one.

The active task stays the one that was set last, even when it is completed: `get_active` shows it with its
status `tamamlandi` until another one is set.

### What Next

**User**: "What should I work on next?"

**Assistant**:

1. Calls `gorev_context` with `action=summary` for the active task, the next priorities and the blockers.
2. Calls `gorev_suggestions` for what the workspace suggests: a task at risk of missing its due date, the
   next action to take, a task similar to the active one and a template that fits. `limit` caps the
   number and `types` keeps only some kinds, for example `["deadline_risk", "next_action"]`.
3. Proposes a task from both, and sets it as active when the user agrees.

---

## Related Tools

The context is one part of what an assistant uses to keep its bearings. These tools work with it:

- `gorev_detay`: shows a task in full and records the view; a `beklemede` task moves to `devam_ediyor`.
- `gorev_listele`: the tasks of the active project, or of every project with `all_projects=true`; a
  `beklemede` task stays `beklemede` there, nothing is recorded.
- `gorev_search` in the `nlp` mode: finds a task from a sentence, for example "high priority bugs due
  this week"; the search is recorded in the search history, not in the context.
- `gorev_bulk`: changes many tasks at once; the `update` operation records a `bulk_operation`
  interaction for each task.
- `gorev_suggestions`: suggestions for what to do next, built from the tasks of the workspace and the
  active task.
- `gorev_ai`: calls a provider configured for the project. `decompose` proposes subtasks for the active
  task, `estimate` estimates a task from its title. It needs a configuration; see the reference.

---

## Best Practices

### Set the Active Task When Work Starts

A session that sets the active task at the start of each piece of work has an answer to "what am I
working on" at every moment, and the recent tasks tell the story of the day. Setting a task is cheap and
reversible: the next `set_active` replaces it.

### Do Not Set a Task Active to Look at It

`set_active` moves a `beklemede` task to `devam_ediyor`. To read a task without starting it, there is no
way around it today: `gorev_detay` does the same. Move the task back with `gorev_guncelle`
`{"status": "beklemede"}` when it was looked at by mistake.

### Use the Summary at the Turn of a Session

A summary at the start of a session names the active task, what is urgent and what is blocked in one
call, which is less than the three or four calls it replaces.

### Trust the Context Over the Conversation

The context is the same for every assistant on the workspace and survives a restart. When the
conversation and the context disagree about the active task, the context is right.

---

## How It Is Stored

Two tables of the workspace hold the context; the structs are in the
[API Reference](../../api/reference.md#ai-context):

- `ai_context`: one row per workspace with the active task and the list of the recent task IDs.
- `ai_interactions`: one row per interaction with the task, the action and the time.

`gorev_export` writes the interactions of the exported tasks when `include_ai_context` is `true`, and
`gorev_import` adds them to the tasks it creates. An interaction is kept for a task that exists already,
so a file can be imported again.

---

## Troubleshooting

### The Active Task Is Not What I Expected

Another assistant on the same workspace set a different task: the context is shared. `recent` shows
which tasks were touched and when.

### `recent` Is Empty

No task was viewed or set active in this workspace yet. `gorev_detay` on a task fills it.

### A Task Moved to `devam_ediyor` on Its Own

It was viewed or set active while `beklemede`. Move it back with `gorev_guncelle` when that was not
wanted.

### Checking Without an Assistant

The command line calls the same tool:

```bash
gorev mcp call gorev_context action=get_active
gorev mcp call gorev_context action=recent limit=3
```

---

## Additional Resources

- **MCP Tools Reference**: [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md)
- **API Reference**: [API Reference](../../api/reference.md), the data models of the context
- **Template System**: [Template Guide](template-system.md)
- **Web UI Guide**: [Web UI Documentation](web-ui.md)
- **GitHub Issues**: <https://github.com/msenol/gorev/issues>

---

**Need Help?** Open an issue at [GitHub Issues](https://github.com/msenol/gorev/issues) with the `ai-context` label.

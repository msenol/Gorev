# Subtask and hierarchy tests

The subtask and hierarchy behaviour of the extension is covered by the unit
tests below. Each one loads the compiled extension and drives it through the
REST calls it makes; see [README.md](README.md) for how they are run.

| Behaviour | Test file |
| --------- | --------- |
| Creating a subtask, changing and removing the parent, adding a dependency (`gorev.createSubtask`, `gorev.changeParent`, `gorev.removeParent`, `gorev.addDependency`) | `unit/gorevCommands.test.js` |
| Subtask creation and parent change through the `ApiClient` (`POST /tasks/:id/subtasks`, `PUT /tasks/:id/parent`) | `unit/apiClient.test.js` |
| Dragging a task onto another one, dropping on empty space, circular parent changes | `unit/dragDropController.test.js` |
| Roots and subtasks of the task tree, nested by level, inside groups | `unit/enhancedTreeViewHierarchy.test.js` |
| Breadcrumb, subtask tree and progress of the task detail panel | `unit/taskDetailPanelHierarchy.test.js` |
| The tree item and the hierarchy helpers of the models | `unit/treeModels.test.js`, `unit/models.test.js` |
| Tree data for a drag, and the mime types of the drop targets | `unit/dragDropTypes.test.js` |

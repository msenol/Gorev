import { Gorev } from '../models/gorev';
import { GorevDurum, GorevOncelik } from '../models/common';

/**
 * Drag & Drop için veri transfer türleri
 */
export enum DragDataType {
  Task = 'application/vnd.gorev.task',
  Tasks = 'application/vnd.gorev.tasks',
}

/**
 * Drag edilen görev verisi
 */
export interface TaskDragData {
  type: DragDataType.Task;
  task: Gorev;
  sourceGroupKey?: string;
}

/**
 * Çoklu görev drag verisi
 */
export interface TasksDragData {
  type: DragDataType.Tasks;
  tasks: Gorev[];
  sourceGroupKey?: string;
}

/**
 * Drop hedefi türleri
 */
export enum DropTargetType {
  StatusGroup = 'status-group',
  PriorityGroup = 'priority-group',
  ProjectGroup = 'project-group',
  Task = 'task',
  EmptyArea = 'empty-area',
}

/**
 * Drop hedefi bilgileri
 */
export interface DropTarget {
  type: DropTargetType;
  groupKey?: string;
  targetTask?: Gorev;
  newStatus?: GorevDurum;
  newPriority?: GorevOncelik;
  newProjectId?: string;
  position?: 'before' | 'after';
}

/**
 * Drag & Drop konfigürasyonu
 */
export interface DragDropConfig {
  allowTaskMove: boolean;
  allowStatusChange: boolean;
  allowPriorityChange: boolean;
  allowProjectMove: boolean;
  allowDependencyCreate: boolean;
  allowParentChange: boolean;
  showDropIndicator: boolean;
  animateOnDrop: boolean;
}

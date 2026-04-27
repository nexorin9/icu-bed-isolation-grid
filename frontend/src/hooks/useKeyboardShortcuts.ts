import { useEffect, useCallback, useRef } from 'react';

/**
 * 快捷键定义
 */
export interface KeyboardShortcut {
  key: string;           // 按键（如 'r', 'Escape', '+'）
  ctrl?: boolean;        // 是否需要 Ctrl 键
  shift?: boolean;       // 是否需要 Shift 键
  alt?: boolean;         // 是否需要 Alt 键
  description: string;   // 快捷键描述
  action: () => void;    // 快捷键触发的动作
  preventDefault?: boolean; // 是否阻止默认行为（默认 true）
}

/**
 * 快捷键配置
 */
export interface UseKeyboardShortcutsOptions {
  shortcuts: KeyboardShortcut[];
  enabled?: boolean;     // 是否启用快捷键（默认 true）
  target?: HTMLElement | null; // 目标元素（默认 document）
}

/**
 * 快捷键 Hook
 *
 * 支持的快捷键：
 * - 数字键 1-9：快速选择床位
 * - +/-：网格缩放
 * - R：重置视图
 * - Escape：取消选择
 * - 方向键：导航床位
 * - Ctrl+S：保存（阻止默认）
 * - ?：显示快捷键帮助
 */
export function useKeyboardShortcuts(options: UseKeyboardShortcutsOptions) {
  const { shortcuts, enabled = true, target = null } = options;
  const shortcutsRef = useRef(shortcuts);

  // 更新 shortcuts ref
  useEffect(() => {
    shortcutsRef.current = shortcuts;
  }, [shortcuts]);

  const handleKeyDown = useCallback((event: KeyboardEvent) => {
    if (!enabled) return;

    // 忽略输入框中的快捷键（除了 Escape）
    const activeElement = document.activeElement;
    const isInputElement = activeElement instanceof HTMLInputElement ||
                          activeElement instanceof HTMLTextAreaElement;

    if (isInputElement && event.key !== 'Escape') {
      return;
    }

    // 查找匹配的快捷键
    for (const shortcut of shortcutsRef.current) {
      const keyMatch = event.key.toLowerCase() === shortcut.key.toLowerCase() ||
                      event.key === shortcut.key;

      const ctrlMatch = shortcut.ctrl ? (event.ctrlKey || event.metaKey) : !event.ctrlKey && !event.metaKey;
      const shiftMatch = shortcut.shift ? event.shiftKey : !event.shiftKey;
      const altMatch = shortcut.alt ? event.altKey : !event.altKey;

      if (keyMatch && ctrlMatch && shiftMatch && altMatch) {
        if (shortcut.preventDefault !== false) {
          event.preventDefault();
        }
        shortcut.action();
        return;
      }
    }
  }, [enabled]);

  useEffect(() => {
    const targetElement = target || document;
    targetElement.addEventListener('keydown', handleKeyDown as EventListener);

    return () => {
      targetElement.removeEventListener('keydown', handleKeyDown as EventListener);
    };
  }, [handleKeyDown, target]);
}

/**
 * 预定义快捷键类型
 */
export type ShortcutAction =
  | 'zoomIn'
  | 'zoomOut'
  | 'resetView'
  | 'cancelSelection'
  | 'navigateUp'
  | 'navigateDown'
  | 'navigateLeft'
  | 'navigateRight'
  | 'selectBed1'
  | 'selectBed2'
  | 'selectBed3'
  | 'selectBed4'
  | 'selectBed5'
  | 'selectBed6'
  | 'selectBed7'
  | 'selectBed8'
  | 'selectBed9'
  | 'showHelp'
  | 'toggleDrawer'
  | 'nextTab'
  | 'prevTab';

/**
 * 默认快捷键映射（中文描述）
 */
export const defaultShortcutDescriptions: Record<ShortcutAction, string> = {
  zoomIn: '放大网格',
  zoomOut: '缩小网格',
  resetView: '重置视图',
  cancelSelection: '取消选择',
  navigateUp: '向上导航',
  navigateDown: '向下导航',
  navigateLeft: '向左导航',
  navigateRight: '向右导航',
  selectBed1: '选择床位 1',
  selectBed2: '选择床位 2',
  selectBed3: '选择床位 3',
  selectBed4: '选择床位 4',
  selectBed5: '选择床位 5',
  selectBed6: '选择床位 6',
  selectBed7: '选择床位 7',
  selectBed8: '选择床位 8',
  selectBed9: '选择床位 9',
  showHelp: '显示快捷键帮助',
  toggleDrawer: '切换侧边栏',
  nextTab: '下一个标签页',
  prevTab: '上一个标签页',
};

/**
 * 格式化快捷键显示
 */
export function formatShortcut(shortcut: KeyboardShortcut): string {
  const parts: string[] = [];

  if (shortcut.ctrl) {
    parts.push('Ctrl');
  }
  if (shortcut.shift) {
    parts.push('Shift');
  }
  if (shortcut.alt) {
    parts.push('Alt');
  }

  // 格式化按键名称
  let keyName = shortcut.key.toUpperCase();
  if (shortcut.key === 'ArrowUp') keyName = '↑';
  else if (shortcut.key === 'ArrowDown') keyName = '↓';
  else if (shortcut.key === 'ArrowLeft') keyName = '←';
  else if (shortcut.key === 'ArrowRight') keyName = '→';
  else if (shortcut.key === 'Escape') keyName = 'Esc';
  else if (shortcut.key === ' ') keyName = 'Space';

  parts.push(keyName);

  return parts.join(' + ');
}

/**
 * 创建快捷键列表（用于帮助面板）
 */
export function createShortcutList(
  shortcuts: KeyboardShortcut[]
): { key: string; description: string }[] {
  return shortcuts.map(shortcut => ({
    key: formatShortcut(shortcut),
    description: shortcut.description,
  }));
}

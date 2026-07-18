/**
 * core/history.ts
 *
 * 命令栈（Patch 模式）。
 * 参考 ProseMirror history / bpmn.js CommandStack。
 *
 * 设计：
 * - 每次 apply(patches) 产生一个 Command 入栈
 * - undo 反向应用 patches（用 oldValue）
 * - redo 正向应用 patches（用 value）
 * - 栈有最大长度限制
 */

import type { Command, Patch } from './types'

export class History {
  private stack: Command[] = []
  private index = -1
  private maxLength = 100

  /** 入栈一个命令 */
  push(command: Command) {
    // 丢弃 index 之后的历史（redo 链）
    this.stack = this.stack.slice(0, this.index + 1)
    this.stack.push(command)
    if (this.stack.length > this.maxLength) {
      this.stack.shift()
    } else {
      this.index++
    }
  }

  /** 撤销：返回要反向应用的 patches，无则 null */
  undo(): Patch[] | null {
    if (this.index < 0) return null
    const cmd = this.stack[this.index]
    this.index--
    return cmd.patches
  }

  /** 重做：返回要正向应用的 patches，无则 null */
  redo(): Patch[] | null {
    if (this.index >= this.stack.length - 1) return null
    this.index++
    const cmd = this.stack[this.index]
    return cmd.patches
  }

  canUndo(): boolean {
    return this.index >= 0
  }

  canRedo(): boolean {
    return this.index < this.stack.length - 1
  }

  /** 当前栈顶命令名（用于显示） */
  currentLabel(): string | null {
    return this.index >= 0 ? this.stack[this.index].label : null
  }

  /** 清空 */
  clear() {
    this.stack = []
    this.index = -1
  }

  /** 获取历史记录（用于调试） */
  getHistory(): { commands: Command[]; index: number } {
    return { commands: [...this.stack], index: this.index }
  }
}

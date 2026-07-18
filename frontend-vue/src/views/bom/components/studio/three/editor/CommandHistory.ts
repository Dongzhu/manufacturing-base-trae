import * as THREE from 'three'
import { computed } from 'vue'
import type { Command, CommandContext, CommandHistoryAPI } from './types'

export class CommandHistory implements CommandHistoryAPI {
  private _undoStack: Command[] = []
  private _redoStack: Command[] = []
  private _maxHistorySize = 100

  public canUndo = computed(() => this._undoStack.length > 0)
  public canRedo = computed(() => this._redoStack.length > 0)
  public undoStack = computed(() => [...this._undoStack])
  public redoStack = computed(() => [...this._redoStack])

  get maxHistorySize() {
    return this._maxHistorySize
  }

  set maxHistorySize(size: number) {
    this._maxHistorySize = Math.max(1, size)
    this.trimHistory()
  }

  private context: CommandContext

  constructor(context: CommandContext) {
    this.context = context
  }

  execute(command: Command): void {
    if (!command) return

    command.execute(this.context)
    this._undoStack.push(command)
    this._redoStack = []
    this.trimHistory()
  }

  undo(): Command | null {
    const command = this._undoStack.pop()
    if (!command) return null

    command.undo(this.context)
    this._redoStack.push(command)
    return command
  }

  redo(): Command | null {
    const command = this._redoStack.pop()
    if (!command) return null

    command.redo(this.context)
    this._undoStack.push(command)
    return command
  }

  clear(): void {
    this._undoStack = []
    this._redoStack = []
  }

  private trimHistory(): void {
    while (this._undoStack.length > this._maxHistorySize) {
      this._undoStack.shift()
    }
    while (this._redoStack.length > this._maxHistorySize) {
      this._redoStack.shift()
    }
  }

  dispose(): void {
    this.clear()
  }
}

export function createCompoundCommand(
  id: string,
  name: string,
  commands: Command[]
): Command {
  return {
    id,
    name,
    execute(context) {
      for (const cmd of commands) {
        cmd.execute(context)
      }
    },
    undo(context) {
      for (let i = commands.length - 1; i >= 0; i--) {
        commands[i].undo(context)
      }
    },
    redo(context) {
      for (const cmd of commands) {
        cmd.redo(context)
      }
    },
  }
}

export class TransformCommand implements Command {
  id: string
  name = 'Transform Object'
  object: THREE.Object3D
  oldPosition: THREE.Vector3
  oldRotation: THREE.Euler
  oldScale: THREE.Vector3
  newPosition: THREE.Vector3
  newRotation: THREE.Euler
  newScale: THREE.Vector3

  constructor(
    object: THREE.Object3D,
    oldState: {
      position: THREE.Vector3
      rotation: THREE.Euler
      scale: THREE.Vector3
    }
  ) {
    this.id = `transform-${object.uuid}-${Date.now()}`
    this.object = object
    this.oldPosition = oldState.position.clone()
    this.oldRotation = oldState.rotation.clone()
    this.oldScale = oldState.scale.clone()
    this.newPosition = object.position.clone()
    this.newRotation = object.rotation.clone()
    this.newScale = object.scale.clone()
  }

  execute() {
    this.object.position.copy(this.newPosition)
    this.object.rotation.copy(this.newRotation)
    this.object.scale.copy(this.newScale)
    this.object.updateMatrix()
  }

  undo() {
    this.object.position.copy(this.oldPosition)
    this.object.rotation.copy(this.oldRotation)
    this.object.scale.copy(this.oldScale)
    this.object.updateMatrix()
  }

  redo() {
    this.execute()
  }

  updateNewState() {
    this.newPosition = this.object.position.clone()
    this.newRotation = this.object.rotation.clone()
    this.newScale = this.object.scale.clone()
  }
}

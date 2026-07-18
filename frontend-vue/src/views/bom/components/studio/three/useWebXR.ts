import { ref } from 'vue'
import * as THREE from 'three'
import { VRButton } from 'three/examples/jsm/webxr/VRButton.js'
import { XRControllerModelFactory } from 'three/examples/jsm/webxr/XRControllerModelFactory.js'

export interface XRControllerState {
  controller: THREE.Group
  grip: THREE.Group
  selecting: boolean
  selectedObject: THREE.Object3D | null
  rayLine: THREE.Line
}

export function useWebXR(
  rendererRef: { value: THREE.WebGLRenderer | null },
  sceneRef: { value: THREE.Scene | null },
  cameraRef: { value: THREE.PerspectiveCamera | null }
) {
  const vrSupported = ref(false)
  const vrActive = ref(false)
  let vrButton: HTMLElement | null = null
  const controllers: XRControllerState[] = []
  let raycaster: THREE.Raycaster | null = null
  const tempMatrix = new THREE.Matrix4()

  async function checkVRSupport(): Promise<boolean> {
    if (!navigator.xr) return false
    try {
      return await navigator.xr.isSessionSupported('immersive-vr')
    } catch {
      return false
    }
  }

  function createController(index: number): XRControllerState {
    const renderer = rendererRef.value
    const scene = sceneRef.value
    if (!renderer || !scene) throw new Error('Renderer or scene not ready')

    const controller = renderer.xr.getController(index)
    const grip = renderer.xr.getControllerGrip(index)
    const controllerModelFactory = new XRControllerModelFactory()
    grip.add(controllerModelFactory.createControllerModel(grip))
    scene.add(controller)
    scene.add(grip)

    const lineGeo = new THREE.BufferGeometry().setFromPoints([
      new THREE.Vector3(0, 0, 0),
      new THREE.Vector3(0, 0, -5),
    ])
    const lineMat = new THREE.LineBasicMaterial({ color: 0x6366f1, transparent: true, opacity: 0.6 })
    const rayLine = new THREE.Line(lineGeo, lineMat)
    rayLine.visible = false
    controller.add(rayLine)

    const state: XRControllerState = {
      controller,
      grip,
      selecting: false,
      selectedObject: null,
      rayLine,
    }

    controller.addEventListener('selectstart', () => {
      state.selecting = true
      lineMat.opacity = 1.0
      handleControllerSelect(state, true)
    })
    controller.addEventListener('selectend', () => {
      state.selecting = false
      lineMat.opacity = 0.6
      handleControllerSelect(state, false)
    })
    controller.addEventListener('connected', (event: any) => {
      controller.userData.targetRayMode = event.data.targetRayMode
      rayLine.visible = event.data.targetRayMode === 'tracked-pointer'
    })
    controller.addEventListener('disconnected', () => {
      rayLine.visible = false
    })

    return state
  }

  function handleControllerSelect(ctrl: XRControllerState, pressed: boolean) {
    if (!raycaster || !sceneRef.value) return
    if (pressed) {
      tempMatrix.identity().extractRotation(ctrl.controller.matrixWorld)
      raycaster.ray.origin.setFromMatrixPosition(ctrl.controller.matrixWorld)
      raycaster.ray.direction.set(0, 0, -1).applyMatrix4(tempMatrix)
      const targets = sceneRef.value.children.filter(c => c.userData.isBomNode)
      const intersects = raycaster.intersectObjects(targets, true)
      if (intersects.length > 0) {
        let obj: THREE.Object3D | null = intersects[0].object
        while (obj && !obj.userData.isBomNode) obj = obj.parent
        if (obj) {
          ctrl.selectedObject = obj
          ;(ctrl.rayLine.material as THREE.LineBasicMaterial).color.setHex(0x22c55e)
        }
      }
    } else {
      if (ctrl.selectedObject) {
        ;(ctrl.rayLine.material as THREE.LineBasicMaterial).color.setHex(0x6366f1)
        ctrl.selectedObject = null
      }
    }
  }

  function createVRButton(container: HTMLElement): HTMLElement | null {
    const renderer = rendererRef.value
    if (!renderer) return null

    renderer.xr.enabled = true
    vrButton = VRButton.createButton(renderer)
    vrButton.style.position = 'absolute'
    vrButton.style.bottom = '20px'
    vrButton.style.right = '20px'
    vrButton.style.zIndex = '1000'
    container.appendChild(vrButton)

    renderer.xr.addEventListener('sessionstart', () => {
      vrActive.value = true
      if (cameraRef.value) {
        cameraRef.value.position.set(0, 1.6, 5)
      }
    })
    renderer.xr.addEventListener('sessionend', () => {
      vrActive.value = false
    })

    controllers.push(createController(0))
    controllers.push(createController(1))
    raycaster = new THREE.Raycaster()

    return vrButton
  }

  function removeVRButton() {
    if (vrButton && vrButton.parentNode) {
      vrButton.parentNode.removeChild(vrButton)
    }
    vrButton = null
    const renderer = rendererRef.value
    if (renderer) renderer.xr.enabled = false
    vrActive.value = false
    for (const ctrl of controllers) {
      if (ctrl.controller.parent) ctrl.controller.removeFromParent()
      if (ctrl.grip.parent) ctrl.grip.removeFromParent()
    }
    controllers.length = 0
    raycaster = null
  }

  function dispose() {
    removeVRButton()
    controllers.forEach(ctrl => {
      ctrl.rayLine.geometry.dispose()
      ;(ctrl.rayLine.material as THREE.Material).dispose()
    })
  }

  checkVRSupport().then(supported => { vrSupported.value = supported })

  return {
    vrSupported,
    vrActive,
    controllers,
    createVRButton,
    removeVRButton,
    dispose,
  }
}

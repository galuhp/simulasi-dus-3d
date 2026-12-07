<template>
  <div class="relative w-full h-80 sm:h-96 bg-gradient-to-b from-slate-100 to-slate-200 rounded-xl overflow-hidden border border-slate-200">
    <div ref="container" class="w-full h-full"></div>
    <div class="absolute bottom-3 left-3 right-3 bg-white/90 backdrop-blur px-3 py-2 rounded-lg shadow-sm border border-slate-200 flex items-center gap-3">
      <span class="text-xs font-medium text-slate-600 whitespace-nowrap">Datar → Jadi</span>
      <input
        type="range"
        min="0"
        max="100"
        :value="foldPct"
        @input="$emit('update:foldPct', Number($event.target.value))"
        class="w-full accent-blue-600 cursor-pointer"
      />
      <span class="text-xs font-semibold text-blue-700 w-10 text-right">{{ foldPct }}%</span>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'

const props = defineProps({
  dieline: { type: Object, default: null },
  foldPct: { type: Number, default: 85 },
  materialCode: { type: String, default: 'ivory_300' },
  artworkUrl: { type: String, default: '' },
  artworkFace: { type: String, default: 'DEPAN' }
})

defineEmits(['update:foldPct'])

const container = ref(null)
let scene, camera, renderer, controls, rootGroup, animId
let hingeNodes = []
let rebuildTimer = null

function createLabelTexture(text, bgColor, artworkImg) {
  const canvas = document.createElement('canvas')
  canvas.width = 256
  canvas.height = 256
  const ctx = canvas.getContext('2d')
  ctx.fillStyle = bgColor
  ctx.fillRect(0, 0, 256, 256)
  ctx.strokeStyle = 'rgba(255,255,255,0.35)'
  ctx.lineWidth = 6
  ctx.strokeRect(8, 8, 240, 240)
  if (artworkImg) {
    ctx.drawImage(artworkImg, 24, 24, 208, 208)
  } else if (text) {
    ctx.fillStyle = '#ffffff'
    ctx.font = 'bold 34px sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(text, 128, 128)
  }
  const tex = new THREE.CanvasTexture(canvas)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function buildBox() {
  if (!scene || !props.dieline) return
  if (rootGroup) {
    scene.remove(rootGroup)
  }
  rootGroup = new THREE.Group()
  hingeNodes = []

  const isKraft = props.materialCode?.includes('kraft')
  const outerHex = isKraft ? '#b45309' : '#2563eb'
  const innerMat = new THREE.MeshStandardMaterial({
    color: 0xf8fafc,
    roughness: 0.7,
    side: THREE.FrontSide
  })

  const groupMap = new Map()

  for (const p of props.dieline.panels) {
    const pivot = new THREE.Group()
    pivot.position.set(p.offset.x, p.offset.y, 0)
    groupMap.set(p.id, { pivot, panel: p })

    // Hitung bounding box polygon lokal
    const xs = p.polygon.map((pt) => pt[0])
    const ys = p.polygon.map((pt) => pt[1])
    const minX = Math.min(...xs)
    const maxX = Math.max(...xs)
    const minY = Math.min(...ys)
    const maxY = Math.max(...ys)
    const w = maxX - minX
    const h = maxY - minY
    const cx = (minX + maxX) / 2
    const cy = (minY + maxY) / 2

    const geom = new THREE.PlaneGeometry(w, h)
    const tex = createLabelTexture(p.label, outerHex, null)
    if (props.artworkUrl && p.label === props.artworkFace) {
      const img = new Image()
      img.onload = () => {
        const artTex = createLabelTexture(p.label, outerHex, img)
        outerMesh.material.map = artTex
        outerMesh.material.needsUpdate = true
      }
      img.src = props.artworkUrl
    }
    const outerMat = new THREE.MeshStandardMaterial({
      map: tex,
      roughness: 0.55,
      side: THREE.FrontSide
    })

    const outerMesh = new THREE.Mesh(geom, outerMat)
    outerMesh.position.set(cx, cy, 0.02)
    outerMesh.castShadow = true
    outerMesh.receiveShadow = true

    const innerMesh = new THREE.Mesh(geom, innerMat)
    innerMesh.position.set(cx, cy, -0.02)
    innerMesh.rotation.y = Math.PI
    innerMesh.castShadow = true
    innerMesh.receiveShadow = true

    pivot.add(outerMesh)
    pivot.add(innerMesh)

    if (p.parent && groupMap.has(p.parent)) {
      groupMap.get(p.parent).pivot.add(pivot)
    } else {
      rootGroup.add(pivot)
    }

    if (p.engsel && p.engsel.sudutAkhir !== 0) {
      hingeNodes.push({ pivot, engsel: p.engsel })
    }
  }

  // Posisikan rootGroup di atas lantai
  rootGroup.rotation.x = -Math.PI / 2
  rootGroup.position.set(-5, 0.5, 5)
  scene.add(rootGroup)
  applyFold(props.foldPct)
}

function applyFold(pct) {
  const maxOrder = hingeNodes.reduce((m, n) => Math.max(m, n.engsel.urutan || 1), 1)
  const tGlobal = pct / 100

  for (const { pivot, engsel } of hingeNodes) {
    const order = engsel.urutan || 1
    const start = (order - 1) / maxOrder
    const span = 1 / maxOrder
    const localT = Math.min(1, Math.max(0, (tGlobal - start) / span))
    const rad = THREE.MathUtils.degToRad(engsel.sudutAkhir * localT)

    pivot.rotation.set(0, 0, 0)
    if (engsel.sumbu === 'x') pivot.rotation.x = rad
    else if (engsel.sumbu === 'y') pivot.rotation.y = rad
  }
}

function initThree() {
  const el = container.value
  if (!el) return

  scene = new THREE.Scene()
  camera = new THREE.PerspectiveCamera(45, el.clientWidth / el.clientHeight, 0.1, 1000)
  camera.position.set(22, 24, 32)

  renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true })
  renderer.setSize(el.clientWidth, el.clientHeight)
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  renderer.shadowMap.enabled = true
  renderer.shadowMap.type = THREE.PCFSoftShadowMap
  el.appendChild(renderer.domElement)

  controls = new OrbitControls(camera, renderer.domElement)
  controls.enableDamping = true

  const ambient = new THREE.AmbientLight(0xffffff, 0.75)
  scene.add(ambient)

  const dirLight = new THREE.DirectionalLight(0xffffff, 1.1)
  dirLight.position.set(18, 35, 22)
  dirLight.castShadow = true
  dirLight.shadow.mapSize.width = 1024
  dirLight.shadow.mapSize.height = 1024
  scene.add(dirLight)

  const floorGeo = new THREE.PlaneGeometry(120, 120)
  const floorMat = new THREE.ShadowMaterial({ opacity: 0.16 })
  const floor = new THREE.Mesh(floorGeo, floorMat)
  floor.rotation.x = -Math.PI / 2
  floor.position.y = -0.1
  floor.receiveShadow = true
  scene.add(floor)

  buildBox()

  const animate = () => {
    animId = requestAnimationFrame(animate)
    controls.update()
    renderer.render(scene, camera)
  }
  animate()
}

watch(
  () => [props.dieline, props.materialCode, props.artworkUrl, props.artworkFace],
  () => {
    clearTimeout(rebuildTimer)
    rebuildTimer = setTimeout(() => {
      buildBox()
    }, 150)
  }
)

watch(
  () => props.foldPct,
  (val) => {
    applyFold(val)
  }
)

onMounted(() => {
  initThree()
})

onBeforeUnmount(() => {
  cancelAnimationFrame(animId)
  clearTimeout(rebuildTimer)
  renderer?.dispose()
})
</script>

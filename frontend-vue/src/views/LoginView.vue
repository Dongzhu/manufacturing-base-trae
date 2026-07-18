<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useMessage } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const auth = useAuthStore()

const loading = ref(false)
const form = ref({ username: 'admin', password: 'admin123' })
const sessionExpired = route.query.expired === '1'
const permissionsStale = route.query.reason === 'permissions_stale'
const focusedField = ref<string | null>(null)
const cardVisible = ref(false)
const canvasRef = ref<HTMLCanvasElement | null>(null)

let animFrameId = 0
let resizeHandler: (() => void) | null = null
let W = 0, H = 0
let time = 0
let canvas: HTMLCanvasElement
let ctx: CanvasRenderingContext2D

interface Station {
  nx: number; ny: number; color: string; icon: string; label: string
}
interface Packet { ci: number; t: number; speed: number }
interface Gear { x: number; y: number; r: number; teeth: number; speed: number; angle: number }

const STATIONS: Station[] = [
  { nx: 0.06, ny: 0.28, color: '#165DFF', icon: '\u{1F6D2}', label: '\u91C7\u8D2D' },
  { nx: 0.17, ny: 0.62, color: '#FF7D00', icon: '\u{1F50D}', label: '\u6765\u6599\u68C0' },
  { nx: 0.28, ny: 0.30, color: '#00B42A', icon: '\u2699\uFE0F', label: '\u751F\u4EA7' },
  { nx: 0.39, ny: 0.64, color: '#F7BA1E', icon: '\u{1F50E}', label: '\u6210\u54C1\u68C0' },
  { nx: 0.50, ny: 0.28, color: '#F77234', icon: '\u{1F4E4}', label: '\u51FA\u5E93' },
  { nx: 0.61, ny: 0.62, color: '#722ED1', icon: '\u{1F69A}', label: '\u53D1\u8D27' },
  { nx: 0.72, ny: 0.30, color: '#9FDB1D', icon: '\u{1F527}', label: '\u5B89\u88C5' },
  { nx: 0.83, ny: 0.60, color: '#0FC6C2', icon: '\u2705', label: '\u9A8C\u6536' },
  { nx: 0.91, ny: 0.34, color: '#3491FA', icon: '\u{1F4E5}', label: '\u7B7E\u6536' },
  { nx: 0.97, ny: 0.60, color: '#D91AD9', icon: '\u{1F3DB}\uFE0F', label: '\u8D44\u4EA7' },
]

let packets: Packet[] = []
let gears: Gear[] = []

function initFactoryScene() {
  const el = canvasRef.value
  if (!el) return
  const g = el.getContext('2d')
  if (!g) return
  canvas = el
  ctx = g

  function resize() {
    W = window.innerWidth
    H = window.innerHeight
    const dpr = devicePixelRatio
    canvas.width = W * dpr
    canvas.height = H * dpr
    canvas.style.width = W + 'px'
    canvas.style.height = H + 'px'
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  }
  resize()
  resizeHandler = resize
  window.addEventListener('resize', resizeHandler)

  packets = []
  for (let i = 0; i < STATIONS.length - 1; i++) {
    const n = 3 + Math.floor(Math.random() * 2)
    for (let j = 0; j < n; j++) {
      packets.push({
        ci: i,
        t: Math.random(),
        speed: 0.0012 + Math.random() * 0.002,
      })
    }
  }

  gears = [
    { x: 0.12, y: 0.14, r: 28, teeth: 8, speed: 0.006, angle: 0 },
    { x: 0.15, y: 0.20, r: 18, teeth: 6, speed: -0.009, angle: 0.3 },
    { x: 0.44, y: 0.12, r: 32, teeth: 10, speed: 0.004, angle: 0 },
    { x: 0.48, y: 0.18, r: 16, teeth: 6, speed: -0.007, angle: 0.5 },
    { x: 0.78, y: 0.14, r: 24, teeth: 8, speed: 0.005, angle: 0.2 },
    { x: 0.81, y: 0.19, r: 15, teeth: 6, speed: -0.008, angle: 0.7 },
    { x: 0.25, y: 0.86, r: 22, teeth: 7, speed: 0.005, angle: 0 },
    { x: 0.55, y: 0.88, r: 26, teeth: 8, speed: -0.004, angle: 0.4 },
    { x: 0.85, y: 0.86, r: 20, teeth: 7, speed: 0.006, angle: 0.1 },
  ]

  function drawGrid() {
    const step = 50
    ctx.strokeStyle = 'rgba(0, 212, 255, 0.025)'
    ctx.lineWidth = 0.5
    for (let x = 0; x <= W; x += step) {
      ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, H); ctx.stroke()
    }
    for (let y = 0; y <= H; y += step) {
      ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(W, y); ctx.stroke()
    }
  }

  function getCP(i: number) {
    const s = STATIONS[i], e = STATIONS[i + 1]
    const sx = s.nx * W, sy = s.ny * H, ex = e.nx * W, ey = e.ny * H
    return { sx, sy, cpx: (sx + ex) / 2, cpy: (sy + ey) / 2, ex, ey }
  }

  function tracePath(i: number) {
    const { sx, sy, cpx, cpy, ex, ey } = getCP(i)
    ctx.moveTo(sx, sy)
    ctx.quadraticCurveTo(cpx, cpy, ex, ey)
  }

  function drawPaths() {
    for (let i = 0; i < STATIONS.length - 1; i++) {
      ctx.beginPath()
      tracePath(i)
      ctx.strokeStyle = 'rgba(0, 212, 255, 0.06)'
      ctx.lineWidth = 6
      ctx.setLineDash([])
      ctx.stroke()

      ctx.beginPath()
      tracePath(i)
      ctx.strokeStyle = 'rgba(0, 212, 255, 0.12)'
      ctx.lineWidth = 1.5
      ctx.setLineDash([8, 6])
      ctx.lineDashOffset = -time * 0.4
      ctx.stroke()
      ctx.setLineDash([])
    }
  }

  function drawStations() {
    for (let i = 0; i < STATIONS.length; i++) {
      const s = STATIONS[i]
      const x = s.nx * W, y = s.ny * H
      const phase = time * 0.025 + i * 0.7

      const pr = 26 + Math.sin(phase) * 4
      const grad = ctx.createRadialGradient(x, y, 0, x, y, pr * 2.2)
      grad.addColorStop(0, s.color + '18')
      grad.addColorStop(1, 'transparent')
      ctx.fillStyle = grad
      ctx.beginPath()
      ctx.arc(x, y, pr * 2.2, 0, Math.PI * 2)
      ctx.fill()

      const rr = 20 + Math.sin(phase) * 3
      ctx.beginPath()
      ctx.arc(x, y, rr, 0, Math.PI * 2)
      ctx.fillStyle = 'rgba(6, 10, 20, 0.85)'
      ctx.fill()
      ctx.strokeStyle = s.color + '50'
      ctx.lineWidth = 1.5
      ctx.stroke()

      const ar = rr + 6 + Math.sin(phase * 1.3) * 2
      ctx.beginPath()
      ctx.arc(x, y, ar, 0, Math.PI * 2)
      ctx.strokeStyle = s.color + '15'
      ctx.lineWidth = 1
      ctx.stroke()

      ctx.font = '15px sans-serif'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillText(s.icon, x, y - 1)

      ctx.font = '600 10px system-ui, sans-serif'
      ctx.fillStyle = s.color + 'BB'
      ctx.textBaseline = 'top'
      ctx.fillText(s.label, x, y + rr + 8)
    }
  }

  function drawGearShape(g: Gear) {
    const x = g.x * W, y = g.y * H, r = g.r, t = g.teeth, td = r * 0.22
    g.angle += g.speed

    ctx.save()
    ctx.translate(x, y)
    ctx.rotate(g.angle)
    ctx.beginPath()
    for (let i = 0; i < t; i++) {
      const ba = (Math.PI * 2 * i) / t
      const hw = Math.PI / t * 0.5
      const a1 = ba - hw, a2 = ba + hw
      const a3 = ba + Math.PI / t - hw * 0.4
      const a4 = ba + Math.PI / t + hw * 0.4
      if (i === 0) ctx.moveTo(Math.cos(a1) * r, Math.sin(a1) * r)
      else ctx.lineTo(Math.cos(a1) * r, Math.sin(a1) * r)
      ctx.lineTo(Math.cos(a2) * (r + td), Math.sin(a2) * (r + td))
      ctx.lineTo(Math.cos(a3) * (r + td), Math.sin(a3) * (r + td))
      ctx.lineTo(Math.cos(a4) * r, Math.sin(a4) * r)
    }
    ctx.closePath()
    ctx.strokeStyle = 'rgba(0, 212, 255, 0.06)'
    ctx.lineWidth = 1
    ctx.stroke()

    ctx.beginPath()
    ctx.arc(0, 0, r * 0.3, 0, Math.PI * 2)
    ctx.strokeStyle = 'rgba(0, 212, 255, 0.05)'
    ctx.stroke()
    ctx.restore()
  }

  function drawGears() {
    for (const g of gears) drawGearShape(g)
  }

  function drawPackets() {
    for (const p of packets) {
      p.t += p.speed
      if (p.t > 1) { p.t -= 1; p.speed = 0.0012 + Math.random() * 0.002 }

      const { sx, sy, cpx, cpy, ex, ey } = getCP(p.ci)
      const mt = 1 - p.t
      const px = mt * mt * sx + 2 * mt * p.t * cpx + p.t * p.t * ex
      const py = mt * mt * sy + 2 * mt * p.t * cpy + p.t * p.t * ey

      const c1 = STATIONS[p.ci].color, c2 = STATIONS[p.ci + 1].color

      const tg = ctx.createRadialGradient(px, py, 0, px, py, 10)
      tg.addColorStop(0, 'rgba(255,255,255,0.7)')
      tg.addColorStop(0.3, c1 + '88')
      tg.addColorStop(1, 'transparent')
      ctx.fillStyle = tg
      ctx.beginPath()
      ctx.arc(px, py, 10, 0, Math.PI * 2)
      ctx.fill()

      ctx.beginPath()
      ctx.arc(px, py, 2, 0, Math.PI * 2)
      ctx.fillStyle = '#fff'
      ctx.fill()

      if (p.t > 0.04) {
        const bt = p.t - 0.04
        const bmt = 1 - bt
        const bx = bmt * bmt * sx + 2 * bmt * bt * cpx + bt * bt * ex
        const by = bmt * bmt * sy + 2 * bmt * bt * cpy + bt * bt * ey
        const bg = ctx.createRadialGradient(bx, by, 0, bx, by, 5)
        bg.addColorStop(0, c2 + '30')
        bg.addColorStop(1, 'transparent')
        ctx.fillStyle = bg
        ctx.beginPath()
        ctx.arc(bx, by, 5, 0, Math.PI * 2)
        ctx.fill()
      }
    }
  }

  function drawScanLine() {
    const period = 500
    const t = (time % period) / period
    const y = t * (H + 80) - 40
    const grad = ctx.createLinearGradient(0, y - 25, 0, y + 25)
    grad.addColorStop(0, 'transparent')
    grad.addColorStop(0.5, 'rgba(0, 212, 255, 0.025)')
    grad.addColorStop(1, 'transparent')
    ctx.fillStyle = grad
    ctx.fillRect(0, y - 25, W, 50)
  }

  function drawPulseWaves() {
    for (let i = 0; i < STATIONS.length; i++) {
      const s = STATIONS[i]
      const x = s.nx * W, y = s.ny * H
      const cycle = 180
      const phase = ((time + i * 35) % cycle) / cycle
      if (phase < 0.55) {
        const r = 22 + phase * 70
        const a = (1 - phase / 0.55) * 0.1
        ctx.beginPath()
        ctx.arc(x, y, r, 0, Math.PI * 2)
        ctx.strokeStyle = s.color + Math.round(a * 255).toString(16).padStart(2, '0')
        ctx.lineWidth = 1
        ctx.stroke()
      }
    }
  }

  function draw() {
    time++
    ctx.clearRect(0, 0, W, H)
    drawGrid()
    drawGears()
    drawPaths()
    drawPackets()
    drawPulseWaves()
    drawStations()
    drawScanLine()
    animFrameId = requestAnimationFrame(draw)
  }
  draw()
}

async function goDashboard() {
  const redirect = route.query.redirect as string | undefined
  if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && redirect !== '/login') {
    await router.replace(redirect)
  } else {
    await router.replace({ name: 'dashboard' })
  }
}

async function handleLogin() {
  loading.value = true
  try {
    await auth.login(form.value.username, form.value.password)
    message.success('登录成功')
    await goDashboard()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '登录失败，请确认数据库与后端服务已启动')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  initFactoryScene()
  requestAnimationFrame(() => { cardVisible.value = true })
  if (auth.isLoggedIn) {
    goDashboard()
  }
})

onUnmounted(() => {
  cancelAnimationFrame(animFrameId)
  if (resizeHandler) {
    window.removeEventListener('resize', resizeHandler)
  }
})
</script>

<template>
  <div class="login-page">
    <canvas ref="canvasRef" class="particle-canvas" aria-hidden="true" />

    <div class="ambient-orb orb-1" aria-hidden="true" />
    <div class="ambient-orb orb-2" aria-hidden="true" />
    <div class="ambient-orb orb-3" aria-hidden="true" />

    <div class="login-card-wrapper" :class="{ visible: cardVisible }">
      <div class="card-glow" aria-hidden="true" />
      <div class="login-card">
        <div class="card-border-anim" aria-hidden="true" />

        <div class="login-header">
          <div class="logo-container">
            <div class="logo-ring" />
            <div class="logo-icon">
              <svg viewBox="0 0 48 48" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M8 38V18L24 8L40 18V38" stroke="url(#logoGrad)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
                <path d="M16 38V26H32V38" stroke="url(#logoGrad)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
                <path d="M24 8V4" stroke="url(#logoGrad)" stroke-width="2.5" stroke-linecap="round"/>
                <circle cx="24" cy="22" r="3" fill="url(#logoGrad)"/>
                <defs>
                  <linearGradient id="logoGrad" x1="8" y1="4" x2="40" y2="38">
                    <stop stop-color="#00D4FF"/>
                    <stop offset="1" stop-color="#7B2FBE"/>
                  </linearGradient>
                </defs>
              </svg>
            </div>
          </div>
          <h1 class="login-title">智造全链路管控系统</h1>
          <p class="login-subtitle">智能制造 · 全链路追溯 · 多端协同</p>
          <div class="title-divider">
            <span class="divider-line" />
            <span class="divider-dot" />
            <span class="divider-line" />
          </div>
        </div>

        <div v-if="sessionExpired || permissionsStale" class="alert-bar" :class="sessionExpired ? 'alert-warning' : 'alert-info'">
          <span class="alert-icon">{{ sessionExpired ? '⚠' : 'ℹ' }}</span>
          <span>{{ sessionExpired ? '登录已过期，请重新登录' : '您的权限已变更，请重新登录以使新权限生效' }}</span>
        </div>

        <form class="login-form" @submit.prevent="handleLogin">
          <div class="input-group" :class="{ focused: focusedField === 'username' }">
            <label class="input-label">用户名</label>
            <div class="input-wrapper">
              <svg class="input-icon" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">
                <circle cx="10" cy="7" r="4" stroke="currentColor" stroke-width="1.5"/>
                <path d="M3 17c0-3.3 3.1-6 7-6s7 2.7 7 6" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
              </svg>
              <input
                v-model="form.username"
                type="text"
                placeholder="请输入用户名"
                autocomplete="username"
                class="login-input"
                @focus="focusedField = 'username'"
                @blur="focusedField = null"
              />
            </div>
          </div>

          <div class="input-group" :class="{ focused: focusedField === 'password' }">
            <label class="input-label">密码</label>
            <div class="input-wrapper">
              <svg class="input-icon" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">
                <rect x="4" y="9" width="12" height="8" rx="2" stroke="currentColor" stroke-width="1.5"/>
                <path d="M6 9V6a4 4 0 018 0v3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
              </svg>
              <input
                v-model="form.password"
                type="password"
                placeholder="请输入密码"
                autocomplete="current-password"
                class="login-input"
                @focus="focusedField = 'password'"
                @blur="focusedField = null"
                @keyup.enter="handleLogin"
              />
            </div>
          </div>

          <button
            type="submit"
            class="login-btn"
            :class="{ loading }"
            :disabled="loading"
          >
            <span class="btn-content">
              <span v-if="!loading" class="btn-text">登 录</span>
              <span v-else class="btn-loader">
                <span class="loader-ring" />
                <span class="loader-text">验证中...</span>
              </span>
            </span>
            <span class="btn-shimmer" aria-hidden="true" />
          </button>
        </form>

        <div class="login-footer">
          <p class="footer-hint">默认账号：admin / admin123</p>
          <p class="footer-hint footer-sub">请先启动数据库与后端服务，并完成数据迁移</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100dvh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  position: relative;
  overflow: hidden;
  background: #060a14;
}

.particle-canvas {
  position: absolute;
  inset: 0;
  z-index: 0;
}

.ambient-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.35;
  z-index: 0;
  pointer-events: none;
}
.orb-1 {
  width: 500px;
  height: 500px;
  background: radial-gradient(circle, #00D4FF 0%, transparent 70%);
  top: -10%;
  left: -5%;
  animation: orbFloat1 12s ease-in-out infinite alternate;
}
.orb-2 {
  width: 400px;
  height: 400px;
  background: radial-gradient(circle, #7B2FBE 0%, transparent 70%);
  bottom: -10%;
  right: -5%;
  animation: orbFloat2 14s ease-in-out infinite alternate;
}
.orb-3 {
  width: 300px;
  height: 300px;
  background: radial-gradient(circle, #FFD700 0%, transparent 70%);
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  opacity: 0.08;
  animation: orbFloat3 10s ease-in-out infinite alternate;
}

@keyframes orbFloat1 {
  0% { transform: translate(0, 0) scale(1); }
  100% { transform: translate(60px, 40px) scale(1.1); }
}
@keyframes orbFloat2 {
  0% { transform: translate(0, 0) scale(1); }
  100% { transform: translate(-40px, -60px) scale(1.15); }
}
@keyframes orbFloat3 {
  0% { transform: translate(-50%, -50%) scale(1); }
  100% { transform: translate(-50%, -50%) scale(1.3); }
}

.login-card-wrapper {
  position: relative;
  z-index: 1;
  width: min(100% - 32px, 440px);
  opacity: 0;
  transform: translateY(24px) scale(0.97);
  transition: opacity 0.6s cubic-bezier(0.16, 1, 0.3, 1), transform 0.6s cubic-bezier(0.16, 1, 0.3, 1);
}
.login-card-wrapper.visible {
  opacity: 1;
  transform: translateY(0) scale(1);
}

.card-glow {
  position: absolute;
  inset: -1px;
  border-radius: 20px;
  background: linear-gradient(135deg, rgba(0, 212, 255, 0.15), rgba(123, 47, 190, 0.1), rgba(0, 212, 255, 0.05));
  filter: blur(1px);
  z-index: -1;
  animation: glowPulse 4s ease-in-out infinite alternate;
}
@keyframes glowPulse {
  0% { opacity: 0.5; }
  100% { opacity: 1; }
}

.login-card {
  position: relative;
  background: rgba(10, 16, 30, 0.75);
  backdrop-filter: blur(24px) saturate(1.4);
  -webkit-backdrop-filter: blur(24px) saturate(1.4);
  border: 1px solid rgba(0, 212, 255, 0.12);
  border-radius: 18px;
  padding: 40px 36px 32px;
  overflow: hidden;
}

.card-border-anim {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, transparent, #00D4FF, #7B2FBE, transparent);
  animation: borderScan 3s linear infinite;
}
@keyframes borderScan {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

.login-header {
  text-align: center;
  margin-bottom: 32px;
}

.logo-container {
  position: relative;
  width: 72px;
  height: 72px;
  margin: 0 auto 20px;
}
.logo-ring {
  position: absolute;
  inset: -4px;
  border-radius: 50%;
  border: 1.5px solid transparent;
  border-top-color: #00D4FF;
  border-right-color: rgba(123, 47, 190, 0.4);
  animation: ringSpin 6s linear infinite;
}
@keyframes ringSpin {
  to { transform: rotate(360deg); }
}
.logo-icon {
  width: 72px;
  height: 72px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 212, 255, 0.06);
  border-radius: 50%;
  border: 1px solid rgba(0, 212, 255, 0.15);
}
.logo-icon svg {
  width: 36px;
  height: 36px;
}

.login-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 1px;
  background: linear-gradient(135deg, #e0e8ff 0%, #00D4FF 50%, #a78bfa 100%);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  line-height: 1.4;
}

.login-subtitle {
  margin: 8px 0 0;
  color: rgba(160, 180, 220, 0.7);
  font-size: 13px;
  letter-spacing: 2px;
}

.title-divider {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 16px;
}
.divider-line {
  flex: 1;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(0, 212, 255, 0.3), transparent);
}
.divider-dot {
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: #00D4FF;
  box-shadow: 0 0 6px #00D4FF;
}

.alert-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: 10px;
  font-size: 13px;
  margin-bottom: 20px;
  animation: alertSlide 0.3s ease-out;
}
@keyframes alertSlide {
  from { opacity: 0; transform: translateY(-8px); }
  to { opacity: 1; transform: translateY(0); }
}
.alert-warning {
  background: rgba(255, 171, 0, 0.1);
  border: 1px solid rgba(255, 171, 0, 0.25);
  color: #ffcb4d;
}
.alert-info {
  background: rgba(0, 212, 255, 0.08);
  border: 1px solid rgba(0, 212, 255, 0.2);
  color: #7dd8f0;
}
.alert-icon {
  font-size: 15px;
  flex-shrink: 0;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.input-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.input-label {
  font-size: 12px;
  font-weight: 600;
  color: rgba(160, 180, 220, 0.6);
  text-transform: uppercase;
  letter-spacing: 1.5px;
  transition: color 0.3s;
}
.input-group.focused .input-label {
  color: #00D4FF;
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}
.input-icon {
  position: absolute;
  left: 14px;
  width: 18px;
  height: 18px;
  color: rgba(160, 180, 220, 0.4);
  transition: color 0.3s;
  pointer-events: none;
}
.input-group.focused .input-icon {
  color: #00D4FF;
}

.login-input {
  width: 100%;
  padding: 14px 14px 14px 44px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  color: #e0e8ff;
  font-size: 15px;
  outline: none;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
  box-sizing: border-box;
}
.login-input::placeholder {
  color: rgba(160, 180, 220, 0.3);
}
.login-input:hover {
  border-color: rgba(0, 212, 255, 0.2);
  background: rgba(255, 255, 255, 0.06);
}
.login-input:focus {
  border-color: rgba(0, 212, 255, 0.5);
  background: rgba(0, 212, 255, 0.04);
  box-shadow: 0 0 0 3px rgba(0, 212, 255, 0.08), 0 0 20px rgba(0, 212, 255, 0.06);
}

.login-btn {
  position: relative;
  margin-top: 8px;
  padding: 15px;
  border: none;
  border-radius: 12px;
  background: linear-gradient(135deg, #00B4D8 0%, #0077B6 40%, #7B2FBE 100%);
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 4px;
  cursor: pointer;
  overflow: hidden;
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
  box-shadow: 0 4px 20px rgba(0, 180, 216, 0.25), 0 0 40px rgba(0, 180, 216, 0.08);
}
.login-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 8px 30px rgba(0, 180, 216, 0.35), 0 0 60px rgba(0, 180, 216, 0.12);
}
.login-btn:active:not(:disabled) {
  transform: translateY(0);
}
.login-btn:disabled {
  opacity: 0.85;
  cursor: not-allowed;
}

.btn-shimmer {
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.12), transparent);
  animation: shimmer 3s ease-in-out infinite;
}
@keyframes shimmer {
  0% { left: -100%; }
  50%, 100% { left: 100%; }
}

.btn-content {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
.btn-text {
  display: block;
}

.btn-loader {
  display: flex;
  align-items: center;
  gap: 10px;
}
.loader-ring {
  width: 18px;
  height: 18px;
  border: 2px solid rgba(255, 255, 255, 0.2);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to { transform: rotate(360deg); }
}
.loader-text {
  font-size: 14px;
  letter-spacing: 2px;
}

.login-footer {
  text-align: center;
  margin-top: 24px;
}
.footer-hint {
  margin: 0;
  font-size: 12px;
  color: rgba(160, 180, 220, 0.45);
  line-height: 1.6;
}
.footer-sub {
  margin-top: 4px;
  font-size: 11px;
  color: rgba(160, 180, 220, 0.3);
}

@media (max-width: 480px) {
  .login-card {
    padding: 32px 24px 24px;
  }
  .login-title {
    font-size: 19px;
  }
  .logo-container {
    width: 60px;
    height: 60px;
  }
  .logo-icon {
    width: 60px;
    height: 60px;
  }
  .logo-icon svg {
    width: 30px;
    height: 30px;
  }
}
</style>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

const props = defineProps<{ enabled: boolean; label: string }>()
const viewport = ref<HTMLElement>()
const content = ref<HTMLElement>()
const zoom = ref(1)
const width = ref(0)
const height = ref(0)
const dragging = ref(false)
const minZoom = 0.15
const maxZoom = 2.5
let observer: ResizeObserver | undefined
let drag: { id: number; x: number; y: number; left: number; top: number } | undefined
const canvasStyle = computed(() => ({ width: `${width.value * zoom.value}px`, height: `${height.value * zoom.value}px` }))

async function setZoom(value: number, anchor?: { x: number; y: number }) {
  const el = viewport.value
  if (!el) return
  const point = anchor ?? { x: el.clientWidth / 2, y: el.clientHeight / 2 }
  const x = (el.scrollLeft + point.x) / zoom.value
  const y = (el.scrollTop + point.y) / zoom.value
  zoom.value = Math.max(minZoom, Math.min(maxZoom, value))
  await nextTick()
  el.scrollLeft = x * zoom.value - point.x
  el.scrollTop = y * zoom.value - point.y
}
async function fit() {
  const el = viewport.value
  if (!el || !width.value || !height.value) return
  await setZoom(Math.min(1, (el.clientWidth - 24) / width.value, (el.clientHeight - 24) / height.value))
  el.scrollTo(0, 0)
}
function wheel(event: WheelEvent) {
  if (!event.ctrlKey && !event.metaKey) return
  event.preventDefault()
  const rect = viewport.value!.getBoundingClientRect()
  void setZoom(zoom.value * Math.exp(-event.deltaY * 0.002), { x: event.clientX - rect.left, y: event.clientY - rect.top })
}
function startDrag(event: PointerEvent) {
  // Touch keeps native scrolling and browser pinch zoom accessible.
  if (event.pointerType !== 'mouse' || event.button !== 0) return
  const el = viewport.value!
  drag = { id: event.pointerId, x: event.clientX, y: event.clientY, left: el.scrollLeft, top: el.scrollTop }
  el.setPointerCapture(event.pointerId)
  dragging.value = true
}
function moveDrag(event: PointerEvent) {
  if (!drag || drag.id !== event.pointerId) return
  viewport.value!.scrollLeft = drag.left - (event.clientX - drag.x)
  viewport.value!.scrollTop = drag.top - (event.clientY - drag.y)
}
function endDrag() { drag = undefined; dragging.value = false }
function keydown(event: KeyboardEvent) {
  if (event.ctrlKey || event.metaKey || event.altKey) return
  if (['+', '=', '-', '0'].includes(event.key)) {
    event.preventDefault()
    void setZoom(event.key === '0' ? 1 : zoom.value + (event.key === '-' ? -0.15 : 0.15))
  }
}
onMounted(() => {
  if (!props.enabled) return
  observer = new ResizeObserver(() => {
    if (!content.value) return
    width.value = content.value.offsetWidth
    height.value = content.value.offsetHeight
  })
  if (content.value) observer.observe(content.value)
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div v-if="!enabled" class="bracket-scroll-container"><slot /></div>
  <div v-else class="bracket-viewer">
    <div class="viewer-toolbar no-print" dir="rtl">
      <div class="viewer-caption"><strong>کاوش جدول</strong><span>جدول را بکشید؛ برای خواندن نام‌ها بزرگ‌نمایی کنید.</span></div>
      <div class="viewer-controls" role="group" aria-label="بزرگ‌نمایی جدول">
        <button type="button" aria-label="کوچک‌نمایی جدول" title="کوچک‌نمایی (−)" :disabled="zoom <= minZoom" @click="setZoom(zoom - 0.15)">−</button>
        <button type="button" class="zoom-value" aria-label="بازگشت به بزرگ‌نمایی صد درصد" title="اندازه واقعی (0)" @click="setZoom(1)">{{ Math.round(zoom * 100).toLocaleString('fa-IR') }}٪</button>
        <button type="button" aria-label="بزرگ‌نمایی جدول" title="بزرگ‌نمایی (+)" :disabled="zoom >= maxZoom" @click="setZoom(zoom + 0.15)">+</button>
        <button type="button" class="fit-button" @click="fit">نمایش کل جدول</button>
      </div>
    </div>
    <div ref="viewport" class="viewer-viewport" :class="{ dragging }" dir="ltr" tabindex="0" role="region" :aria-label="label + '؛ حرکت با کلیدهای جهت و بزرگ‌نمایی با مثبت و منفی'" @wheel="wheel" @keydown="keydown" @pointerdown="startDrag" @pointermove="moveDrag" @pointerup="endDrag" @pointercancel="endDrag" @lostpointercapture="endDrag">
      <div class="viewer-canvas" :style="canvasStyle">
        <div ref="content" class="viewer-content" :style="{ transform: `scale(${zoom})` }"><slot /></div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bracket-viewer{min-width:0}
.viewer-toolbar{display:flex;align-items:center;justify-content:space-between;gap:16px;flex-wrap:wrap;padding:14px 16px;border-block:1px solid #e2e8f0;background:#f8fafc;color:#334155}
.viewer-caption{display:flex;flex-direction:column;gap:3px}.viewer-caption strong{font-size:13px}.viewer-caption span{font-size:11px;color:#64748b}
.viewer-controls{display:flex;align-items:center;gap:5px;flex-wrap:wrap}
.viewer-controls button{min-width:42px;min-height:42px;border:1px solid #d5e2e2;border-radius:10px;background:#fff;color:#0f655d;font-size:22px;cursor:pointer}
.viewer-controls .zoom-value{min-width:68px;font-size:13px;font-variant-numeric:tabular-nums}.viewer-controls .fit-button{padding:0 12px;font-size:12px;font-weight:700;margin-inline-start:5px}
.viewer-controls button:hover{background:#eaf5f1}.viewer-controls button:disabled{opacity:.35;cursor:default}
.viewer-controls button:focus-visible,.viewer-viewport:focus-visible{outline:3px solid #40a990;outline-offset:-3px}
.viewer-viewport{height:clamp(300px,62vh,720px);overflow:auto;position:relative;isolation:isolate;cursor:grab;overscroll-behavior-x:contain;background:radial-gradient(#cbd5e1 .8px,transparent .8px) 0 0 / 16px 16px,#f1f5f9;scrollbar-gutter:stable}
.viewer-viewport.dragging{cursor:grabbing;user-select:none}
.viewer-canvas{position:relative;min-width:1px;min-height:1px}
.viewer-content{position:absolute;top:0;left:0;width:max-content;transform-origin:top left;padding:20px;background:white}
@media(max-width:640px){.viewer-toolbar{padding:12px;gap:10px}.viewer-controls{width:100%;justify-content:center}.viewer-caption span{font-size:10px}.viewer-viewport{height:55vh;min-height:300px}}
@media print{.viewer-toolbar{display:none!important}.viewer-viewport,.viewer-canvas,.viewer-content{display:contents!important;transform:none!important;width:auto!important;height:auto!important;overflow:visible!important;padding:0!important}}
</style>

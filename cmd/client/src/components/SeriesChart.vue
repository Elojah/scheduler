<script setup lang="ts">
import { computed } from 'vue'
import type { ChartData, ChartOptions, Plugin } from 'chart.js'
import Chart from 'primevue/chart'
import type { Series } from '@/api'
import { number, time } from '@/format'

export type Line = { label: string; color: string; negative?: string; series?: Series }

const props = defineProps<{ title: string; lines: Line[]; from: string; to: string; now: number; dark: boolean; digits?: number }>()

const shown = computed(() => props.lines.filter((l) => l.series))
const unit = computed(() => shown.value[0]?.series?.unit ?? '')
const ink = computed(() => (props.dark ? { text: '#9c9c9c', grid: '#333333', surface: '#18181b' } : { text: '#666666', grid: '#e8e8e8', surface: '#ffffff' }))

// data holds each point as a step from its start to its end, a gap between two that do not touch.
const data = computed<ChartData<'line'>>(() => ({
  datasets: shown.value.map((l) => {
    const points = l.series!.points
    return {
      label: l.label,
      data: points.flatMap((p, i) => {
        const end = Date.parse(p.end)
        const next = points[i + 1]
        const step: { x: number; y: number }[] = [{ x: Date.parse(p.start), y: p.value }]
        if (!next || Date.parse(next.start) !== end) {
          step.push({ x: end, y: p.value }, { x: end, y: NaN })
        }
        return step
      }),
      stepped: 'before' as const,
      borderColor: l.color,
      backgroundColor: l.color,
      segment: l.negative ? { borderColor: (c) => ((c.p0.parsed.y ?? 0) < 0 ? l.negative : undefined) } : undefined,
      borderWidth: 2,
      pointRadius: 0,
      pointHoverRadius: 4,
      pointHoverBorderWidth: 2,
      pointHoverBorderColor: ink.value.surface
    }
  })
}))

const options = computed<ChartOptions<'line'>>(() => {
  const from = Date.parse(props.from)
  const to = Date.parse(props.to)
  const { text, grid } = ink.value
  return {
    animation: false,
    maintainAspectRatio: false,
    interaction: { mode: 'index', axis: 'x', intersect: false },
    scales: {
      x: {
        type: 'linear',
        min: from,
        max: to,
        // Every 3 hours elapsed, 6 on a phone: a linear axis would round milliseconds.
        afterBuildTicks: (axis) => {
          const step = axis.chart.width < 500 ? 21_600_000 : 10_800_000
          axis.ticks = Array.from({ length: Math.floor((to - from) / step) + 1 }, (_, i) => ({ value: from + i * step }))
        },
        ticks: { color: text, maxRotation: 0, callback: (v) => time(Number(v)) },
        grid: { display: false },
        border: { color: grid }
      },
      y: {
        ticks: { color: text, maxTicksLimit: 6, callback: (v) => number(Number(v)) },
        grid: { color: grid },
        border: { display: false }
      }
    },
    plugins: {
      legend: { display: shown.value.length > 1, align: 'start', labels: { color: text, boxWidth: 16, boxHeight: 2 } },
      tooltip: {
        filter: (item) => !Number.isNaN(item.parsed.y),
        callbacks: {
          title: (items) => (items[0] ? time(items[0].parsed.x ?? 0) : ''),
          label: (item) => ` ${number(item.parsed.y ?? 0, props.digits)} ${unit.value}  ${item.dataset.label}`
        }
      }
    }
  }
})

// marks draws now, dashed, and the time pointed at.
const plugins = computed<Plugin<'line'>[]>(() => [
  {
    id: 'marks',
    afterDatasetsDraw: ({ ctx, chartArea, scales, tooltip }) => {
      const line = (x: number, dash: number[]) => {
        ctx.save()
        ctx.strokeStyle = ink.value.text
        ctx.lineWidth = dash.length ? 1.5 : 1
        ctx.setLineDash(dash)
        ctx.beginPath()
        ctx.moveTo(x, chartArea.top)
        ctx.lineTo(x, chartArea.bottom)
        ctx.stroke()
        ctx.restore()
      }
      if (props.now >= Date.parse(props.from) && props.now < Date.parse(props.to)) {
        line(scales.x!.getPixelForValue(props.now), [6, 4])
      }
      if (tooltip?.opacity) {
        line(tooltip.caretX, [])
      }
    }
  }
])
</script>

<template>
  <section class="rounded-xl border border-surface p-4">
    <h2 class="font-semibold">
      {{ title }} <span v-if="unit" class="font-normal text-muted-color">{{ unit }}</span>
    </h2>
    <!-- The plugins are read once: a new theme or now makes a new chart. -->
    <Chart v-if="shown.length" :key="`${dark} ${now}`" type="line" :data="data" :options="options" :plugins="plugins" class="h-64 mt-2" :canvasProps="{ role: 'img', 'aria-label': title }" />
    <p v-else class="h-64 mt-2 grid place-items-center text-muted-color">Nothing published for this day</p>
  </section>
</template>

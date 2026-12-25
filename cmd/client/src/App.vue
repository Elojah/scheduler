<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import Button from 'primevue/button'
import Message from 'primevue/message'
import SeriesChart from '@/components/SeriesChart.vue'
import { getDay, type Day, type Point } from '@/api'
import { addDays, dateTime, longDate, number, time, today } from '@/format'

const date = ref(today())
const day = ref<Day>()
const error = ref('')
const now = ref(Date.now())

const load = async () => {
  const asked = date.value
  try {
    const d = await getDay(asked)
    // Another day may have been asked meanwhile.
    if (asked === date.value) {
      day.value = d
      error.value = ''
      now.value = Date.now()
    }
  } catch (e) {
    if (asked === date.value) {
      error.value = e instanceof Error ? e.message : String(e)
    }
  }
}
watch(date, load)

const scheme = window.matchMedia('(prefers-color-scheme: dark)')
const dark = ref(scheme.matches)
const onScheme = () => (dark.value = scheme.matches)
let timer: ReturnType<typeof setInterval>
onMounted(() => {
  load()
  timer = setInterval(load, 60_000)
  scheme.addEventListener('change', onScheme)
})
onUnmounted(() => {
  clearInterval(timer)
  scheme.removeEventListener('change', onScheme)
})

const holds = (p: Point) => Date.parse(p.start) <= now.value && now.value < Date.parse(p.end)
const tiles = computed(() => {
  const points = day.value?.series.price?.points ?? []
  if (!points.length) {
    return []
  }
  const current = points.find(holds)
  const low = points.reduce((a, b) => (b.value < a.value ? b : a))
  const high = points.reduce((a, b) => (b.value > a.value ? b : a))
  return [
    ...(current ? [{ label: 'Price now', point: current, note: `until ${time(current.end)}` }] : []),
    { label: 'Lowest', point: low, note: `at ${time(low.start)}` },
    { label: 'Highest', point: high, note: `at ${time(high.start)}` }
  ]
})

// The three hues, in this order, are told apart by colour-blind readers too, on each theme.
const hues = computed(() => (dark.value ? { blue: '#338ced', orange: '#e76624', aqua: '#00a888', red: '#eb6263' } : { blue: '#257de0', orange: '#f47230', aqua: '#00b894', red: '#ec4647' }))
const charts = computed(() => {
  const s = day.value?.series ?? {}
  const { blue, orange, aqua, red } = hues.value
  return [
    { title: 'Day-ahead price', digits: 2, lines: [{ label: 'Price', color: blue, negative: red, series: s.price }] },
    { title: 'Load forecast', lines: [{ label: 'Load', color: blue, series: s.load }] },
    {
      title: 'Wind and solar forecast',
      lines: [
        { label: 'Onshore wind', color: blue, series: s.wind_onshore },
        { label: 'Solar', color: orange, series: s.solar },
        { label: 'Offshore wind', color: aqua, series: s.wind_offshore }
      ]
    }
  ]
})

// table is every value by time, for the charts' readers who cannot see them.
const columns = [
  { key: 'price', label: 'Price', digits: 2 },
  { key: 'load', label: 'Load', digits: 0 },
  { key: 'wind_onshore', label: 'Onshore wind', digits: 0 },
  { key: 'solar', label: 'Solar', digits: 0 },
  { key: 'wind_offshore', label: 'Offshore wind', digits: 0 }
]
const table = computed(() => {
  const rows = new Map<string, Record<string, number>>()
  for (const [name, s] of Object.entries(day.value?.series ?? {})) {
    for (const p of s.points) {
      rows.set(p.start, { ...rows.get(p.start), [name]: p.value })
    }
  }
  return [...rows].sort(([a], [b]) => Date.parse(a) - Date.parse(b))
})
</script>

<template>
  <div class="min-h-screen bg-surface-0 dark:bg-surface-900 text-color">
    <main class="max-w-5xl mx-auto px-4 py-6 flex flex-col gap-4">
      <header class="flex flex-wrap items-center gap-2">
        <h1 class="text-lg font-semibold w-full sm:w-auto sm:mr-auto">{{ longDate(date) }}</h1>
        <Button label="‹" aria-label="Previous day" severity="secondary" outlined @click="date = addDays(date, -1)" />
        <Button label="Today" severity="secondary" outlined :disabled="date === today()" @click="date = today()" />
        <Button label="›" aria-label="Next day" severity="secondary" outlined @click="date = addDays(date, 1)" />
      </header>

      <Message v-if="error" severity="error">Not refreshed: {{ error }}</Message>

      <div v-if="tiles.length" class="grid grid-cols-3 gap-4">
        <div v-for="t in tiles" :key="t.label" class="rounded-xl border border-surface p-4">
          <p class="text-sm text-muted-color">{{ t.label }}</p>
          <p class="text-2xl font-semibold">{{ number(t.point.value, 2) }}</p>
          <p class="text-sm text-muted-color">{{ t.note }}</p>
        </div>
      </div>

      <template v-if="day">
        <SeriesChart v-for="c in charts" :key="c.title" v-bind="c" :from="day.from" :to="day.to" :now="now" :dark="dark" />

        <details v-if="table.length" class="rounded-xl border border-surface p-4">
          <summary class="cursor-pointer font-semibold">Values</summary>
          <div class="overflow-x-auto mt-2">
            <table class="w-full text-sm text-right tabular-nums">
              <thead class="text-muted-color">
                <tr>
                  <th class="text-left font-normal py-1">Time</th>
                  <th v-for="c in columns" :key="c.key" class="font-normal pl-4">{{ c.label }}, {{ day.series[c.key]?.unit ?? '–' }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="[start, row] in table" :key="start" class="border-t border-surface">
                  <td class="text-left py-1">{{ time(start) }}</td>
                  <td v-for="c in columns" :key="c.key">{{ row[c.key] === undefined ? '–' : number(row[c.key]!, c.digits) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </details>

        <section class="rounded-xl border border-surface p-4">
          <h2 class="font-semibold">Sources</h2>
          <ul>
            <li v-for="s in day.sources" :key="s.name" class="flex flex-wrap gap-x-4 mt-2">
              <span class="w-32">{{ s.name }}</span>
              <span class="text-muted-color">{{ s.fetched_at ? `fetched ${dateTime(s.fetched_at)}` : 'not fetched yet' }}</span>
              <span v-if="s.error" class="text-red-600 dark:text-red-400 break-all">⚠ failed since: {{ s.error }}</span>
            </li>
          </ul>
        </section>
      </template>
    </main>
  </div>
</template>

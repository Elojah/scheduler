export type Point = { start: string; end: string; value: number }
export type Series = { unit: string; points: Point[] }
export type Source = { name: string; fetched_at: string | null; error: string }
export type Day = { date: string; from: string; to: string; series: Record<string, Series>; sources: Source[] }

// getDay returns the day of date, YYYY-MM-DD in France.
export const getDay = async (date: string): Promise<Day> => {
  const res = await fetch(`/api/day?date=${date}`)
  if (!res.ok) {
    throw new Error((await res.text()).trim() || `HTTP ${res.status}`)
  }
  return res.json()
}

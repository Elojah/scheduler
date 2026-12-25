// Times are France's, wherever the browser is.
const timeZone = 'Europe/Paris'

const clock = new Intl.DateTimeFormat('en-GB', { timeZone, hour: '2-digit', minute: '2-digit' })
const moment = new Intl.DateTimeFormat('en-GB', { timeZone, day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
// sv-SE writes dates as YYYY-MM-DD.
const iso = new Intl.DateTimeFormat('sv-SE', { timeZone })
const long = new Intl.DateTimeFormat('en-GB', { timeZone: 'UTC', weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })

export const time = (t: number | string) => clock.format(new Date(t))
export const dateTime = (t: string) => moment.format(new Date(t))
export const today = () => iso.format(new Date())
export const longDate = (date: string) => long.format(new Date(`${date}T00:00Z`))

// addDays returns the date n days after date.
export const addDays = (date: string, n: number) => {
  const d = new Date(`${date}T00:00Z`)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}

export const number = (v: number, digits = 0) => v.toLocaleString('en-GB', { minimumFractionDigits: digits, maximumFractionDigits: digits })

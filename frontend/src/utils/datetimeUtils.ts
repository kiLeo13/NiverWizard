import utc from 'dayjs/plugin/utc'
import dayjs from 'dayjs'
import isToday from 'dayjs/plugin/isToday'
import isTomorrow from 'dayjs/plugin/isTomorrow'
import isYesterday from 'dayjs/plugin/isYesterday'

dayjs.extend(utc)
dayjs.extend(isToday)
dayjs.extend(isTomorrow)
dayjs.extend(isYesterday)

export function isDateToday(str: string | undefined): boolean {
  if (!str) return false
  return dayjs.utc(str).local().isToday()
}

export function isDatePast(str: string | undefined): boolean {
  if (!str) return false

  const date = dayjs.utc(str)

  return date.isValid() && date.isBefore(dayjs())
}

export function isDateTomorrow(str: string | undefined): boolean {
  if (!str) return false

  const date = dayjs.utc(str)

  return date.isValid() && date.isTomorrow()
}

export function isDateYesterday(str: string | undefined): boolean {
  if (!str) return false

  const date = dayjs.utc(str)

  return date.isValid() && date.isYesterday()
}

export function fmtTime(str: string): string
export function fmtTime(str: undefined): undefined
export function fmtTime(str: string | undefined): string | undefined
export function fmtTime(str: string | undefined): string | undefined {
  if (!str) return undefined

  const d = dayjs(str).utc().local()
  return d.format('HH:mm')
}

export function fmtDatetime(str: string): string
export function fmtDatetime(str: undefined): undefined
export function fmtDatetime(str: string | undefined): string | undefined
export function fmtDatetime(str: string | undefined): string | undefined {
  if (!str) return undefined

  const d = dayjs(str).utc().local()
  return d.format('DD/MM/YYYY HH:mm')
}

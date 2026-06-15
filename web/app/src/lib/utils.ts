import { type ClassValue, clsx } from 'clsx'
import { twMerge } from 'tailwind-merge'

export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs))
}

const RU = new Intl.NumberFormat('ru-RU')

export function fmtInt(n: number): string {
  return RU.format(Math.round(n))
}

export function fmtRate(n: number): string {
  if (n >= 1000) return RU.format(Math.round(n))
  return n.toFixed(n < 10 ? 1 : 0)
}

export function fmtBytes(n: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = Math.abs(n)
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(v < 10 && i > 0 ? 1 : 0)} ${units[i]}`
}

export function fmtUptime(ns: number): string {
  const s = Math.floor(ns / 1e9)
  if (s <= 0) return '—'
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s % 60}s`
  return `${s}s`
}

export function fmtLsn(lsn: number): string {
  if (!lsn) return '0/0'
  const hi = Math.floor(lsn / 0x100000000)
  const lo = lsn % 0x100000000
  return `${hi.toString(16).toUpperCase()}/${lo.toString(16).toUpperCase().padStart(8, '0')}`
}

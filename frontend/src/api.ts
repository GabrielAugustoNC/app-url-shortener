import type { URLEntry } from './types'

export async function shorten(url: string): Promise<URLEntry> {
  const res = await fetch('/shorten', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url }),
  })
  if (!res.ok) throw new Error((await res.json()).error ?? `HTTP ${res.status}`)
  const data = await res.json()
  return { code: data.code, longUrl: data.longUrl, shortUrl: data.shortUrl, createdAt: new Date().toISOString(), clicks: 0 }
}

export async function listURLs(): Promise<URLEntry[]> {
  const res = await fetch('/api/urls')
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  return res.json()
}

export async function deleteURL(code: string): Promise<void> {
  await fetch(`/api/urls/${code}`, { method: 'DELETE' })
}

export async function getStats(code: string): Promise<URLEntry> {
  const res = await fetch(`/api/stats/${code}`)
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  return res.json()
}

import type { ConnectorView, PatchResult, Template } from './types'

function getErrorMessage(error: unknown): string {
  if (error instanceof Error) return error.message
  return 'Unexpected error'
}

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  const text = await res.text()
  const body = text ? JSON.parse(text) : undefined
  if (!res.ok) {
    const msg = body?.error ?? `${res.status} ${res.statusText}`
    throw new Error(msg)
  }
  return body as T
}

export const api = {
  list(): Promise<ConnectorView[]> {
    return req<ConnectorView[]>('/api/connectors')
  },
  get(name: string): Promise<ConnectorView> {
    return req<ConnectorView>(`/api/connectors/${encodeURIComponent(name)}`)
  },
  config(name: string): Promise<string> {
    return fetch(`/api/connectors/${encodeURIComponent(name)}/config`).then((r) => r.text())
  },
  async patchConfig(name: string, yaml: string, restart = false): Promise<PatchResult> {
    const url = `/api/connectors/${encodeURIComponent(name)}/config${restart ? '?restart=true' : ''}`
    const res = await fetch(url, { method: 'PATCH', body: yaml })
    return (await res.json()) as PatchResult
  },
  lifecycle(name: string, action: 'start' | 'stop' | 'restart'): Promise<unknown> {
    return req(`/api/connectors/${encodeURIComponent(name)}/${action}`, { method: 'POST' })
  },
  create(yaml: string): Promise<{ name: string; class: string }> {
    return req('/api/connectors', { method: 'POST', body: yaml })
  },
  remove(name: string): Promise<unknown> {
    return req(`/api/connectors/${encodeURIComponent(name)}`, { method: 'DELETE' })
  },
  templates(): Promise<Template[]> {
    return req<Template[]>('/api/templates')
  },
  errorMessage: getErrorMessage,
}

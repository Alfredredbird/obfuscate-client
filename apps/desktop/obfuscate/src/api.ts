// Every backend call lives here. To test a new endpoint, add one line to `api`.
// In dev, Vite forwards /api to the Go server (see vite.config.ts).

export interface Instance {
  id: string
  name: string
  version: string
  loader: string
  path: string
}

export interface LogEntry {
  id: number
  request: string
  status: number | null // null = no response at all
  body: string
}

export interface FabricVersion {
  loader: { version: string; stable: boolean }
}

export interface Mod {
  id: string
  name: string
  version: string
  description: string
  authors: string[] | null
  loader: string
  path: string
  checksum: string
}

export const modIconUrl = (folder: string, modId: string) =>
  `/api/instances/${encodeURIComponent(folder)}/mods/${encodeURIComponent(modId)}`

export interface ModrinthMod {
  project_id: string
  slug: string
  title: string
  description: string
  author: string
  downloads: number
  icon_url: string
}

type Logger = (entry: LogEntry) => void

let logger: Logger = () => {}
let nextId = 0

export function onRequest(fn: Logger) {
  logger = fn
}

async function request<T>(method: 'GET' | 'POST' | 'DELETE', path: string, payload?: object): Promise<T> {
  const sent = payload ? ` ${JSON.stringify(payload)}` : ''
  const entry: LogEntry = { id: ++nextId, request: `${method} ${path}${sent}`, status: null, body: '' }

  try {
    const res = await fetch(path, {
      method,
      headers: payload ? { 'Content-Type': 'application/json' } : undefined,
      body: payload ? JSON.stringify(payload) : undefined,
    })
    entry.status = res.status
    entry.body = await res.text() // errors from the backend are plain text
    if (!res.ok) throw new Error(entry.body.trim() || `Request failed (${res.status})`)
    return JSON.parse(entry.body) as T
  } catch (err) {
    entry.body ||= String(err)
    throw err
  } finally {
    logger(entry)
  }
}

interface Reply<T = undefined> {
  success: boolean
  message: string
  data?: T
}

export const api = {
  health: () => request<Reply>('GET', '/api/health'),
  info: () => request<Reply>('GET', '/api/info'),
  listInstances: () => request<Reply<Instance[] | null>>('GET', '/api/instances'),
  createInstance: (name: string, version: string) =>
    request('POST', '/api/instances/create', { name, version }),
  launchInstance: (name: string, version: string, loader: string, folder: string) =>
    request('POST', '/api/instances/launch', { name, version, loader, instance_location: folder }),
  openFolder: (folder: string, version: string, loader: string) =>
    request('POST', '/api/instances/open', { name: folder, version, loader }),
  fabricVersions: (mcVersion: string) =>
    request<Reply<FabricVersion[]>>('GET', `/api/fabric/versions?mcVersion=${encodeURIComponent(mcVersion)}`),
  installFabric: (instance: string, loaderVersion: string) =>
    request('POST', '/api/fabric/install', { instance, loaderVersion }),
  listMods: (folder: string) =>
    request<{ success: boolean; mods: Mod[] | null }>('GET', `/api/instances/${encodeURIComponent(folder)}/mods`),
  deleteMod: (folder: string, checksum: string) =>
    request('DELETE', `/api/instances/${encodeURIComponent(folder)}/mods/delete/${encodeURIComponent(checksum)}`),
  searchModrinth: (q: string) =>
    request<{ success: boolean; mods: ModrinthMod[] | null }>('GET', `/api/modrinth/search?q=${encodeURIComponent(q)}`),
  downloadMod: (folder: string, id: string, mcVersion: string) =>
    request('POST', `/api/instances/${encodeURIComponent(folder)}/mods/download`, {
      id,
      version: mcVersion,
      loader: 'fabric',
      instance_location: folder,
    }),
  deleteInstance: (name: string) => request('POST', '/api/instances/delete', { name }),
}
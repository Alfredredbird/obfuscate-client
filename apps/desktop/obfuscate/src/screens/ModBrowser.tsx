import { FormEvent, useCallback, useEffect, useRef, useState } from 'react'
import { api, Mod, ModrinthMod } from '../api'

interface Props {
  folder: string
  mcVersion: string
  installed: Mod[]
  onInstalled: () => void
}

// Modrinth slugs and jar mod IDs often differ only in punctuation
const simplify = (s: string) => s.toLowerCase().replace(/[^a-z0-9]/g, '')
const message = (err: unknown) => (err instanceof Error ? err.message : String(err))

export default function ModBrowser({ folder, mcVersion, installed, onInstalled }: Props) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<ModrinthMod[] | null>(null)
  const [busy, setBusy] = useState('')
  const [added, setAdded] = useState<string[]>([])
  const [error, setError] = useState('')
  const latest = useRef(0)

  const search = useCallback(async (q: string) => {
    const id = ++latest.current
    setResults(null)
    setError('')
    try {
      const reply = await api.searchModrinth(q)
      if (id === latest.current) setResults(reply.mods ?? []) // ignore slow, outdated replies
    } catch (err) {
      if (id !== latest.current) return
      setResults([])
      setError(message(err))
    }
  }, [])

  // An empty search returns the most downloaded mods
  useEffect(() => {
    search('')
  }, [search])

  const isInstalled = (slug: string, title: string) =>
    added.includes(slug) ||
    installed.some((m) => simplify(m.id) === simplify(slug) || simplify(m.name) === simplify(title))

  async function install(id: string, slug: string) {
    setBusy(slug)
    setError('')
    try {
      await api.downloadMod(folder, id, mcVersion)
      setAdded((a) => [...a, slug])
      onInstalled()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy('')
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    search(query.trim())
  }

  const button = (id: string, slug: string, title: string, label = 'Install') => {
    const done = isInstalled(slug, title)
    return (
      <button className="primary" disabled={done || busy !== ''} onClick={() => install(id, slug)}>
        {done ? `${title} installed` : busy === slug ? 'Installing…' : label}
      </button>
    )
  }

  return (
    <div style={{ textAlign: 'left', marginTop: 24 }}>
      <h3>Add mods</h3>
      {/* Most Fabric mods need this one */}
      <p>{button('fabric-api', 'fabric-api', 'Fabric API', 'Install Fabric API')}</p>

      <form onSubmit={submit}>
        <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search Modrinth" aria-label="Search Modrinth" />
        <button type="submit">Search</button>
      </form>

      {error && <p className="error" role="alert">{error}</p>}
      {!results && <p className="muted">Searching…</p>}
      {results?.length === 0 && !error && <p className="muted">No mods found.</p>}

      {results?.map((m) => (
        <div key={m.project_id} style={{ display: 'flex', gap: 12, marginTop: 12 }}>
          {m.icon_url && <img src={m.icon_url} alt="" width={48} height={48} />}
          <div style={{ flex: 1 }}>
            <strong>{m.title}</strong> <span className="muted">by {m.author}</span>
            <div>{m.description}</div>
            <div className="muted">{m.downloads.toLocaleString()} downloads</div>
          </div>
          <div style={{ alignSelf: 'start' }}>{button(m.project_id, m.slug, m.title)}</div>
        </div>
      ))}
    </div>
  )
}
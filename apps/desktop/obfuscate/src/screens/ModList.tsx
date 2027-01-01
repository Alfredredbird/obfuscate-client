import { useEffect, useState } from 'react'
import { api, Mod, modIconUrl } from '../api'

function ModIcon({ folder, mod }: { folder: string; mod: Mod }) {
  const [failed, setFailed] = useState(false)
  const box = { width: 48, height: 48, flexShrink: 0 }

  // Not every mod has an icon, so fall back to its first letter
  if (mod.loader !== 'fabric' || failed) {
    return (
      <span aria-hidden="true" style={{ ...box, display: 'grid', placeItems: 'center', border: '1px solid gray' }}>
        {mod.name.charAt(0).toUpperCase()}
      </span>
    )
  }

  return <img src={modIconUrl(folder, mod.id)} alt="" style={{ ...box, objectFit: 'contain' }} onError={() => setFailed(true)} />
}

export default function ModList({ folder }: { folder: string }) {
  const [mods, setMods] = useState<Mod[] | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api
      .listMods(folder)
      .then((reply) => setMods(reply.mods ?? [])) // null when the folder has no jars
      .catch((err) => setError(err instanceof Error ? err.message : String(err)))
  }, [folder])

  if (error) return <p className="error" role="alert">Couldn’t load mods: {error}</p>
  if (!mods) return <p className="muted">Loading mods…</p>
  if (mods.length === 0) return <p className="muted">No mods installed.</p>

  return (
    <div style={{ textAlign: 'left' }}>
      {mods.map((mod) => (
        <div key={mod.path} style={{ display: 'flex', gap: 12, marginTop: 12 }}>
          <ModIcon folder={folder} mod={mod} />
          <div>
            <strong>{mod.name}</strong> <span className="muted">{mod.version}</span>
            {mod.authors && mod.authors.length > 0 && <div className="muted">by {mod.authors.join(', ')}</div>}
            {mod.description && <div>{mod.description}</div>}
          </div>
        </div>
      ))}
    </div>
  )
}
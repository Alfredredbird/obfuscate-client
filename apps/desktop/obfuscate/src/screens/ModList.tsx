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

export default function ModList({ folder, onChange }: { folder: string; onChange: (mods: Mod[]) => void }) {
  const [mods, setMods] = useState<Mod[] | null>(null)
  const [error, setError] = useState('')
  const [confirming, setConfirming] = useState('')
  const [deleting, setDeleting] = useState(false)
  const [deleteError, setDeleteError] = useState('')

  async function remove(checksum: string) {
    setConfirming('')
    setDeleteError('')
    setDeleting(true)
    try {
      await api.deleteMod(folder, checksum)
      const next = (await api.listMods(folder)).mods ?? []
      setMods(next)
      onChange(next)
    } catch (err) {
      setDeleteError(err instanceof Error ? err.message : String(err))
    } finally {
      setDeleting(false)
    }
  }

  useEffect(() => {
    api
      .listMods(folder)
      .then((reply) => {
        const next = reply.mods ?? [] // null when the folder has no jars
        setMods(next)
        onChange(next)
      })
      .catch((err) => setError(err instanceof Error ? err.message : String(err)))
  }, [folder, onChange])

  if (error) return <p className="error" role="alert">Couldn’t load mods: {error}</p>
  if (!mods) return <p className="muted">Loading mods…</p>
  if (mods.length === 0) return <p className="muted">No mods installed.</p>

  return (
    <div style={{ textAlign: 'left' }}>
      {deleteError && <p className="error" role="alert">Couldn’t delete mod: {deleteError}</p>}
      {mods.map((mod) => (
        <div key={mod.path} style={{ display: 'flex', gap: 12, marginTop: 12 }}>
          <ModIcon folder={folder} mod={mod} />
          <div style={{ flex: 1 }}>
            <strong>{mod.name}</strong> <span className="muted">{mod.version}</span>
            {mod.authors && mod.authors.length > 0 && <div className="muted">by {mod.authors.join(', ')}</div>}
            {mod.description && <div>{mod.description}</div>}
          </div>
          {/* Without a checksum there is nothing to send to the backend */}
          {mod.checksum && (
            <div style={{ alignSelf: 'start' }}>
              {confirming === mod.path ? (
                <>
                  <button className="danger" onClick={() => remove(mod.checksum)}>Confirm delete</button>
                  <button onClick={() => setConfirming('')}>Cancel</button>
                </>
              ) : (
                <button disabled={deleting} onClick={() => setConfirming(mod.path)}>Delete</button>
              )}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
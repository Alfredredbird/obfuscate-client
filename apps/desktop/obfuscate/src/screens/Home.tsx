import { FormEvent, useCallback, useEffect, useState } from 'react'
import { api, Instance, LogEntry, onRequest } from '../api'
import ModPanel from './ModPanel'

// The backend uses the name as a folder name, so only allow safe characters.
// An empty name or ".." sent to delete would remove far more than one instance.
const SAFE_NAME = /^[A-Za-z0-9 _-]+$/
const SAFE_VERSION = /^[A-Za-z0-9._-]+$/

// Delete works on the folder name, which can differ from the "name" in instance.json.
const folderOf = (i: Instance) => i.path.split(/[\\/]/).pop() ?? ''

export default function Home({ onLogout }: { onLogout: () => void }) {
  const [instances, setInstances] = useState<Instance[]>([])
  const [log, setLog] = useState<LogEntry[]>([])
  const [error, setError] = useState('')
  const [name, setName] = useState('')
  const [version, setVersion] = useState('1.21.11')
  const [confirming, setConfirming] = useState('')
  const [launching, setLaunching] = useState('')
  const [notice, setNotice] = useState('')
  const [installing, setInstalling] = useState('')
  const [showingMods, setShowingMods] = useState('')

  // Runs an API call and shows its error, if any.
  const run = useCallback(async (action: () => Promise<unknown>) => {
    setError('')
    try {
      await action()
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    }
  }, [])

  const refresh = useCallback(async () => {
    const reply = await api.listInstances()
    setInstances(reply.data ?? []) // data is null when there are no instances
  }, [])

  useEffect(() => {
    onRequest((entry) => setLog((old) => [entry, ...old].slice(0, 20)))
    run(refresh)
  }, [run, refresh])

  function create(event: FormEvent) {
    event.preventDefault()
    const newName = name.trim()
    if (!SAFE_NAME.test(newName)) return setError('Name: use letters, numbers, spaces, - or _.')
    if (!SAFE_VERSION.test(version)) return setError('Version: use letters, numbers, dots, - or _.')
    // The backend silently overwrites an existing instance, so block it here.
    if (instances.some((i) => folderOf(i).toLowerCase() === newName.toLowerCase()))
      return setError(`An instance named "${newName}" already exists.`)

    run(async () => {
      await api.createInstance(newName, version)
      setName('')
      await refresh()
    })
  }

  function launch(instance: Instance) {
    const folder = folderOf(instance)
    if (!SAFE_NAME.test(folder)) return setError(`Can't launch "${folder}": unsafe folder name.`)

    setLaunching(folder)
    setNotice('')
    run(async () => {
      await api.launchInstance(instance.name || folder, instance.version, instance.loader, folder)
      // The backend replies once Java starts, not once the game window opens
      setNotice(`Started "${instance.name || folder}". If no window appears, check the backend output.`)
    }).finally(() => setLaunching(''))
  }

  function openFolder(instance: Instance) {
    const folder = folderOf(instance)
    if (!SAFE_NAME.test(folder)) return setError(`Can't open "${folder}": unsafe folder name.`)

    run(() => api.openFolder(folder, instance.version, instance.loader))
  }

  function installFabric(instance: Instance) {
    const folder = folderOf(instance)
    if (!SAFE_NAME.test(folder)) return setError(`Can't modify "${folder}": unsafe folder name.`)

    setInstalling(folder)
    setNotice('')
    run(async () => {
      const versions = (await api.fabricVersions(instance.version)).data ?? []
      const chosen = versions.find((v) => v.loader.stable) ?? versions[0]
      if (!chosen) throw new Error(`Fabric doesn't support ${instance.version}.`)

      await api.installFabric(folder, chosen.loader.version)
      setNotice(`Installed Fabric ${chosen.loader.version} on "${instance.name || folder}".`)
      await refresh()
    }).finally(() => setInstalling(''))
  }

  function remove(folder: string) {
    setConfirming('')
    if (!SAFE_NAME.test(folder)) return setError(`Delete "${folder}" by hand: unsafe folder name.`)

    run(async () => {
      await api.deleteInstance(folder)
      await refresh() // the backend reports success even on failure, so re-check the list
    })
  }

  return (
    <main className="home">
      <header>
        <h1>Obfuscate</h1>
        <span className="muted">Not signed in</span>
        <button onClick={onLogout}>Back to login</button>
      </header>

      {error && <p className="error" role="alert">{error}</p>}

      {notice && <p role="status">{notice}</p>}

      <section>
        <h2>Server</h2>
        <button onClick={() => run(api.health)}>Check health</button>
        <button onClick={() => run(api.info)}>Get info</button>
      </section>

      <section>
        <h2>Instances</h2>
        <button onClick={() => run(refresh)}>Refresh</button>
        {instances.length === 0 && <p className="muted">No instances to show.</p>}
        <ul>
          {instances.map((i) => {
            const folder = folderOf(i)
            return (
              <li key={i.path} style={{ flexWrap: 'wrap' }}>
                <span>
                  <strong>{i.name || folder}</strong>{' '}
                  <span className="muted">{i.version || 'version not reported'}</span>
                </span>
                {confirming === folder ? (
                  <span>
                    <button className="danger" onClick={() => remove(folder)}>Confirm delete</button>
                    <button onClick={() => setConfirming('')}>Cancel</button>
                  </span>
                ) : (
                  <span>
                    <button className="primary" disabled={launching !== '' || installing !== ''} onClick={() => launch(i)}>
                      {launching === folder ? 'Launching…' : 'Launch'}
                    </button>
                    {i.loader !== 'fabric' && (
                      <button disabled={installing !== '' || launching !== ''} onClick={() => installFabric(i)}>
                        {installing === folder ? 'Installing…' : 'Install Fabric'}
                      </button>
                    )}
                    <button onClick={() => setShowingMods(showingMods === folder ? '' : folder)}>
                      {showingMods === folder ? 'Hide mods' : 'Mods'}
                    </button>
                    <button onClick={() => openFolder(i)}>Open folder</button>
                    <button onClick={() => setConfirming(folder)}>Delete</button>
                  </span>
                )}
                {showingMods === folder && (
                  <div style={{ width: '100%' }}>
                    <ModPanel folder={folder} mcVersion={i.version} loader={i.loader} />
                  </div>
                )}
              </li>
            )
          })}
        </ul>

        <form onSubmit={create}>
          <label>
            Name <input value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label>
            Version <input value={version} onChange={(e) => setVersion(e.target.value)} />
          </label>
          <button className="primary">Create instance</button>
        </form>
      </section>

      <section>
        <h2>Request log</h2>
        {log.length === 0 && <p className="muted">No requests yet.</p>}
        {log.map((entry) => (
          <pre key={entry.id}>
            {entry.request}
            {'\n'}
            {entry.status ?? 'no response'} {entry.body.trim()}
          </pre>
        ))}
      </section>
    </main>
  )
}
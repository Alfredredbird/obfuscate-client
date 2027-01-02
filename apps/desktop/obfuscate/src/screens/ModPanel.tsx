import { useState } from 'react'
import { Mod } from '../api'
import ModBrowser from './ModBrowser'
import ModList from './ModList'

export default function ModPanel({ folder, mcVersion, loader }: { folder: string; mcVersion: string; loader: string }) {
  const [installed, setInstalled] = useState<Mod[]>([])
  const [revision, setRevision] = useState(0) // changing it reloads the list

  return (
    <>
      <ModList key={revision} folder={folder} onChange={setInstalled} />
      {loader === 'fabric' ? (
        <ModBrowser folder={folder} mcVersion={mcVersion} installed={installed} onInstalled={() => setRevision((r) => r + 1)} />
      ) : (
        <p className="muted">Install Fabric on this instance to add mods.</p>
      )}
    </>
  )
}
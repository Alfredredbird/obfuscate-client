import { useState } from 'react'
import Home from './screens/Home'
import Login from './screens/Login'

export default function App() {
  const [screen, setScreen] = useState<'login' | 'home'>('login')

  return screen === 'login' ? (
    <Login onContinue={() => setScreen('home')} />
  ) : (
    <Home onLogout={() => setScreen('login')} />
  )
}

export default function Login({ onContinue }: { onContinue: () => void }) {
  return (
    <main className="login">
      <h1>Obfuscate</h1>
      <p>Minecraft Java Launcher</p>
      {/* TODO: real Microsoft sign-in. For now this only opens the home screen. */}
      <button className="primary" onClick={onContinue}>
        Login with Microsoft
      </button>
      <p className="muted">Sign-in isn’t implemented yet. This takes you straight to the launcher.</p>
    </main>
  )
}

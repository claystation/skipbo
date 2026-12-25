import { useGameStore } from '../net/context'

/** The server put us in a game this build of the page has no module for. */
export function UnknownGame() {
  const store = useGameStore()
  return (
    <main className="sb-screen">
      <div className="sb-panel sb-landing">
        <p role="status">This game needs a newer version of the page</p>
        <button
          type="button"
          className="sb-btn sb-btn--primary sb-btn--block"
          onClick={() => location.reload()}
        >
          Reload
        </button>
        <button
          type="button"
          className="sb-btn sb-btn--ghost sb-btn--block"
          onClick={() => store.leave()}
        >
          Leave room
        </button>
      </div>
    </main>
  )
}

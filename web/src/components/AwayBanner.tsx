/** Shown while the server plays your turns after timeouts. */
export function AwayBanner({ onResume }: { onResume: () => void }) {
  return (
    <div className="sb-banner" role="alert">
      <span>You ran out of time twice. The server is playing your turns.</span>
      <button
        type="button"
        className="sb-btn sb-btn--primary"
        onClick={onResume}
      >
        I’m back
      </button>
    </div>
  )
}

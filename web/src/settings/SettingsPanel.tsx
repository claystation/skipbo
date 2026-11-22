import { useEffect, useId, useRef, useState } from 'react'
import { Icon } from '../components/Icon'
import { settingsStore, useSettings } from './settings'

/** Gear button that opens the settings panel. Settings apply and persist immediately. */
export function SettingsButton() {
  const [open, setOpen] = useState(false)
  const button = useRef<HTMLButtonElement>(null)
  const panelId = useId()
  const close = () => {
    setOpen(false)
    button.current?.focus()
  }
  return (
    <>
      <button
        ref={button}
        type="button"
        className="sb-btn sb-btn--ghost sb-settings-btn"
        aria-label="Settings"
        aria-expanded={open}
        aria-controls={open ? panelId : undefined}
        onClick={() => (open ? close() : setOpen(true))}
      >
        <Icon name="gear" />
      </button>
      {open && (
        <SettingsPanel
          id={panelId}
          onClose={close}
          toggle={button}
          onDismiss={() => setOpen(false)}
        />
      )}
    </>
  )
}

function SettingsPanel({
  id,
  onClose,
  onDismiss,
  toggle,
}: {
  id: string
  onClose: () => void
  /** Pointer dismissal: closes without pulling focus to the gear button. */
  onDismiss: () => void
  toggle: React.RefObject<HTMLElement | null>
}) {
  const settings = useSettings()
  const root = useRef<HTMLElement>(null)
  useEffect(() => {
    root.current?.querySelector('input')?.focus()
  }, [])
  // On the document, so Escape closes the panel even after focus has moved elsewhere.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [onClose])
  // Clicking elsewhere dismisses; the gear button handles its own toggle.
  useEffect(() => {
    const onDown = (e: PointerEvent) => {
      const t = e.target as Node | null
      if (!t || root.current?.contains(t) || toggle.current?.contains(t)) return
      onDismiss()
    }
    document.addEventListener('pointerdown', onDown)
    return () => document.removeEventListener('pointerdown', onDown)
  }, [onDismiss, toggle])
  // Volume drags update memory only; persist once on release / unmount.
  useEffect(() => () => settingsStore.flush(), [])
  return (
    <section
      ref={root}
      id={id}
      className="sb-settings"
      role="dialog"
      aria-label="Settings"
    >
      <h2>Settings</h2>
      <label className="sb-settings__row">
        <span>Sound</span>
        <input
          type="checkbox"
          checked={settings.sound}
          onChange={(e) => settingsStore.set({ sound: e.target.checked })}
        />
      </label>
      <label className="sb-settings__row">
        <span>Volume</span>
        <input
          type="range"
          min={0}
          max={100}
          value={Math.round(settings.volume * 100)}
          disabled={!settings.sound}
          onChange={(e) =>
            settingsStore.set({ volume: Number(e.target.value) / 100 }, false)
          }
          onPointerUp={() => settingsStore.flush()}
          onPointerCancel={() => settingsStore.flush()}
          onKeyUp={() => settingsStore.flush()}
          onBlur={() => settingsStore.flush()}
        />
      </label>
      <label className="sb-settings__row">
        <span>Reduce motion</span>
        <input
          type="checkbox"
          checked={settings.reduceMotion}
          onChange={(e) =>
            settingsStore.set({ reduceMotion: e.target.checked })
          }
        />
      </label>
      <label className="sb-settings__row">
        <span>Show reactions</span>
        <input
          type="checkbox"
          checked={settings.showReactions}
          onChange={(e) =>
            settingsStore.set({ showReactions: e.target.checked })
          }
        />
      </label>
      <label className="sb-settings__row">
        <span>Theme</span>
        <select
          value={settings.theme}
          onChange={(e) =>
            settingsStore.set({ theme: e.target.value as 'dark' | 'light' })
          }
        >
          <option value="dark">Dark</option>
          <option value="light">Light</option>
        </select>
      </label>
      <button type="button" className="sb-btn" onClick={onClose}>
        Close
      </button>
    </section>
  )
}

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
      {open && <SettingsPanel id={panelId} onClose={close} />}
    </>
  )
}

function SettingsPanel({ id, onClose }: { id: string; onClose: () => void }) {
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
            settingsStore.set({ volume: Number(e.target.value) / 100 })
          }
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

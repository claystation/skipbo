import { Icon } from './Icon'

export interface ToastProps {
  title: string
  text?: string
  tone?: 'info' | 'error' | 'event'
  onDismiss?: () => void
}

const icons = { info: 'info', error: 'alert', event: 'sparkle' } as const

export function Toast({ title, text, tone = 'info', onDismiss }: ToastProps) {
  return (
    <div
      className={`sb-toast sb-toast--${tone}`}
      role={tone === 'error' ? 'alert' : 'status'}
    >
      <span className="sb-toast__icon">
        <Icon name={icons[tone]} />
      </span>
      <div className="sb-toast__body">
        <strong className="sb-toast__title">{title}</strong>
        {text && <span className="sb-toast__text">{text}</span>}
      </div>
      {onDismiss && (
        <button
          type="button"
          className="sb-toast__close"
          aria-label="Dismiss"
          onClick={onDismiss}
        >
          <Icon name="x" />
        </button>
      )}
    </div>
  )
}

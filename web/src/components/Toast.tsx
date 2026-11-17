export interface ToastProps {
  message: string
  tone?: 'info' | 'error' | 'success'
}

export function Toast({ message, tone = 'info' }: ToastProps) {
  return (
    <div
      className="toast"
      data-tone={tone}
      role={tone === 'error' ? 'alert' : 'status'}
    >
      {message}
    </div>
  )
}

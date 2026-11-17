const paths = {
  info: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 11v5M12 8h.01',
  alert: 'M12 3.5l9.5 17h-19zM12 10v4.5M12 17.6h.01',
  sparkle:
    'M12 3l1.9 5.6L19.5 10.5l-5.6 1.9L12 18l-1.9-5.6L4.5 10.5l5.6-1.9zM19 17v4M17 19h4',
  x: 'M6 6l12 12M18 6L6 18',
} as const

export function Icon({ name }: { name: keyof typeof paths }) {
  return (
    <svg className="sb-icon" viewBox="0 0 24 24" aria-hidden="true">
      <path d={paths[name]} />
    </svg>
  )
}

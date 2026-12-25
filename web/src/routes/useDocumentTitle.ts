import { useEffect } from 'react'

/** Sets `document.title` while mounted and puts the previous title back after. */
export function useDocumentTitle(title: string): void {
  useEffect(() => {
    const previous = document.title
    document.title = title
    return () => {
      document.title = previous
    }
  }, [title])
}

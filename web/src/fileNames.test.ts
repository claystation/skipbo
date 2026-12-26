import { expect, it } from 'vitest'

// macOS and Windows ignore case in file names: with both rack.ts and Rack.tsx,
// an import of './Rack' loads rack.ts there, and only there.
it('has no modules whose names differ only by case', () => {
  const names = Object.keys(import.meta.glob('./**/*.{ts,tsx}')).map((path) =>
    path.replace(/\.tsx?$/, '').toLowerCase(),
  )
  expect(names.length).toBeGreaterThan(50)
  expect(names.filter((name, i) => names.indexOf(name) !== i)).toEqual([])
})

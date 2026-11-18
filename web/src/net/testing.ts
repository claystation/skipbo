import { initialState, type GameStore, type State } from './store'

/** An inert store for component tests; `sent` collects what the UI sends. */
export function fakeStore(patch: Partial<State> = {}) {
  const sent: unknown[] = []
  const state: State = { ...initialState, status: 'open', ...patch }
  const store: GameStore = {
    getState: () => state,
    subscribe: () => () => {},
    connect() {},
    disconnect() {},
    send: (m) => void sent.push(m),
    leave() {},
    dismissError() {},
  }
  return { store, sent }
}

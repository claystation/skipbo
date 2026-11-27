import '@testing-library/jest-dom/vitest'

// jsdom has no canvas; decorative canvases (the landing disco ball) skip drawing when this is null.
HTMLCanvasElement.prototype.getContext = () => null

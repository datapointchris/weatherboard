/// <reference types="vite/client" />

interface Window {
  // webviewrs gives a page served over http this channel, and closes the window on 'close'.
  ipc?: { postMessage(message: string): void }
}

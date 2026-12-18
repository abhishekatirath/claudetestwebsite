/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL of the versioned API, e.g. "/api/v1" in development. */
  readonly VITE_API_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

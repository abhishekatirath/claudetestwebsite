/// <reference types="vitest/config" />
import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { fileURLToPath } from 'node:url'

// Settings are read from the repository root .env (one file for backend and
// frontend). Only variables starting with VITE_ reach browser code.
const envDir = '..'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, envDir, '')
  // In development, forward API calls to the Go server so the browser sees a
  // single origin (no CORS setup needed). API_PORT comes from the root .env.
  const apiTarget = env.VITE_API_PROXY_TARGET || `http://localhost:${env.API_PORT || '8080'}`

  return {
    envDir,
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
    },
    server: {
      port: 5173,
      proxy: {
        '/api': { target: apiTarget, changeOrigin: true },
      },
    },
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      css: false,
    },
  }
})

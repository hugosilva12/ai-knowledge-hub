import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/health': 'http://localhost:8081',
      '/documents': 'http://localhost:8081',
      '/chat': 'http://localhost:8081',
      '/auth': 'http://localhost:8081',
    },
  },
})

import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    port: __FRONTEND_PORT__,
    proxy: {
      '/api': { target: 'http://localhost:__BACKEND_PORT__', changeOrigin: true },
      '/health': { target: 'http://localhost:__BACKEND_PORT__', changeOrigin: true },
      '/auth': { target: 'http://localhost:__BACKEND_PORT__', changeOrigin: true }
    }
  }
});

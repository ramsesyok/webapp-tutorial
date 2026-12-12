import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

const backend = process.env.TUTORIAL_BACKEND_URL ?? 'http://127.0.0.1:8080';

export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    proxy: { '/api': { target: backend, ws: true }, '/map': backend },
  },
});

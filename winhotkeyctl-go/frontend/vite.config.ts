import { defineConfig } from 'vite'

export default defineConfig({
  base: './',
  build: { target: 'edge109' },
  plugins: [{
    name: 'keep-embed-directory',
    generateBundle() {
      this.emitFile({
        type: 'asset',
        fileName: '.gitkeep',
        source: '<!-- Keeps the Wails embed path available during binding generation. -->\n',
      })
    },
  }],
})

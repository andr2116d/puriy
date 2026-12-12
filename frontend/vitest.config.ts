import { fileURLToPath } from 'node:url'
import { mergeConfig, defineConfig } from 'vitest/config'
import viteConfig from './vite.config.ts'

export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      environment: 'happy-dom',
      root: fileURLToPath(new URL('./', import.meta.url)),
      restoreMocks: true,
      // Las vistas se cargan al navegar y la primera vez tardan más que el segundo por defecto.
      expect: { poll: { timeout: 4000 } },
    },
  }),
)

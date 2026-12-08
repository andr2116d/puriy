/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_COGNITO_REGION: string
  readonly VITE_COGNITO_ENDPOINT?: string
  readonly VITE_COGNITO_CLIENTE_PASAJEROS: string
  readonly VITE_COGNITO_CLIENTE_PERSONAL: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

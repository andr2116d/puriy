// La configuración de cada entorno se lee al arrancar y no se fija al compilar, así el mismo build
// sirve en dev, qa y prod. Solo trae datos públicos, como los clientes de Cognito.
export interface Configuracion {
  cognito: {
    region: string
    endpoint?: string
    clientePasajeros: string
    clientePersonal: string
  }
  // Sin tiempo real, la web vuelve a consultar el mapa cada pocos segundos.
  tiempoReal?: { host: string; url: string }
  // El SDK de WAF resuelve el desafío que se pide a quien compra muchas veces sin cuenta.
  desafio?: { url: string }
}

function textoLleno(valor: unknown): valor is string {
  return typeof valor === 'string' && valor !== ''
}

function validar(datos: unknown): Configuracion {
  const cognito = typeof datos === 'object' && datos !== null && 'cognito' in datos ? datos.cognito : undefined
  if (typeof cognito !== 'object' || cognito === null) {
    throw new Error('configuración sin cognito')
  }
  const { region, endpoint, clientePasajeros, clientePersonal } = cognito as Record<string, unknown>
  if (!textoLleno(region) || !textoLleno(clientePasajeros) || !textoLleno(clientePersonal)) {
    throw new Error('configuración de cognito incompleta')
  }
  if (endpoint !== undefined && !textoLleno(endpoint)) {
    throw new Error('configuración de cognito con un endpoint inválido')
  }
  const tiempoReal = validarTiempoReal(datos)
  const desafio = validarDesafio(datos)
  return {
    cognito: { region, clientePasajeros, clientePersonal, ...(endpoint ? { endpoint } : {}) },
    ...(tiempoReal ? { tiempoReal } : {}),
    ...(desafio ? { desafio } : {}),
  }
}

// La dirección termina en un script que se ejecuta en la página, por eso solo se acepta HTTPS.
function validarDesafio(datos: unknown): Configuracion['desafio'] {
  const desafio = typeof datos === 'object' && datos !== null && 'desafio' in datos ? datos.desafio : undefined
  if (desafio === undefined) return undefined
  const { url } = (desafio ?? {}) as Record<string, unknown>
  if (!textoLleno(url) || !url.startsWith('https://')) throw new Error('configuración del desafío inválida')
  return { url }
}

function validarTiempoReal(datos: unknown): Configuracion['tiempoReal'] {
  const tiempoReal = typeof datos === 'object' && datos !== null && 'tiempoReal' in datos ? datos.tiempoReal : undefined
  if (tiempoReal === undefined) return undefined
  const { host, url } = (tiempoReal ?? {}) as Record<string, unknown>
  if (!textoLleno(host) || !textoLleno(url)) throw new Error('configuración del tiempo real incompleta')
  return { host, url }
}

export async function cargarConfiguracion(): Promise<Configuracion> {
  const respuesta = await fetch('/config.json', { cache: 'no-store' })
  if (!respuesta.ok) {
    throw new Error(`leer /config.json: respuesta ${respuesta.status}`)
  }
  return validar(await respuesta.json())
}

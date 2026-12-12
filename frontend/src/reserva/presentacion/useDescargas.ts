import { computed, onUnmounted, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'

import { mensajeDeError } from '../../acceso/presentacion/mensajes'
import { hayArchivosPorPreparar, type ArchivoDescargable, type Descarga } from '../dominio/documentos'
import { ReservaRechazadaError } from '../dominio/errores'

// El boleto se genera unos segundos después del pago. Se revisa cada 5 segundos durante un minuto;
// si tarda más, la pantalla pide volver luego en lugar de seguir preguntando.
export const esperaEntreRevisiones = 5000
export const maximoDeRevisiones = 12

interface OpcionesDescargas {
  archivos: MaybeRefOrGetter<ArchivoDescargable[]>
  pedirEnlace: (descarga: Descarga) => Promise<string>
  // revisar vuelve a leer qué archivos están listos y actualiza `archivos`.
  revisar: () => Promise<void>
  // alFallar dice si ya resolvió el error, como una sesión vencida que manda a iniciar sesión.
  alFallar?: (causa: unknown) => Promise<boolean>
  // El enlace vence en 15 minutos, por eso se abre apenas llega y no se guarda.
  abrir?: (enlace: string) => void
}

export function useDescargas({ archivos, pedirEnlace, revisar, alFallar, abrir = (enlace) => window.location.assign(enlace) }: OpcionesDescargas) {
  const lista = computed(() => toValue(archivos))
  const descargando = ref<string | null>(null)
  const aviso = ref('')
  const revisiones = ref(0)
  const preparando = computed(() => hayArchivosPorPreparar(lista.value))
  const dejoDeRevisar = computed(() => preparando.value && revisiones.value >= maximoDeRevisiones)
  let espera: ReturnType<typeof setTimeout> | undefined
  let montado = true

  function programar() {
    clearTimeout(espera)
    if (!montado || !preparando.value || revisiones.value >= maximoDeRevisiones) return
    espera = setTimeout(async () => {
      revisiones.value++
      // Una revisión que falla no cambia nada: la siguiente lo intenta de nuevo.
      await revisar().catch(() => undefined)
      programar()
    }, esperaEntreRevisiones)
  }

  // Buscar de nuevo una compra empieza otra espera, aunque la anterior haya llegado al máximo.
  watch(
    preparando,
    () => {
      revisiones.value = 0
      programar()
    },
    { immediate: true },
  )
  onUnmounted(() => {
    montado = false
    clearTimeout(espera)
  })

  async function descargar(archivo: ArchivoDescargable) {
    if (!archivo.listo || descargando.value !== null) return
    descargando.value = archivo.clave
    aviso.value = ''
    try {
      abrir(await pedirEnlace(archivo.descarga))
    } catch (causa) {
      if (await alFallar?.(causa)) return
      aviso.value = causa instanceof ReservaRechazadaError ? causa.message : mensajeDeError(causa)
      if (causa instanceof ReservaRechazadaError && causa.codigo === 'archivo-en-preparacion') {
        revisiones.value = 0
        await revisar().catch(() => undefined)
      }
    } finally {
      descargando.value = null
    }
  }

  return { archivos: lista, descargando, aviso, dejoDeRevisar, descargar }
}

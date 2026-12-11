// El SDK de WAF resuelve el desafío en segundo plano y deja su token en una cookie de la web, que
// viaja sola en cada pedido a la API. Por eso basta con cargarlo: los pedidos no cambian.
export function cargarDesafio({ url }: { url: string }, documento: Document = document): void {
  const src = new URL('challenge.js', url).href
  if ([...documento.scripts].some((script) => script.src === src)) return
  const script = documento.createElement('script')
  script.src = src
  script.defer = true
  documento.head.append(script)
}

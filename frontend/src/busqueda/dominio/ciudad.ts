export function sinTildes(texto: string): string {
  return texto.normalize('NFD').replace(/\p{Mark}/gu, '').toLocaleLowerCase('es-PE').trim()
}

// Las que empiezan con lo escrito van primero, porque es lo que la persona está tecleando.
export function ciudadesQueCoinciden(ciudades: string[], texto: string): string[] {
  const buscado = sinTildes(texto)
  const empiezan = ciudades.filter((ciudad) => sinTildes(ciudad).startsWith(buscado))
  const contienen = ciudades.filter((ciudad) => !empiezan.includes(ciudad) && sinTildes(ciudad).includes(buscado))
  return [...empiezan, ...contienen]
}

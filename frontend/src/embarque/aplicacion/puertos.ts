export interface ApiEmbarque {
  embarcar(tokenAcceso: string, salida: number, codigo: string): Promise<void>
}
export interface ResumenSalida {
  id: number
  ruta: string
  placa: string
  saleEn: Date
  llegaEn: Date
  cancelada: boolean
  vendidos: number
}

export interface ResumenCarga {
  rutas: number
  buses: number
  salidas: number
  yaEstaban: boolean
}

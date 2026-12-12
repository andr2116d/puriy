# Resumen de viajes de la cuenta

Endpoint que alimenta la tarjeta de resumen de la pantalla Mis viajes.

`GET /api/mis-viajes/resumen`: cualquier rol con sesión. Sin sesión responde 401.

## Respuesta

```json
{
  "viajes": 3,
  "totalCentimos": 12500,
  "rutaFrecuente": { "origen": "Lima", "destino": "Trujillo", "veces": 2 },
  "asientoMasUsado": 14
}
```

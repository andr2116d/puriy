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

## Reglas

- Cuenta solo los viajes que ya salieron en los últimos 12 meses; los próximos no cuentan.
- Los viajes anulados no cuentan: ni viajes, ni gasto, ni ruta, ni asiento.
- La ruta respeta el sentido: Lima a Trujillo no es lo mismo que Trujillo a Lima.
- Empates: gana el asiento menor y, en rutas, el orden alfabético por origen y luego destino.
- Sin viajes, `rutaFrecuente` y `asientoMasUsado` salen `null` y la tarjeta muestra "Cuando viajes, aquí verás tu resumen."
- Si el resumen falla, Mis viajes sigue mostrando la lista de viajes con un aviso.

## Dónde está el código

- Backend: `backend/internal/reserva/` (`dominio/resumen.go`, `postgres/viajes_del_anio.go`, `aplicacion/resumen.go`, `httpapi/resumen.go`) y el cableado en `backend/cmd/api/main.go`.
- Frontend: `frontend/src/viajes/`.

## Limitaciones

- No hay caché: cada vez que se abre Mis viajes se consulta la base.
- No incluye pasajeros frecuentes.

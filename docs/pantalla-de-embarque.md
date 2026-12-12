# Pantalla de embarque del agente

Pantalla donde el agente de embarque escribe una salida y el código de un boleto para dejar registrado que el pasajero subió al bus.

Ruta del frontend: `/embarque`. Solo entra el rol `agente-embarque`.

## Qué hace

- El agente escribe el número de salida y el código del boleto, y pulsa "Embarcar".
- Antes de llamar a la API valida que la salida sea un entero desde 1 y que el código no esté vacío (se recortan los espacios). Si falla, muestra "Escribe el número de salida y el código del boleto." y no llama a la API.
- Si sale bien, muestra "Embarcado: <código>", limpia el código y conserva la salida para embarcar el siguiente boleto.
- Si la API rechaza el embarque, muestra el mensaje que ella devuelve.
- Si la sesión venció, lleva a iniciar sesión sin mostrar error.

## Endpoint

`POST /api/salidas/{salida}/embarques` con el cuerpo `{"codigo": "..."}`. La respuesta `201` significa embarcado.

El código es provisional: `<ventaId>:<asiento>`, por ejemplo `7:14`.

## Rechazos

Cuando la API rechaza el embarque responde `{"error": mensaje}` y la pantalla muestra ese mensaje tal cual.

| Caso | Estado | Código de error | Mensaje |
| --- | --- | --- | --- |
| Código mal formado | 400 | `codigo-invalido` | El código del boleto no es válido. |
| El boleto no existe | 404 | `boleto-no-existe` | No encontramos ese boleto. |
| El boleto es de otra salida | 409 | `otra-salida` | Este boleto es de otra salida. |
| El boleto fue anulado | 409 | `boleto-anulado` | Este boleto fue anulado. |
| El boleto ya embarcó | 409 | `boleto-usado` | Este boleto ya se usó. |
| El embarque de la salida está cerrado | 409 | `embarque-cerrado` | El embarque de esta salida ya se cerró. |

## Otros fallos

- Sin sesión o sesión vencida (401): la pantalla lleva a iniciar sesión sin mostrar error.
- Sin permiso (403): muestra "Esta sección no es parte de tu panel."
- Sin conexión, o un error sin mensaje de la API: muestra "No pudimos conectarnos. Inténtalo de nuevo en un momento."

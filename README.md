# Puriy

Plataforma de venta de pasajes de bus interprovincial, pensada para que un mismo asiento no se venda dos veces aunque se compre al mismo tiempo desde la web, la terminal o por teléfono. El backend y las lambdas están en Go, el frontend en Vue y la infraestructura en AWS con Terraform.

## Requisitos

- Docker
- Node.js 24
- Go 1.27
- Terraform 1.17, TFLint y golangci-lint, para el lint completo
- Token de [LocalStack](https://app.localstack.cloud) con licencia de pago, que simula AWS en local con Cognito, AppSync y los demás servicios que usa Puriy

## Levantar en local

```sh
cp .env.example .env
npm install
npm run dev
```

El token de LocalStack va en `.env`. `npm run dev` levanta PostgreSQL y Valkey, aplica las migraciones, inicia LocalStack con la infraestructura local y construye la API, igual que en AWS. El frontend queda en http://localhost:5173 y la API responde en http://localhost:8080/api/salud.

`npm run parar` detiene todo.

## Base de datos local

PostgreSQL tiene dos usuarios, igual que en AWS. `puriy` es el dueño de las tablas y con él corren las migraciones. `puriy_api`, con contraseña `puriy_api`, es el que usa la API: puede leer y escribir filas, pero no crear, cambiar ni borrar tablas. En AWS ese mismo usuario entra con un token de IAM en lugar de contraseña.

Para ver si la API está conectada a la base, `GET /api/salud/base` responde `{"base":"conectada","tls":…,"latenciaMs":…}`, o 503 con `"sin conexión"` si la base no responde en 2 segundos. En AWS `tls` es `true`, porque la API entra con un token de IAM y `sslmode=verify-full`; en local es `false`. El balanceador no la usa: mira `/api/salud`, que no toca la base, para no sacar de servicio a todas las tareas si la base tiene un tropiezo.

PostgreSQL crea esos usuarios solo la primera vez, cuando su volumen está vacío. Si el volumen es de antes de que existieran, las migraciones fallan porque falta el rol `rds_iam`; en ese caso se recrea todo con `docker compose down -v` y `npm run dev`. Ese comando borra también los datos de LocalStack y el estado de la infraestructura local, que se vuelven a crear al levantar.

## Migraciones

Las migraciones son archivos de goose en `backend/migraciones`, numerados seguidos (`00002_crear_tabla_rutas.sql`), con su `-- +goose Up` y su `-- +goose Down`. Viajan dentro de la imagen de la API, así que se aplican solas: en local al levantar con `npm run dev`, y en AWS en cada tarea nueva, antes de que arranque la API.

En AWS, cada tarea de ECS corre primero el contenedor de migraciones con el usuario administrador y la API arranca solo si terminó bien; si una migración falla, el despliegue no sigue y ECS vuelve a la versión anterior. Varias tareas pueden arrancar a la vez sin aplicar dos veces lo mismo, porque goose toma un candado en la base. Mientras dura un despliegue, la versión anterior de la API sigue atendiendo con la base ya migrada, por eso un cambio que borra o renombra una columna se hace en dos pasos: primero se deja de usar y en otra migración se borra.

Una migración ya fusionada en `dev` nunca se edita: para cambiar algo se crea otra. Las tablas que se crean le dan permisos a `puriy_api` solas, por la primera migración.

## Agregar una Lambda

Cada Lambda es un programa en `backend/cmd/<nombre>/main.go` que arranca con `lambda.Start` de `aws-lambda-go`. El pipeline la reconoce sola: la construye para ARM una vez en dev y despliega el mismo zip en qa y prod.

En cada entorno se agrega con el módulo `funcion`, que ya le da su propio rol, sus logs, sus trazas y su cola de errores:

```hcl
module "redimensionar_foto" {
  source = "../../modulos/funcion"

  proyecto            = local.proyecto
  entorno             = local.entorno
  nombre              = "redimensionar-foto"
  descripcion         = "Crea las versiones chicas de cada foto de un bus."
  retencion_logs_dias = 30
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/redimensionar-foto/${var.etiqueta_backend}.zip"
  }
  permisos_json = data.aws_iam_policy_document.redimensionar_foto.json
  invocadores = {
    bucket-de-fotos = { servicio = "s3.amazonaws.com", origen_arn = "<ARN del bucket>" }
  }
}
```

`permisos_json` lleva solo las acciones y los ARN que usa su código, e `invocadores` los servicios que la llaman, cada uno desde su recurso. Si la Lambda llega a la base, se le pasa `red` con las subredes privadas y su grupo de seguridad.

## Publicar y consumir eventos

Los eventos viajan por temas SNS FIFO, uno por cada clase de evento (`ventas`, `salidas`, `cuentas`), con una cola SQS FIFO por consumidor. Se agregan con el módulo `mensajeria`:

```hcl
module "ventas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "ventas"
  colas = {
    generar-boleto     = { tipos_evento = ["VentaConfirmada", "VentaPostergada"] }
    emitir-comprobante = {}
  }
}
```

- Cada evento lleva el atributo `tipo`, y cada cola recibe solo los tipos que pide; sin `tipos_evento`, recibe todos.
- El ID del evento va como deduplicación y la compra como grupo de mensajes, así un evento repetido se descarta y los de una misma compra llegan en orden.
- Lo que falla cinco veces queda 14 días en la cola de errores de su consumidor.
- Una Lambda que publica necesita `sns:Publish` sobre el tema y `kms:GenerateDataKey` y `kms:Decrypt` sobre su llave (`llave_arn`). La Lambda que consume lee su cola con su propio rol.

El núcleo no publica directo en SNS: guarda el evento en la misma transacción que el cambio, y el trabajador del núcleo lo publica después. Así nunca hay una venta sin evento ni un evento sin venta:

```go
evento, err := dominio.Nuevo("ventas", "VentaConfirmada", compraID, datos)
if err != nil {
	return err
}
// tx es la misma transacción que guarda la venta.
if err := postgres.Guardar(ctx, tx, evento); err != nil {
	return err
}
```

- El trabajador publica los eventos en el orden en que se guardaron, de a uno por vez aunque haya dos tareas, y espera a lo sumo un segundo cuando no hay pendientes.
- Si SNS falla, el evento queda pendiente y se reintenta, con los siguientes detrás, sin desordenarse.
- En AWS, cada tema se le da al trabajador en el módulo `api` del entorno, y con eso recibe también el permiso para publicar ahí:

  ```hcl
  temas_eventos = {
    ventas = { tema_arn = module.ventas.tema_arn, llave_arn = module.ventas.llave_arn }
  }
  ```

- En local, el ARN del tema de LocalStack va en `TEMAS_EVENTOS` del servicio `trabajador` de `compose.yaml`, como `{"ventas": "arn:aws:sns:sa-east-1:000000000000:puriy-project-local-ventas.fifo"}`.

## Qué puede crear cada historia

El pipeline de cada entorno ya tiene permiso para crear lo que piden las historias, así que un módulo nuevo se despliega sin tocar `infra/global`, siempre que siga estas reglas:

- **Nombre con el prefijo del entorno**: `puriy-project-<entorno>-<algo>`, como `puriy-project-dev-fotos-<cuenta>` para un bucket o `puriy-project-dev-culqi` para un secreto. El rol de dev no puede tocar nada que empiece con `puriy-project-prod-`.
- **Etiqueta `Entorno`**: la ponen solas las `default_tags` del provider. Lo que AWS nombra con un ID propio (llaves de KMS, API de AppSync) solo se puede crear y cambiar con esa etiqueta.
- **Roles propios**: cada rol se llama con el prefijo del entorno y solo se pasa al servicio que lo usa.

| Servicio | Para qué | Límite |
|---|---|---|
| S3 | buckets de fotos, documentos y reclamaciones, con CORS, avisos a Lambda y bloqueo de objetos | por nombre |
| Secrets Manager | la llave de Culqi, la del proveedor de comprobantes y la de la caché | por nombre; el pipeline nunca lee el valor |
| KMS | llaves propias, como la de los datos personales | por etiqueta |
| ElastiCache | la caché de Valkey, sus grupos y sus usuarios | por nombre |
| AppSync Events | el tiempo real de los asientos | por etiqueta |
| CloudWatch | alarmas, tableros y filtros de métricas sobre los logs del entorno | por nombre |
| CloudFront | distribuciones, OAC y políticas de caché, de origen y de cabeceras, como la que guarda la lista de ciudades | sin límite por entorno: CloudFront no lo permite, y a prod lo protege su rama |
| X-Ray | grupos y reglas de muestreo; el nombre de una regla no pasa de 32 caracteres | por nombre |
| EventBridge Scheduler | grupos de horarios y sus horarios | por nombre del grupo |
| Application Auto Scaling | el autoescalado del servicio de la API | solo servicios de ECS |
| Lambda, SQS y SNS | con los módulos `funcion` y `mensajeria` | por nombre |
| RDS Proxy | el proxy por donde las Lambdas entran a la base | por etiqueta |
| SES | la identidad del subdominio del entorno, con su DKIM y su MAIL FROM | por dominio |
| API Gateway | APIs REST regionales, como la que recibe los avisos de pago, con sus stages | por etiqueta, que heredan sus partes; poner el WAF en un stage no se puede limitar |
| WAF regional | el WAF que protege las APIs de la región | por nombre |

El valor de un secreto no pasa por Terraform: lo pone una persona en la consola o con `aws secretsmanager put-secret-value`, o se escribe con un argumento de solo escritura (`secret_string_wo`). Así no queda en el estado ni en el plan.

Si una historia necesita un servicio que no está en la tabla, su permiso se agrega en `infra/global`, que se aplica a mano antes de mergear el PR.

## Fotos de los buses

Las fotos nunca pasan por la API. Al subir una original a `originales/`, una Lambda guarda versiones de 400 y 800 px en `fotos/`, y CloudFront sirve solo esas, guardadas por días. La API arma el enlace de cada versión con `ORIGEN_FOTOS`, y la web deja que el navegador pida la del tamaño de la pantalla con `srcset`.

- En AWS, `ORIGEN_FOTOS` es la salida `origen_fotos` del módulo `medios`, la misma que la web permite en su política de contenido.
- En local, `compose.yaml` apunta `ORIGEN_FOTOS` al S3 de LocalStack, que sirve las fotos sin firma.

## Comprobantes electrónicos

Cada venta confirmada tiene su boleta o su factura, y cada venta anulada su nota de crédito. La API no llama al proveedor: guarda `VentaConfirmada` o `VentaAnulada` con la venta, el trabajador lo publica en el tema `ventas`, y la cola FIFO `emitir-comprobante` dispara la Lambda del mismo nombre. Si SUNAT o el proveedor caen, las ventas siguen y los comprobantes esperan en la cola.

- **Tipo**: con RUC sale factura en la serie `F001`; sin RUC, boleta en `B001` a nombre del primer pasajero, porque la compra no pide el documento de quien paga. La nota de crédito usa la serie del comprobante que anula. El pasaje va exonerado de IGV.
- **Números**: la Lambda bloquea la venta y sube el contador de su serie en la misma transacción que deja el comprobante «en emisión», así varias Lambdas a la vez toman números seguidos y un evento repetido encuentra el comprobante que ya tiene.
- **Archivos**: el PDF, el XML y la constancia de SUNAT quedan en el bucket privado de documentos, bajo `ventas/<venta>/`.
- **Aviso**: al quedar emitido, la misma transacción guarda `ComprobanteEmitido` con la venta, el tipo y la ruta del PDF, en el grupo FIFO de la venta. Lo espera el correo, que sale cuando ya están los boletos y el comprobante; marcarlo emitido otra vez no repite el aviso.
- **Reintentos**: lo que falla vuelve a la cola esperando 30 s, 1, 2 y 4 minutos. Al quinto intento pasa a la cola de errores, y su alarma suena con el primer mensaje.
- **Proveedor**: es simulado y no sale a internet; la credencial igual se lee de Secrets Manager, como la de uno real. Para ver los reintentos en local, levanta la infra con el proveedor caído:

  ```powershell
  $env:PROVEEDOR_CAIDO = "true"; docker compose up infra-local
  ```

En AWS la Lambda entra a la base por el RDS Proxy, con IAM y TLS, como `puriy_api`. El proxy usa a lo sumo la mitad de las conexiones de la base, para que la API siempre tenga las suyas.

## Pagos en revisión

Cuando la pasarela no responde a tiempo, el pago queda «en revisión»: no se confirma ni se rechaza por suposición. Se resuelve por dos caminos, que usan el mismo caso de uso y nunca le creen a un aviso sin consultar el cobro a la pasarela:

- **Avisos**: la pasarela manda cada cambio a `POST /avisos` de la API `avisos-pago`, que responde al instante y deja en la cola FIFO solo el ID del aviso y el del pago, agrupados por compra. La Lambda `recibir-aviso-pago` consulta el cobro y vende, cancela o espera. Un aviso falso, repetido o desordenado no cambia nada, y tras cinco fallos pasa a la cola de errores, que tiene alarma.
- **Conciliación**: cada 5 minutos, la Lambda `conciliar-pagos` revisa los pagos en curso o en revisión con más de 2 minutos. Si alguno pasa de 15 minutos sin resolverse, suena la alarma `pagos-atrasados` para el supervisor.
- **Asientos perdidos**: si el cobro se aprobó pero los asientos ya son de otra persona, se devuelve el dinero y queda el evento `PagoDevuelto` para el correo.

La pasarela es simulada y no guarda los cobros, así que lo que responde al consultar uno se elige al levantar la infra local con `PASARELA_CONSULTA` (`aprobado`, `rechazado` o `sin_cobro`). Un pago queda en revisión pagando con el token `tkn_prueba_lenta`. En local, LocalStack atiende los avisos en `http://localhost:4566/restapis/<id>/v1/_user_request_/avisos`, con el ID de la API que aparece en la salida `url_avisos_pago`, y el aviso lleva el pago y la compra en `data.metadata.pago_id` y `data.metadata.compra_id`:

```powershell
$env:PASARELA_CONSULTA = "rechazado"; docker compose up infra-local
```

En dev, la dirección de la API de avisos es la salida `url_avisos_pago` del entorno. Un aviso de un pago que no existe responde 200 y la Lambda lo anota como «aviso de un pago que no existe», sin cambiar nada, así se comprueba el camino sin comprar.

## Boletos

Cada pasajero de una venta confirmada recibe su boleto en PDF con un QR. La Lambda `generar-boleto` escucha `VentaConfirmada` en su propia cola FIFO del tema de ventas, descifra el nombre y el documento del pasajero, firma el QR y deja el PDF en `boletos/<venta>/<asiento>.pdf` del bucket de documentos. Al final anota los boletos en la tabla `boletos` y publica `BoletoGenerado`, que es lo que espera el correo:

- **QR**: lleva solo `<venta>:<asiento>` y su firma, nunca el nombre, el documento ni el correo. La firma la hace KMS con una llave de curva elíptica que solo firma y verifica, y la clave privada nunca sale de AWS.
- **Embarque**: la API verifica la firma con KMS antes de buscar el boleto en la base. Un QR con un carácter cambiado, firmado para otro asiento o sin firma se rechaza con «El código del boleto no es válido.», y un boleto ya escaneado, con «Este boleto ya se usó.».
- **Pantalla del agente**: en `/embarque`, solo para `agente-embarque`, se escribe el número de la salida y se escanea el QR con un lector de mano, que escribe el código y manda Enter. Tras cada lectura el campo se limpia y el cursor vuelve a él, así se embarca un boleto tras otro sin tocar el teclado; la pantalla dice el asiento que subió o el motivo del rechazo, elegido por el código de error y no por el texto de la API. No hay cámara ni lista de salidas: la salida se escribe a mano.
- **Reintentos**: el PDF va en una ruta fija, así un reintento lo reescribe en lugar de duplicarlo, y si el evento llega dos veces solo se hacen los boletos que faltan. Tras cinco fallos, el mensaje pasa a la cola de errores, que tiene alarma.
- **Venta anulada**: si se anula antes de que la Lambda llegue, ya no tiene asientos vendidos y no sale ningún boleto.
- **Cierre del embarque**: un horario invoca `generar-manifiesto` cada 5 minutos. Cierra cada salida 10 minutos después de que el bus pasa por la última parada donde alguien sube, no al salir de la primera, así nadie de un tramo intermedio queda fuera. Desde ese momento un escaneo responde «El embarque de esta salida ya se cerró.», y el manifiesto con quienes subieron queda en `salidas/<salida>/manifiesto.pdf`. Si el PDF falla, la salida sigue cerrada y el manifiesto se vuelve a intentar en la siguiente vuelta. En local el horario dispara una sola vez, así que se invoca a mano con `awslocal lambda invoke --function-name puriy-project-local-generar-manifiesto`.

En local, los boletos quedan en el S3 de LocalStack y se bajan con las credenciales de prueba:

```sh
aws --endpoint-url http://localhost:4566 s3 cp s3://puriy-project-local-documentos-000000000000/boletos/<venta>/<asiento>.pdf .
```

## Correo de la venta

Quien compra recibe un correo con el boleto de cada pasajero y su boleta o factura adjuntos, el resumen del viaje y la hora de estar en la terminal; el documento de cada pasajero va tapado menos sus últimos 4 dígitos, como en el boleto. Lo manda la Lambda `enviar-correo`, que escucha `BoletoGenerado` y `ComprobanteEmitido` en su propia cola FIFO del tema de ventas:

- **Cuándo sale**: los boletos y el comprobante salen de dos Lambdas distintas, así que el primer aviso que llega encuentra al otro sin terminar y espera, y el segundo manda el correo. Si SUNAT o el proveedor se atrasan, el correo espera al comprobante sin reintentar a ciegas.
- **Una sola vez**: la venta se anota en `correos_de_venta` antes de mandar, así un aviso repetido no manda dos correos. Si SES falla, la anotación se borra y la cola lo reintenta; tras cinco fallos, el mensaje pasa a la cola de errores, que tiene alarma. Si SES rechaza el destinatario, como una dirección sin verificar en el sandbox, no se reintenta: la venta queda sin correo y el log lo dice sin nombrar la dirección.
- **Salida**: va por el configuration set del entorno, que exige TLS hasta el servidor del pasajero y avisa los rebotes y las quejas a su tema de SNS. La Lambda recibe de a un mensaje, para no pasar del límite de envíos por segundo de SES.

La misma Lambda manda el correo de una venta anulada cuando su nota de crédito está lista. Dice qué viaje era, cuánto se devuelve y por dónde vuelve el dinero, con la nota adjunta. Se anota aparte, en `correos_de_anulacion`, para que también salga una sola vez. No dice el motivo, porque lo escribe el supervisor para el registro y puede hablar de otras personas.

En local no sale de la máquina: LocalStack guarda cada correo, con sus adjuntos, en `http://localhost:4566/_aws/ses`. En AWS, mientras la cuenta siga en el sandbox de SES, solo llega a direcciones verificadas.

## Venta en la terminal y por teléfono

Quien tiene el rol `agente-ventas` vende con el mismo mapa, los mismos precios y las mismas reglas que la web: busca el viaje, aparta los asientos y escribe los pasajeros como cualquier comprador. Solo cambia el final, porque en lugar de pagar cobra, y cada venta queda con su agente, su terminal y su canal. El canal en vivo del mapa acepta también los tokens del personal, que entran como OpenID Connect porque el modo de Cognito de AppSync ya es el de los pasajeros.

- **Caja**: para vender, el agente abre su caja en `/venta-terminal` con la terminal y el efectivo inicial, y solo puede tener una abierta. Al cerrar escribe lo que contó de cada medio y ve la diferencia con lo vendido; el efectivo esperado incluye el inicial. El cierre queda guardado en `arqueos` y no se puede cambiar. Si un supervisor anula en efectivo una venta de otro turno, ese monto se resta de lo que debe haber y sale con el código de la venta.
- **En la terminal**: `POST /api/compras/{compra}/venta` recibe el medio (`efectivo`, `tarjeta` del POS o `yape`) y el monto, que debe ser igual al total calculado por la API. El vuelto lo calcula la pantalla y no se guarda. La venta se confirma igual que en la web, así el boleto y el comprobante salen solos: llegan por correo y también se bajan ahí mismo para imprimirlos.
- **Por teléfono**: `POST /api/compras/{compra}/enlace` pasa la compra al cliente, le manda un correo con un enlace y alarga el apartado a 15 minutos. El cliente paga en `/pagar/<compra>#<secreto>` sin cuenta. El secreto va después del `#`, que el navegador nunca manda, por eso no queda en los logs. Si vence, los asientos se liberan solos. Si el correo no sale, el agente puede copiar el enlace.
- **Un enlace que se paga tarde**: si el cliente paga después de que el agente cerró su caja, la venta se anota en esa caja, pero no cambia el cuadre, porque el dinero lo recibe la pasarela.
- **Anular**: el agente no puede anular una venta y la API le responde 403. Lo hace el supervisor, como explica «Anular una venta».
- **Alarma**: `ventas-fallidas` suena si la API no puede terminar 3 ventas en 5 minutos, en cualquier canal. Un rechazo del banco o un asiento ocupado no cuentan, porque son respuestas normales.

El enlace del correo se arma con `ORIGEN_WEB`, que en AWS es el dominio del entorno y en `compose.yaml` es `http://localhost:5173`. Para probar en local se crea una cuenta en el grupo `agente-ventas`, como explica «Iniciar sesión en local», y el correo del enlace se lee en `http://localhost:4566/_aws/ses`.

## Anular una venta

Solo el rol `supervisor` anula, y para entrar ya pasó por el segundo factor que Cognito exige a todo el personal. En `/anulaciones` busca la venta por su código, revisa el viaje, escribe el motivo y confirma. La pantalla usa `GET /api/ventas/{codigo}`, que no devuelve datos de los pasajeros, y `POST /api/ventas/{venta}/anulacion`.

- **Los asientos**: quedan libres en la misma transacción y el mapa en vivo los muestra al instante, así que otra persona los puede apartar en ese momento. Los boletos dejan de servir para embarcar.
- **El dinero**: depende de cómo se pagó.
  - **En línea**: lo devuelve la pasarela. Si no responde, la venta queda anulada y `conciliar-pagos` lo vuelve a pedir cada 5 minutos. Un cargo ya devuelto no se devuelve otra vez, así que repetir el pedido es seguro.
  - **En efectivo**: sale de la caja donde se vendió o, si ya cerró, de otra abierta de la misma terminal que tenga ese monto. Queda en `devoluciones_en_caja`. Si ninguna alcanza, la venta no se anula, porque no habría con qué pagarle al pasajero.
  - **Con el POS o con Yape en la terminal**: el cobro no pasó por la pasarela, por eso el personal hace la devolución con el mismo POS o el mismo Yape, y la pantalla lo avisa.
- **Los avisos**: sale la nota de crédito y, con ella, el correo al pasajero.
- **Lo que no se anula**: una venta ya embarcada o ya anulada. Si dos personas la anulan a la vez, una termina y la otra recibe un 409, con una sola devolución.
- **El registro**: `anulaciones` guarda quién, cuándo y por qué. El usuario de la base con el que corre la API no tiene permiso para cambiarlo ni borrarlo. El motivo tiene hasta 80 caracteres, porque entra en una línea de la nota de crédito.
- **Alarma**: `devolucion-pendiente` suena mientras la pasarela siga sin devolver el dinero de alguna venta, y se apaga cuando ya no queda ninguna.

Para probarlo en local se crea una cuenta en el grupo `supervisor`, como explica «Iniciar sesión en local».

## Mis viajes

Quien tiene cuenta ve en `/mis-viajes` sus próximos viajes y los de los últimos 12 meses, con la API en `GET /api/mis-viajes`, de 10 en 10. La cuenta sale siempre del token, así que nadie lee los viajes de otra, y un código ajeno responde igual que uno que no existe.

- **Cada viaje**: dice la ruta, la hora en que el bus pasa por la ciudad donde sube el pasajero, la terminal, y el número, el piso y el tipo de cada asiento. Si la salida cambió de terminal, muestra la nueva, igual que el boleto. Está pagado, en revisión, embarcado o anulado.
- **Pago en revisión**: todavía no hay venta, así que el viaje sale de la tabla de pagos, sin código ni descargas. Cuando la conciliación lo confirma pasa a pagado, y si no se cobró desaparece.
- **Resumen**: `GET /api/mis-viajes/resumen` dice cuántos viajes compró desde hace 12 meses, cuánto gastó, la ruta que más repite y el tipo de asiento que más usa. Un viaje cuenta desde que se paga, aunque el bus no haya salido. Uno anulado no cuenta, porque ni se viajó ni se gastó, y uno en revisión tampoco, porque no se sabe si se cobró. La ruta respeta el sentido: Lima a Trujillo no es lo mismo que Trujillo a Lima. En un empate gana el primer tipo de asiento por orden alfabético y, entre rutas, la primera por origen y después por destino, así el resultado no cambia con el orden de las ventas. Sin viajes, la ruta y el tipo salen en `null`.
- **Caché del resumen**: Valkey lo guarda 5 minutos por cuenta y una compra nueva lo borra, así se ve enseguida. Con un pago en revisión no se guarda, porque la conciliación puede confirmar esa venta en cualquier momento. Una anulación también lo borra, así deja de contar al instante. Si Valkey no responde, el resumen sale de la base, y si el resumen falla la lista se sigue viendo con un aviso.
- **Pasajeros frecuentes**: `GET /api/mis-pasajeros` entrega hasta 8 personas, primero las que más viajan con la cuenta. Salen de los asientos vendidos, que ya guardan esos datos cifrados, en lugar de copiar datos de terceros en otra tabla. En la pantalla de pasajeros se elige a la persona y sus datos se completan con un toque; en el panel se ven con el documento tapado. Quien compra sin cuenta no los tiene.
- **Tiempo de respuesta**: la API anota cuánto tarda cada pedido del panel. De ahí salen el gráfico «Panel del pasajero» del tablero `operacion` y la alarma `panel-lento`, que suena si el p95 pasa de 2 segundos.

## Respaldos

AWS Backup copia la base de prod todos los días y la guarda 35 días, y la de los domingos 185 días. Cada copia va también a us-east-1, para recuperar la base si São Paulo cae. Dev hace lo mismo con copias diarias por 7 días, así cada noche prueba también la copia a us-east-1, y qa no tiene, porque se rehace.

Los planes viven en `infra/global/respaldo.tf` y no en cada entorno, porque AWS no deja limitarlos por entorno: si los creara el pipeline, dev podría borrar los de prod. Cada plan elige la base de su entorno por la etiqueta `Entorno`, así empieza a copiarla apenas existe.

Para recuperar la base, se busca la copia en la bóveda y se restaura en una base nueva, sin tocar la que está en uso:

```sh
aws backup list-recovery-points-by-backup-vault --region sa-east-1 \
  --backup-vault-name puriy-project-prod-respaldo \
  --query 'RecoveryPoints[].[CreationDate,RecoveryPointArn]' --output table
aws rds restore-db-instance-from-db-snapshot --region sa-east-1 \
  --db-instance-identifier puriy-project-prod-recuperada \
  --db-snapshot-identifier <instantánea awsbackup:job-... de la copia elegida>
```

Si São Paulo no responde, se hace lo mismo en us-east-1 con la bóveda `puriy-project-prod-respaldo-copia`.

## Iniciar sesión en local

Cognito de LocalStack arranca sin cuentas, así que para entrar en `http://localhost:5173/iniciar-sesion` primero se crea una. Con la contraseña marcada como permanente, Cognito no pide cambiarla al entrar:

```sh
docker compose exec localstack awslocal cognito-idp admin-create-user --region sa-east-1 \
  --user-pool-id sa-east-1_PasajerosLocal --username ana@puriy.pe --message-action SUPPRESS
docker compose exec localstack awslocal cognito-idp admin-set-user-password --region sa-east-1 \
  --user-pool-id sa-east-1_PasajerosLocal --username ana@puriy.pe --password 'Puriy2026' --permanent
```

Una cuenta del personal se crea igual, pero en `sa-east-1_PersonalLocal`, y su rol sale del grupo donde se agrega (`agente-ventas`, `agente-embarque`, `supervisor` o `administracion`) con `admin-add-user-to-group`:

```sh
docker compose exec localstack awslocal cognito-idp admin-add-user-to-group --region sa-east-1   --user-pool-id sa-east-1_PersonalLocal --username luis@puriy.pe --group-name administracion
```

El personal además entra con el código de una aplicación autenticadora. En AWS la pantalla de inicio de sesión pide registrarla la primera vez, pero LocalStack no lo hace mientras el grupo exige el código, así que en local se registra a mano: se deja el código como opcional por un momento, se asocia la aplicación con la sesión de la cuenta y se vuelve a exigir.

```sh
cognito="docker compose exec -T localstack awslocal cognito-idp --region sa-east-1"
$cognito set-user-pool-mfa-config --user-pool-id sa-east-1_PersonalLocal   --software-token-mfa-configuration Enabled=true --mfa-configuration OPTIONAL
acceso=$($cognito initiate-auth --client-id personallocal --auth-flow USER_PASSWORD_AUTH   --auth-parameters 'USERNAME=luis@puriy.pe,PASSWORD=Puriy2026'   --query AuthenticationResult.AccessToken --output text)
$cognito associate-software-token --access-token "$acceso"
```

El `SecretCode` que devuelve se agrega a la aplicación autenticadora como una clave manual, y con el código que muestra se termina:

```sh
$cognito verify-software-token --access-token "$acceso" --user-code <código de la aplicación>
$cognito admin-set-user-mfa-preference --user-pool-id sa-east-1_PersonalLocal --username luis@puriy.pe   --software-token-mfa-settings Enabled=true,PreferredMfa=true
$cognito set-user-pool-mfa-config --user-pool-id sa-east-1_PersonalLocal   --software-token-mfa-configuration Enabled=true --mfa-configuration ON
```

Desde ahí la cuenta entra en `http://localhost:5173/iniciar-sesion` con su contraseña y el código de la aplicación, igual que en AWS.

## Crear una cuenta de pasajero

Cualquier persona crea su cuenta en `/crear-cuenta`. La API revisa los datos, crea la cuenta en el grupo de pasajeros de Cognito y manda un código de 6 dígitos desde `no-reply@<dominio del entorno>`. El código vence en 15 minutos y no lo manda Cognito, porque el suyo dura 24 horas y no se puede acortar: la API guarda su huella en Valkey y, si coincide, confirma la cuenta en Cognito.

- **Perfil**: al confirmar, Cognito llama a la Lambda `confirmar-cuenta`, que pasa el registro a `perfiles` y guarda `CuentaConfirmada` con el correo y el documento en la misma transacción. La huella del documento es única, así que un aviso repetido no duplica nada. Si la base no responde, la Lambda falla y Cognito no da la cuenta por confirmada.
- **Duplicados**: un documento o un correo que ya tiene cuenta se rechaza con 409, diciendo cuál de los dos. Una cuenta que nunca se confirmó se puede volver a crear.
- **Intentos**: el WAF corta a la IP que pasa de 10 registros en 10 minutos, y la API lleva la cuenta exacta de 10 por hora en Valkey. La IP sale de `X-Forwarded-For`, contando desde el final los saltos de `PROXIES_CONFIABLES`, porque lo que queda a la izquierda lo puede escribir cualquiera.
- **Sin confirmar**: quien no confirma no puede entrar con la cuenta, pero sí comprar como invitado.

En local los correos no salen: el SES de LocalStack los guarda y se leen así, con el código en el asunto:

```powershell
(Invoke-RestMethod http://localhost:4566/_aws/ses).messages | Select-Object Destination, Subject
```

Para que el correo salga de verdad en AWS, la cuenta tiene que salir del sandbox de SES, que solo deja mandar a direcciones verificadas.

## Verificar

```sh
npm run lint
npm run test
npm run build
```

Son los mismos chequeos que corre GitHub en cada PR. Cuando termina el pipeline, el comentario «Pasos del pipeline» del PR muestra cada paso, qué revisa, cómo terminó su último intento y cuánto tardó, con el enlace a su log; se actualiza solo cada vez que un paso termina.

GitHub además revisa la infraestructura con Checkov, junto con las revisiones propias de Puriy que están en `.github/checkov`, como la que impide que un permiso del pipeline le ponga la etiqueta de su entorno a lo de otro. Para correrlo igual en local:

```sh
docker run --rm -v "$PWD:/repo" -w /repo bridgecrew/checkov:3.4.14 \
  -d infra --framework terraform --external-checks-dir .github/checkov --compact --quiet
```

## Pruebas en cada entorno

No todas las pruebas corren en todas partes. Lo que revisa el código corre una sola vez, en el PR, antes de que llegue a cualquier entorno. Lo que revisa un entorno ya desplegado cambia según lo que ese entorno puede aguantar sin que se note.

| Prueba | PR | dev | qa | prod |
|---|---|---|---|---|
| Lint, pruebas de Go contra PostgreSQL real, Vitest y `terraform test` | siempre | — | — | — |
| Checkov, Trivy y gitleaks | siempre | Checkov sobre el plan | Checkov sobre el plan | Checkov sobre el plan |
| Costo con Infracost | siempre | aprobación si sube más de 20 USD | aprobación si sube más de 50 USD | aprobación siempre |
| Humo | — | después de cada despliegue | después de cada despliegue | después de cada despliegue |
| Carga: búsqueda, feriado y elegir servicio | — | a mano, 20 personas | a mano, 1 800 personas | nunca |
| Integridad de las ventas | — | a mano, 10 personas por 4 asientos | a mano, 300 personas por 40 asientos | nunca |
| Probar las historias a mano | — | con las rutas de ejemplo | con rutas creadas desde administración | no |

El humo sale en el resumen del despliegue, y también se lanza a mano desde Actions con «Humo» para revisar un entorno sin desplegarlo: revisa que la web cargue, que HTTP pase a HTTPS, las cabeceras de seguridad, el `config.json` del entorno, que la API responda y que llegue a PostgreSQL por TLS. Solo lee, por eso es lo único que corre en prod después de desplegar.

Las pruebas de carga se lanzan desde Actions con «Pruebas de carga», eligiendo el entorno y el escenario. Prod no aparece entre las opciones, y aunque alguien las corra desde su máquina, k6 se detiene al arrancar si la dirección no es la de local, dev o qa. En realidad prod no las necesita: integridad compra asientos de verdad, así que dejaría ventas falsas con su comprobante, y la carga haría escalar la API y la base solo para medir. Además, su WAF frena a una sola IP con tanto tráfico, que es justo lo que debe hacer con un ataque. QA tiene dos tareas sin Spot como prod y un WAF que deja pasar a k6, por eso las cifras que valen son las de qa. Dev va con poca gente porque su WAF es igual de estricto que el de prod: ahí solo se ve que el escenario funciona antes de gastar una corrida en qa. Las dos necesitan un viaje con asientos libres, creado antes desde administración.

## Desplegar

Cada merge a `dev`, `qa` o `main` despliega su entorno: dev, qa o prod. Antes de aplicar, Checkov revisa también el plan, con los valores que se conocen recién ahí. Infracost compara el costo con el último commit que de verdad llegó al entorno: si el aumento pasa de 20 USD al mes en dev o de 50 en qa, el despliegue espera una aprobación, y prod siempre la pide. Volver a encender dev no es un aumento; lo mergeado de noche, sí. Una excepción con `#checkov:skip` vale también en el plan, pero solo para el recurso de su módulo.

Los tres entornos usan los mismos módulos y cambian solo en tamaño. Dev es el más barato: una tarea Spot, logs de 30 días, la carga de rutas de ejemplo y se apaga de noche. QA queda en medio: dos tareas sin Spot, para ver antes de prod qué pasa cuando ECS reemplaza una, pero con la base y la caché en una sola zona para no pagar el doble; no tiene rutas de ejemplo, guarda los logs 90 días y su WAF deja pasar las pruebas de carga desde una sola máquina. Prod tiene la base Multi-AZ, Valkey con dos nodos, una NAT por zona, de 2 a 8 tareas, logs de un año y protección contra borrado.

Lo que de verdad se gasta se ve en Cost Explorer, separado por las etiquetas `Proyecto` y `Entorno` que `global` deja activas en Facturación. Facturación cuenta desde el día en que se activan y tarda hasta un día en mostrarlas; después, el gasto de cada entorno sale con:

```sh
aws ce get-cost-and-usage --time-period Start=2026-12-01,End=2026-12-31 --granularity MONTHLY \
  --metrics UnblendedCost --group-by Type=TAG,Key=Entorno \
  --filter '{"Tags":{"Key":"Proyecto","Values":["puriy-project"]}}'
```

Dev no se usa de noche, por eso se destruye entero a la medianoche de Lima y se vuelve a crear a las 7 con lo último que se mergeó. Un merge a dev entre la medianoche y las 7 no se despliega en ese momento: queda para las 7. Cada mañana dev amanece sin datos, así que hay que volver a crear las cuentas de prueba y cargar las rutas de ejemplo desde administración. Para usarlo de noche se lanza «Despliegue» a mano sobre dev desde Actions, y «Apagado nocturno» lo vuelve a apagar. GitHub puede atrasar o saltarse un horario cuando tiene mucha carga; si a la mañana dev no está, se lanza el despliegue a mano.

`infra/global`, con los permisos del pipeline, la zona DNS y el repositorio de imágenes, no se despliega solo: se aplica a mano antes de mergear el PR que lo cambia, porque los entornos dependen de él.

La imagen de la API se construye una sola vez. Su etiqueta es el hash de git de la carpeta `backend`, así el mismo código tiene la misma etiqueta aunque el commit de qa o de main sea otro. Dev la construye para ARM y la sube a ECR si todavía no está. Qa y prod despliegan exactamente esa misma imagen y fallan si no la encuentran, porque eso quiere decir que el código no pasó por dev.

La web se publica en cada push, aunque la infraestructura no cambie: el pipeline la construye, la sube al bucket del entorno e invalida la caché de CloudFront. Los archivos de `assets/` llevan un hash en el nombre y se guardan un año; `index.html` no se guarda. El `config.json` de cada entorno, con sus clientes de Cognito, lo escribe Terraform, así el mismo build sirve en los tres.

Los tres entornos viven en una misma cuenta de AWS. Casi todo se limita por el nombre o la etiqueta de cada entorno, pero CloudFront no lo permite: una distribución, su origen privado y sus políticas no aceptan condiciones por etiqueta ni llevan el entorno en su ARN. Lo que protege a prod es que su rol solo lo asume la rama `main`. Separar cada entorno en su propia cuenta cerraría ese límite.

Para planear un entorno en local hacen falta la cuenta y la etiqueta de la imagen:

```sh
export TF_VAR_cuenta_id=<cuenta de AWS>
export TF_VAR_etiqueta_backend=$(git rev-parse HEAD:backend)
terraform -chdir=infra/entornos/dev init
terraform -chdir=infra/entornos/dev plan -lock=false
```

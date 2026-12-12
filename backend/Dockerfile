# Go compila para la arquitectura de destino desde la máquina que construye, así la imagen para ARM
# de Fargate sale sin emular nada.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS compilacion
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /salida/ ./cmd/api ./cmd/migrar ./cmd/trabajador

# La misma imagen corre la API, las migraciones antes de ella con el programa migrar y el
# trabajador del núcleo con el programa trabajador.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=compilacion /salida/api /salida/migrar /salida/trabajador /
EXPOSE 8080
ENTRYPOINT ["/api"]

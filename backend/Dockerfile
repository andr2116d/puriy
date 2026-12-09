# Go compila para la arquitectura de destino desde la máquina que construye, así la imagen para ARM
# de Fargate sale sin emular nada.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS compilacion
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /salida/ ./cmd/api ./cmd/migrar

# La misma imagen corre la API y, antes de ella, las migraciones con el programa migrar.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=compilacion /salida/api /salida/migrar /
EXPOSE 8080
ENTRYPOINT ["/api"]

# Go compila para la arquitectura de destino desde la máquina que construye, así la imagen para ARM
# de Fargate sale sin emular nada.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS compilacion
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=compilacion /api /api
EXPOSE 8080
ENTRYPOINT ["/api"]

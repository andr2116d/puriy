FROM golang:1.27-alpine AS compilacion
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=compilacion /api /api
EXPOSE 8080
ENTRYPOINT ["/api"]

# Build estatico do analysis-service (lado Go do split). Sem CGO: um binario
# auto-contido que roda numa imagem minima. O go.mod nao tem dependencia externa,
# entao o build e offline e rapido — nada de baixar modulos.
FROM golang:1.23-alpine AS build
WORKDIR /src
# go.mod primeiro: aproveita o cache de camadas quando muda so o codigo.
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
    -o /out/analysis-service ./cmd/analysis-service

# Runtime enxuto. Alpine (e nao distroless) de proposito: roda como root e escreve
# sem atrito no volume do store montado pelo compose.
FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/analysis-service /app/analysis-service
# Casa com WHYJVM_ADDR=:9090 do .env e com o forward.url do playground.
EXPOSE 9090
ENTRYPOINT ["/app/analysis-service"]

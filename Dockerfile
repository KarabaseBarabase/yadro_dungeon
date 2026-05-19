# Build stage
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/dungeon ./cmd/dungeon

# Runtime stage
FROM scratch
WORKDIR /app
COPY --from=build /out/dungeon /app/dungeon
ENTRYPOINT ["/app/dungeon"]
CMD ["-config", "/app/config.json", "-events", "/app/events"]

# ETAPA 1: Compilación (Builder)
FROM golang:1.25-alpine AS builder

# Establecemos el directorio de trabajo dentro del contenedor
WORKDIR /app

# Copiamos los archivos de dependencias y las descargamos
COPY go.mod go.sum ./
RUN go mod download

# Copiamos todo el código fuente
COPY . .

# Compilamos el binario de forma estática (Sin dependencias externas de C)
RUN CGO_ENABLED=0 GOOS=linux go build -o /api-server ./cmd/api/main.go

# ETAPA 2: Producción (Imagen súper ligera)
FROM alpine:latest

WORKDIR /
# Copiamos SOLO el binario compilado de la etapa 1
COPY --from=builder /api-server /api-server

# Exponemos el puerto de la API
EXPOSE 8080

# Ejecutamos el binario
CMD ["/api-server"]
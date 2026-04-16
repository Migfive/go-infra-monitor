# Usamos una imagen ligera de Go
FROM golang:1.21-alpine

# Seteamos el directorio de trabajo
WORKDIR /app

# Copiamos los archivos del módulo
COPY go.mod ./
RUN go mod download

# Copiamos el código fuente
COPY *.go ./

# Compilamos la aplicación
RUN go build -o /infra-monitor

# Ejecutamos
CMD ["/infra-monitor"]
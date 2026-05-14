FROM golang:1.26-alpine

RUN apk add --no-cache ca-certificates curl && \
    curl -sSfL https://raw.githubusercontent.com/air-verse/air/master/install.sh | sh -s -- -b /usr/local/bin

WORKDIR /app
COPY go.mod ./
RUN go mod download

EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

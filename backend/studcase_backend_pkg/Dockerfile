FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN apk add --no-cache git build-base
RUN go mod download
RUN go build -o studcase ./cmd/studcase
VOLUME ["/app/data"]
EXPOSE 3000
CMD ["./studcase"]

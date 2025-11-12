FROM golang:1.20-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN apk add --no-cache git
RUN go mod download
COPY . .
RUN go build -o /studcase ./cmd/studcase
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /studcase /usr/local/bin/studcase
COPY data /app/data
EXPOSE 3000
CMD ["/usr/local/bin/studcase"]

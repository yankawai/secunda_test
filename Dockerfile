FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/emailmock ./cmd/emailmock

FROM alpine:3.20 AS api
RUN adduser -D -H taskforge
WORKDIR /app
COPY --from=build /out/api /app/api
COPY config.example.yaml /app/config.yaml
USER taskforge
EXPOSE 8080
ENTRYPOINT ["/app/api"]

FROM alpine:3.20 AS emailmock
RUN adduser -D -H taskforge
WORKDIR /app
COPY --from=build /out/emailmock /app/emailmock
USER taskforge
EXPOSE 8081
ENTRYPOINT ["/app/emailmock"]

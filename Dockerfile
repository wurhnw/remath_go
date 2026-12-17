# первый этап - сборка go-приложения
FROM golang:1.25.0-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG APP
RUN CGO_ENABLED=0 go build -buildvcs=false -o /app ./cmd/${APP}

# второй этап — запуск готового приложения
FROM alpine:3.22
WORKDIR /srv
COPY --from=build /app ./app
COPY config.docker.yaml .
COPY internal/pb/swagger ./internal/pb/swagger
USER 10001
ENTRYPOINT ["./app"]
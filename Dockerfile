FROM golang:1.23-alpine AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

ARG SERVICE
COPY ${SERVICE}/ ./${SERVICE}/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -o /service ./${SERVICE}

FROM alpine:3.21
COPY --from=build /service /service
ENTRYPOINT ["/service"]
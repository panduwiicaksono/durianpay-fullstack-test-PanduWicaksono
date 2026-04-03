FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY backend/go.mod backend/go.sum ./backend/
WORKDIR /app/backend
RUN go mod download

COPY backend/. ./
COPY openapi.yaml /app/openapi.yaml

RUN go build -o /payment-dashboard main.go

FROM alpine:3.20

WORKDIR /app/backend

COPY --from=builder /payment-dashboard /usr/local/bin/payment-dashboard
COPY --from=builder /app/openapi.yaml /app/openapi.yaml

ENV HTTP_ADDR=:8080
ENV OPENAPIYAML_LOCATION=../openapi.yaml
ENV JWT_SECRET=your-very-secret
ENV JWT_EXPIRED=24h

EXPOSE 8080

CMD ["payment-dashboard"]

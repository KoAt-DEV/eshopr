# ============= building ===============
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -trimpath -o /eshopr ./cmd/app

# =============== final =================

FROM alpine:3.21 AS final

RUN apk --no-cache add ca-certificates curl

COPY --from=builder /eshopr /eshopr

EXPOSE 8080

ENTRYPOINT ["/eshopr"]
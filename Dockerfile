FROM golang:1.22-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/gps-tracker-backend .

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder /out/gps-tracker-backend /app/gps-tracker-backend

EXPOSE 8080
ENV PORT=8080

ENTRYPOINT ["/app/gps-tracker-backend"]

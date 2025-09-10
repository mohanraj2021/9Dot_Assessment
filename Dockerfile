FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o fileuploader main.go

FROM alpine
COPY .env .env
COPY --from=builder /app/fileuploader .
EXPOSE 2207
CMD ["./fileuploader"]    
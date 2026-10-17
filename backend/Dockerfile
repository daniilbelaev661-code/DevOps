FROM golang:1.26-bookworm

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o /app/backend .
CMD ["/app/backend"]
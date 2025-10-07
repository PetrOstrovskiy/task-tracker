FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o task-tracker

EXPOSE 8080

CMD ["sh", "-c", "sleep 5 && ./task-tracker"]
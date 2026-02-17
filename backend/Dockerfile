FROM golang:1.20-alpine
WORKDIR /app
COPY go.mod ./
COPY . .
RUN go build -o /ultimabbs ./cmd/ultimabbs
EXPOSE 8080
ENTRYPOINT ["/ultimabbs"]

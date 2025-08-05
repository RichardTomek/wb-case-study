FROM golang:1.24-bullseye

ENV CGO_ENABLED=1
ENV GO111MODULE=on
ENV DB_PATH=case.db
ENV PORT=8080

RUN apt-get update && apt-get install -y \
    gcc \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./

RUN go build -o /whalebone_case .

EXPOSE 8080

CMD ["/whalebone_case"]

FROM golang:tip-alpine3.25 AS base

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o ant

CMD ["/build/ant"]

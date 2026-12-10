FROM golang:1.27.5-alpine

RUN apk add --no-cache ca-certificates git unzip

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go install tool && go build -o /usr/local/bin/goreportcard .

WORKDIR /data
ENV GRC_DATABASE_PATH=/data/db
EXPOSE 8000
VOLUME ["/data"]
CMD ["goreportcard"]

FROM golang:1.26-alpine

WORKDIR /app

ENV GO111MODULE=on
ENV GOOS=linux
ENV CGO_ENABLED=0

RUN apk add --no-cache build-base ca-certificates git

COPY configs/development.env .
COPY go.mod .
COPY go.sum .

COPY . .

RUN go install github.com/cosmtrek/air@v1.28.0
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.2
# RUN go get github.com/newrelic/go-agent/v3/newrelic
# RUN go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest


EXPOSE 9000

CMD ["air", "-c", ".air.toml"]

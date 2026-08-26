FROM golang:1.23.12

ENV GOPROXY=off GOSUMDB=off CGO_ENABLED=0

WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .

RUN go build -mod=vendor -o /bin/biogas ./cmd/biogas

CMD ["/bin/biogas"]

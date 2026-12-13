FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /docker-volume-sshfs .
CMD ["/docker-volume-sshfs"]

FROM alpine
RUN apk add --no-cache sshfs
RUN mkdir -p /run/docker/plugins /mnt/state /mnt/volumes
COPY --from=builder /docker-volume-sshfs /docker-volume-sshfs
CMD ["/docker-volume-sshfs"]

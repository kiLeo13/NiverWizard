FROM golang:1.27.4 AS builder
LABEL maintainer="Leonardo"

ARG TARGETOS="linux"
ARG TARGETARCH="amd64"
ARG CGO_ENABLED=1
WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} CGO_ENABLED=${CGO_ENABLED} \
    go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/api && \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} CGO_ENABLED=${CGO_ENABLED} \
    go build -trimpath -ldflags="-s -w" -o /app/cli ./cmd/cli

FROM gcr.io/distroless/base-debian13:nonroot

EXPOSE 8080

COPY --from=builder /app/server /app/server
COPY --from=builder /app/cli /app/cli

USER nonroot
ENTRYPOINT [ "/app/server" ]

FROM golang:1.27.2 AS build

ARG TARGETARCH
ARG TARGETOS

WORKDIR /src

#! DEPS
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

#! BUILD
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOARCH=${TARGETARCH} GOOS=${TARGETOS} \
    go build -trimpath -ldflags="-s -w" -o /out/bin .

FROM alpine:3.24.2

WORKDIR /app
COPY --from=build /out/bin .

#! USER
RUN addgroup -g 65532 -S nonroot && \
    adduser -u 65532 -S -D -H -G nonroot nonroot
USER 65532:65532

ENTRYPOINT ["/app/bin"]
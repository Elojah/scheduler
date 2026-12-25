# The client, built once whatever the target: it is static files.
FROM --platform=$BUILDPLATFORM node:24-alpine AS client
WORKDIR /client
COPY cmd/client/package.json cmd/client/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY cmd/client/ ./
RUN npm run build

# Pure Go, SQLite included: cross-compiled, such as by docker buildx build --platform linux/arm64.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder
WORKDIR /scheduler
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/scheduler/ ./cmd/scheduler/
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /bin/scheduler ./cmd/scheduler
# scratch has no mkdir: the database's directory, whose owner a new volume takes.
RUN mkdir /data

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=65532:65532 /data /data
COPY --from=client /client/dist /static
COPY --from=builder /bin/scheduler /scheduler
ENV ADDRESS=:8080 DATABASE=/data/scheduler.db STATIC=/static
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/scheduler"]

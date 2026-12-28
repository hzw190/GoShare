FROM node:24-bookworm-slim AS ui
WORKDIR /src
COPY package.json pnpm-lock.yaml ./
COPY scripts/ scripts/
RUN corepack pnpm@10.20.0 install --frozen-lockfile
COPY LICENSE THIRD_PARTY_NOTICES.txt ./
COPY web/ web/
COPY public/ public/
RUN corepack pnpm@10.20.0 run build

FROM golang:1.27-bookworm AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY server/ server/
COPY --from=ui /src/dist ./dist
RUN CGO_ENABLED=0 go test ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app . && mkdir -p /var/goshare

FROM scratch
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server --chown=65532:65532 /var/goshare /data
COPY --from=server /app /goshare
USER 65532:65532
ENV GOSHARE_DATA=/data GOSHARE_ADDR=0.0.0.0:8787
EXPOSE 8787
ENTRYPOINT ["/goshare"]

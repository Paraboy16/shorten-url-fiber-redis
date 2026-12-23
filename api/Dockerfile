FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# The cache keeps compiled dependencies, so a rebuild only compiles what changed.
RUN --mount=type=cache,target=/root/.cache/go-build \
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /shorten-api .

FROM alpine:3.23
RUN adduser -D -H app
COPY --from=build /shorten-api /usr/local/bin/shorten-api
USER app
EXPOSE 3000
HEALTHCHECK --interval=10s --timeout=3s --start-period=20s --start-interval=1s \
  CMD wget -qO /dev/null http://127.0.0.1:3000/health || exit 1
CMD ["shorten-api"]

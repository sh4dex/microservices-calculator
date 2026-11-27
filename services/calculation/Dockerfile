# Build context is the repo root: go.work needs every module.
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.work* ./
# Dependencies come first, so a code change reuses the downloaded modules.
COPY libs/httpkit/go.mod libs/httpkit/go.sum libs/httpkit/
COPY services/calculation/go.mod services/calculation/go.sum services/calculation/
COPY services/session/go.mod services/session/go.sum services/session/
COPY services/history/go.mod services/history/go.sum services/history/
COPY services/analytics/go.mod services/analytics/go.sum services/analytics/
RUN go mod download
COPY libs/ libs/
COPY services/ services/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./services/calculation/cmd/server

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/server /server
ENV GIN_MODE=release
ENTRYPOINT ["/server"]

# Build context is the repo root: go.work needs every module.
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.work* ./
COPY libs/ libs/
COPY services/ services/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./services/calculation/cmd/server

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/server /server
ENV GIN_MODE=release
ENTRYPOINT ["/server"]

# Build stage. Override GO_IMAGE to use a registry mirror.
ARG GO_IMAGE=golang:1.26.11
FROM ${GO_IMAGE} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/factory ./cmd/factory

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
COPY --from=build /out/factory /factory
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]

FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/gaslique ./cmd/gaslique

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/gaslique /gaslique
ENTRYPOINT ["/gaslique"]

FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod main.go ./
RUN go mod download github.com/lib/pq && gofmt -w main.go && CGO_ENABLED=0 go build -o /out/app .
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
COPY index.html /static/index.html
ENTRYPOINT ["/app"]

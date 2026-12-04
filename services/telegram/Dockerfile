FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod client.go main.go service_test.go posts.go posts_test.go history.go history_test.go management.go management_test.go ./
RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go test ./... && CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -trimpath -o /app . && mkdir /state && touch /state/.keep
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /app /app
COPY --from=build --chown=65532:65532 /state /state
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app"]

FROM golang:1.25.0-alpine AS builder
WORKDIR /src
COPY main.go ./
RUN CGO_ENABLED=0 GO111MODULE=off go build -trimpath -o /out/upstream main.go

FROM alpine:3.21
COPY --from=builder /out/upstream /usr/local/bin/upstream
USER 65532:65532
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/upstream"]

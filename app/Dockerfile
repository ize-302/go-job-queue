FROM golang:1.27-alpine AS builder
WORKDIR /src

COPY go.mod go.sum .
RUN go mod download

COPY . .

ARG SERVICE=api
RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/server \
	./cmd/${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /

COPY --from=builder /out/server /server

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]

FROM golang:1.27.5-alpine AS build

ARG version=unknown

RUN apk update && \
		apk add git

WORKDIR /go/src

COPY go.mod go.sum ./
RUN go mod download && \
		go mod verify

COPY . .

RUN module_path=$(go list -m) && \
	go build \
		-o /go/bin/go-pokestop-map \
		-ldflags "-X ${module_path}/cmd/version.version=$version" \
		.

FROM alpine:3.25

RUN addgroup -S app && adduser -S -G app app

COPY --from=build /go/bin/go-pokestop-map /usr/local/bin/go-pokestop-map

WORKDIR /var/lib/go-pokestop-map
RUN chown app:app /var/lib/go-pokestop-map

USER app

ENTRYPOINT ["/usr/local/bin/go-pokestop-map"]

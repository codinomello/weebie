FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /weebie ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /weebie /usr/local/bin/weebie
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/weebie"]

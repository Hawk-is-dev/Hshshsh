FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /bot ./cmd/bot

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /bot /bot
CMD ["/bot"]

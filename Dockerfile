FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY backend ./backend
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/nusapanel ./backend

FROM alpine:3.21
RUN addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app app && mkdir -p /data/uploads && chown -R app:app /data
COPY --from=build /out/nusapanel /usr/local/bin/nusapanel
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/nusapanel"]

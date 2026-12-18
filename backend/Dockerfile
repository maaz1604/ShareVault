FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /server .

FROM alpine:3.23
WORKDIR /app
RUN mkdir /app/uploads && chown 10001:10001 /app/uploads
COPY --from=build /server /app/server
USER 10001:10001
ENV GIN_MODE=release
EXPOSE 8080
ENTRYPOINT ["/app/server"]

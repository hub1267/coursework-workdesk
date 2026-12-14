FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /workdesk ./cmd/api
FROM alpine:3.23
COPY --from=build /workdesk /workdesk
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/workdesk"]

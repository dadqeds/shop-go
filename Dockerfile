FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/shop ./cmd/server && CGO_ENABLED=0 go build -o /bin/shop-seed ./cmd/seed

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /bin/shop /bin/shop-seed /usr/local/bin/
COPY migrations ./migrations
CMD ["shop"]

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY  ./14-docker .
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:latest
COPY --from=build /app /app
CMD [ "/app" ]



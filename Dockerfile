FROM golang:1.27@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a

LABEL maintainer="andygrunwald@gmail.com"

# Default HTTP Webserver port
EXPOSE 8080

# Default software buzzer emulation port
EXPOSE 8181

WORKDIR /go/src/app
COPY . .

RUN go build -o twb-websocket

ENTRYPOINT ["./twb-websocket"]
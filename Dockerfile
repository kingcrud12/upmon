FROM golang:1.27 AS build

WORKDIR /app

COPY go.mod ./

COPY cmd ./cmd

COPY internal ./internal 

RUN CGO_ENABLED=0 go build -o /upmon ./cmd

FROM alpine:3.22

RUN adduser -D -H upmon

COPY --from=build /upmon /usr/local/bin/upmon

USER upmon

ENV HOST=0.0.0.0 PORT=3010

CMD [ "upmon" ]
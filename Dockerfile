FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

COPY guestbook /usr/local/bin/guestbook
COPY web/ /web

EXPOSE 8080

ENV DATA_DIR=/data
ENV ADDR=:8080

VOLUME ["/data"]

ENTRYPOINT ["guestbook"]

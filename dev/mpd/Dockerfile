FROM alpine:3.25
RUN apk add --no-cache mpd
COPY mpd.conf /etc/mpd.conf
USER mpd
ENTRYPOINT ["mpd", "--no-daemon", "--stderr", "/etc/mpd.conf"]

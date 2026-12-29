FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
ARG TARGETARCH
# Built before the image, see "make docker-up". CI artifacts lose the executable bit.
COPY --chmod=755 backend/bin/linux-$TARGETARCH/opencloud-cast /usr/local/bin/opencloud-cast
COPY frontend/packages/web-app-cast/dist/ /web/apps/cast/
COPY frontend/packages/web-app-cast-server/dist/ /web/apps/cast-server/
EXPOSE 9112
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --start-interval=1s CMD ["opencloud-cast", "health"]
ENTRYPOINT ["opencloud-cast", "server"]

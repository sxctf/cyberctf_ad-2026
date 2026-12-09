FROM registry.ctflab.local/ctffinal122026/alpine:3.16
RUN apk add --no-cache ca-certificates imagemagick
WORKDIR /app
COPY server /app/server
RUN mkdir -p /data/uploads
ENV DB_PATH=/data/app.db
ENV UPLOAD_DIR=/data/uploads
ENV LISTEN=:8080
EXPOSE 8080
CMD ["/app/server"]

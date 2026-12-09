FROM registry.ctflab.local/ctffinal122026/alpine:3.20
RUN apk add --no-cache ca-certificates
COPY otp /otp
ENV LISTEN=:8081
EXPOSE 8081
USER nobody
CMD ["/otp"]

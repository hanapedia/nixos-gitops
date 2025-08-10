# Containerfile
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY bin/nixgitopsd /usr/local/bin/nixgitopsd
ENTRYPOINT ["/usr/local/bin/nixgitopsd"]
CMD ["daemon","--config","/etc/nixgitops/config.yaml"]

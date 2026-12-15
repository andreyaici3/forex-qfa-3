# Build the Linux binary locally before building this image (see commands below).
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --chown=nonroot:nonroot bin/api /app/api

EXPOSE 8080
ENTRYPOINT ["/app/api"]

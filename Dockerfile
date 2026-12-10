# syntax=docker/dockerfile:1

# Build stage: static, reproducible binary.
FROM golang:1.27.5-alpine@sha256:cf2fc05a29c7c40e7e14c6528ed5ca016d2b82daa1104c8004d9679589c7ed4d AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o /out/sharebox ./cmd/sharebox

# Runtime stage: no shell, no package manager, non-root.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/sharebox /sharebox
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["/sharebox", "healthcheck"]
ENTRYPOINT ["/sharebox"]
CMD ["serve"]

# One image recipe for every Go binary in the workspace; pick it with --build-arg SERVICE=<module dir>.
# Built from the repo root so go.work can resolve sibling modules.
FROM golang:1.24 AS build
ARG SERVICE
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o /out/app ./${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]

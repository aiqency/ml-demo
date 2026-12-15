FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/server /server
COPY model/artifacts/fraud_model.json /model/fraud_model.json
ENV HTTP_ADDR=:8080 MODEL_PATH=/model/fraud_model.json
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 CMD ["/server", "--healthcheck"]
ENTRYPOINT ["/server"]

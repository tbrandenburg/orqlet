FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY gateway ./gateway
ARG ORQLET_VERSION=dev
RUN CGO_ENABLED=0 go build -mod=mod -ldflags="-X main.version=${ORQLET_VERSION}" -o /orqlet ./gateway

FROM scratch
COPY --from=build /orqlet /orqlet
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/orqlet"]

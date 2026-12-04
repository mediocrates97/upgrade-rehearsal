FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /demo .

FROM scratch
ARG APP_VERSION
ENV APP_VERSION=${APP_VERSION}
COPY --from=build /demo /app/demo
EXPOSE 8080
ENTRYPOINT ["/app/demo"]

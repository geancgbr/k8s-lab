# Stage 1: Build
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o k8s-lab-app .

FROM alpine:3.19
WORKDIR /app
COPY --from=build /app/k8s-lab-app .

ENV APP_PORT=8080
ENV APP_NAME=k8s-lab-app
ENV APP_VERSION=1.0.0
ENV DATA_DIR=/data

EXPOSE 8080

ENTRYPOINT ["./k8s-lab-app"]

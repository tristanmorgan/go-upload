FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -v -a -trimpath -ldflags="-w -s" -o /go-upload
RUN echo "nobody:x:65534:65534:nobody:/:/sbin/nologin" > /passwd
RUN echo "nogroup:x:65533:" > /group
RUN cat /etc/ssl/certs/ca-certificates.crt ca_cert.pem > /ca-certificates.crt

FROM scratch
USER nobody:nogroup
COPY --from=builder /passwd /etc/passwd
COPY --from=builder /group /etc/group
COPY --from=builder /ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /go-upload /go-upload
EXPOSE 22
ENTRYPOINT ["/go-upload"]

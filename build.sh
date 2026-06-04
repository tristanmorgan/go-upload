#!/bin/sh

# export DOCKER_HOST=ssh://tristan@inspirone.node.home.consul
unset DOCKER_HOST

TS_VAR=$(date +%s)
docker build --pull --progress plain --no-cache --platform=linux/arm64/v8 -t registry.service.home.consul/go-upload:$TS_VAR-arm64 .
docker push registry.service.home.consul/go-upload:$TS_VAR-arm64
docker build --pull --progress plain --no-cache --platform=linux/amd64 -t registry.service.home.consul/go-upload:$TS_VAR-amd64 .
docker push registry.service.home.consul/go-upload:$TS_VAR-amd64

docker manifest create registry.service.home.consul/go-upload:$TS_VAR --amend registry.service.home.consul/go-upload:$TS_VAR-arm64 --amend registry.service.home.consul/go-upload:$TS_VAR-amd64
docker manifest push registry.service.home.consul/go-upload:$TS_VAR
docker manifest rm registry.service.home.consul/go-upload:$TS_VAR

docker manifest create registry.service.home.consul/go-upload:latest --amend registry.service.home.consul/go-upload:$TS_VAR-arm64 --amend registry.service.home.consul/go-upload:$TS_VAR-amd64
docker manifest push registry.service.home.consul/go-upload:latest
docker manifest rm registry.service.home.consul/go-upload:latest

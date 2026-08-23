#!/usr/bin/env sh
set -eu
IMAGE=""
PLATFORM=""
docker build --platform "" -f benzhi.Dockerfile -t ":latest" .
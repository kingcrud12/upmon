#!/usr/bin/env bash
set -euo pipefail

read() {
  aws ssm get-parameter --name "/monitoring/dev/$1" \
    --with-decryption --query Parameter.Value --output text
}

SITES=$(lire SITES)
INTERVALLE=$(lire INTERVALLE)
export SITES INTERVALLE

docker compose up -d --build
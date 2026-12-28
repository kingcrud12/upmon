#!/usr/bin/env bash
set -euo pipefail

lire() {
  aws ssm get-parameter --name "/monitoring/dev/$1" \
    --query Parameter.Value --output text
}

SITES=$(lire SITES)
INTERVALLE=$(lire INTERVALLE)

kubectl create configmap upmon \
  --from-literal=HOST=0.0.0.0 \
  --from-literal=PORT=8087 \
  --from-literal=SITES="$SITES" \
  --from-literal=INTERVALLE="$INTERVALLE" \
  --dry-run=client -o yaml | kubectl apply -f -

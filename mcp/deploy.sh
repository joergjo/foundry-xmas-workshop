#!/usr/bin/env bash
set +x
set -euo pipefail

: "${RESOURCE_GROUP:?Set RESOURCE_GROUP to the deployment resource group}"
: "${LOCATION:?Set LOCATION to an Azure region supporting ACA Express}"
: "${SANTA_API_KEY_1:?Set SANTA_API_KEY_1}"
: "${SANTA_API_KEY_2:?Set SANTA_API_KEY_2}"

if [[ -z "${SANTA_API_KEY_1//[[:space:]]/}" || -z "${SANTA_API_KEY_2//[[:space:]]/}" ]]; then
    printf 'API keys must not be blank.\n' >&2
    exit 1
fi

APP_NAME="${APP_NAME:-santa-mcp}"
ENVIRONMENT_NAME="${ENVIRONMENT_NAME:-santa-mcp-env}"
IMAGE_NAME="${IMAGE_NAME:-joergjo/santa-mcp}"
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
IMAGE_TAG="${IMAGE_TAG:-$(git -C "$SCRIPT_DIR" rev-parse --short HEAD)}"

command -v az >/dev/null || { printf 'Azure CLI is required.\n' >&2; exit 1; }
AZURE_SUBSCRIPTION_ID="$(az account show --query id --output tsv)"

printf 'Deploying %s:%s to %s in %s.\n' "$IMAGE_NAME" "$IMAGE_TAG" "$RESOURCE_GROUP" "$LOCATION"
az provider register --namespace Microsoft.App \
    --subscription "$AZURE_SUBSCRIPTION_ID" --wait --only-show-errors --output none

az group create --name "$RESOURCE_GROUP" --location "$LOCATION" \
    --subscription "$AZURE_SUBSCRIPTION_ID" --only-show-errors --output none

az containerapp env create \
    --name "$ENVIRONMENT_NAME" \
    --resource-group "$RESOURCE_GROUP" \
    --location "$LOCATION" \
    --environment-mode express \
    --logs-destination none \
    --subscription "$AZURE_SUBSCRIPTION_ID" --only-show-errors --output none

az containerapp create \
    --name "$APP_NAME" \
    --resource-group "$RESOURCE_GROUP" \
    --environment "$ENVIRONMENT_NAME" \
    --image "$IMAGE_NAME:$IMAGE_TAG" \
    --ingress external \
    --target-port 8080 \
    --transport http \
    --cpu 0.25 --memory 0.5Gi \
    --min-replicas 0 --max-replicas 1 \
    --secrets "santa-api-key-1=$SANTA_API_KEY_1" "santa-api-key-2=$SANTA_API_KEY_2" \
    --env-vars SANTA_API_KEY_1=secretref:santa-api-key-1 SANTA_API_KEY_2=secretref:santa-api-key-2 \
    --subscription "$AZURE_SUBSCRIPTION_ID" --only-show-errors --output none

FQDN="$(az containerapp show \
    --name "$APP_NAME" --resource-group "$RESOURCE_GROUP" \
    --subscription "$AZURE_SUBSCRIPTION_ID" \
    --query properties.configuration.ingress.fqdn --output tsv)"
if [[ -z "$FQDN" ]]; then
    printf 'Deployment did not return an ingress hostname.\n' >&2
    exit 1
fi
printf 'MCP endpoint: https://%s/mcp\nHealth endpoint: https://%s/healthz\n' "$FQDN" "$FQDN"

#!/bin/bash
# Build script for Hermes Windows Agent
# Usage: ./build.sh [dev|prod]
#
# Dev:   ./build.sh dev   → localhost gateway, test-token
# Prod:  ./build.sh prod  → requires GATEWAY_URL, MACHINE_TOKEN env vars

set -e

MODE="${1:-dev}"

if [ "$MODE" = "dev" ]; then
  GATEWAY_URL="http://localhost:8642"
  MACHINE_TOKEN="dev-token-$(uuidgen | head -c 8)"
  AGENT_ID="karn"
  OUTPUT="hermes-agent-dev.exe"
else
  if [ -z "$GATEWAY_URL" ] || [ -z "$MACHINE_TOKEN" ]; then
    echo "Error: GATEWAY_URL and MACHINE_TOKEN must be set for production build"
    echo "  GATEWAY_URL=$GATEWAY_URL"
    echo "  MACHINE_TOKEN=<hidden>"
    exit 1
  fi
  AGENT_ID="${AGENT_ID:-karn}"
  OUTPUT="hermes-agent.exe"
fi

echo "Building Hermes Windows Agent"
echo "  Mode:    $MODE"
echo "  Gateway: $GATEWAY_URL"
echo "  AgentID: $AGENT_ID"
echo "  Output:  $OUTPUT"
echo

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -ldflags "\
    -X main.gatewayURL=$GATEWAY_URL \
    -X main.machineToken=$MACHINE_TOKEN \
    -X main.agentID=$AGENT_ID" \
  -o "$OUTPUT" .

echo "Built: $OUTPUT ($(du -h "$OUTPUT" | cut -f1))"
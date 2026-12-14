#!/usr/bin/env bash
# One-command bootstrap for a NEW project on a NEW (or existing) VPS:
# create/reuse a Cloudflare Tunnel -> install cloudflared over SSH ->
# publish subdomain route + DNS -> enforce HTTPS -> verify public endpoint.
#
# Usage:
#   ./scripts/cf-tunnel-bootstrap.sh \
#     --name blog-prod \
#     --hostname blog.example.com \
#     --service http://127.0.0.1:8081 \
#     --ssh root@203.0.113.10 --ssh-port 22 --ssh-key ~/.ssh/id_ed25519
#
# Flags:
#   --name          Cloudflare Tunnel name (required)
#   --hostname      Public FQDN under CF_ROOT_DOMAIN (required)
#   --service       Origin URL reachable on the VPS (required)
#   --ssh           SSH target user@host (required unless --skip-vps)
#   --ssh-port      SSH port (default: 22)
#   --ssh-key       Path to SSH private key (optional if in ssh-agent/config)
#   --health-path   Path checked after publish (default: /health)
#   --skip-vps      Only create/reuse tunnel + route + DNS (skip SSH install)
#   --force-reinstall  Replace an existing cloudflared systemd service on VPS
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
API_BASE="https://api.cloudflare.com/client/v4"

ov_field() {
  command -v ov >/dev/null 2>&1 || return 0
  ov privacy resolve credential cloudflare "$1" -o json 2>/dev/null \
    | python3 -c 'import sys,json
try:
    d = json.load(sys.stdin).get("result")
    print((d.get("value", "") if isinstance(d, dict) else str(d or "")).strip())
except Exception:
    pass' 2>/dev/null || true
}

TUNNEL_NAME=""
HOSTNAME=""
SERVICE=""
SSH_TARGET=""
SSH_PORT="22"
SSH_KEY=""
HEALTH_PATH="/health"
SKIP_VPS=0
FORCE_REINSTALL=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --name) TUNNEL_NAME="$2"; shift 2 ;;
    --hostname) HOSTNAME="$2"; shift 2 ;;
    --service) SERVICE="$2"; shift 2 ;;
    --ssh) SSH_TARGET="$2"; shift 2 ;;
    --ssh-port) SSH_PORT="$2"; shift 2 ;;
    --ssh-key) SSH_KEY="$2"; shift 2 ;;
    --health-path) HEALTH_PATH="$2"; shift 2 ;;
    --skip-vps) SKIP_VPS=1; shift ;;
    --force-reinstall) FORCE_REINSTALL=1; shift ;;
    -h|--help) sed -n '2,20p' "$0"; exit 0 ;;
    *) echo "Unknown flag: $1" >&2; exit 1 ;;
  esac
done

CF_API_TOKEN="${CF_API_TOKEN:-$(ov_field api_token)}"
CF_ACCOUNT_ID="${CF_ACCOUNT_ID:-$(ov_field account_id)}"
ROOT_DOMAIN="${CF_ROOT_DOMAIN:-$(ov_field root_domain)}"
export CF_API_TOKEN CF_ACCOUNT_ID CF_ROOT_DOMAIN

if [[ -z "${CF_API_TOKEN:-}" || -z "${CF_ACCOUNT_ID:-}" || -z "${ROOT_DOMAIN:-}" || -z "$TUNNEL_NAME" || -z "$HOSTNAME" || -z "$SERVICE" ]]; then
  echo "Error: CF_API_TOKEN, CF_ACCOUNT_ID, CF_ROOT_DOMAIN (env or OV) and --name, --hostname, --service are required." >&2
  exit 1
fi
if [[ "$SKIP_VPS" -eq 0 && -z "$SSH_TARGET" ]]; then
  echo "Error: --ssh user@host is required unless --skip-vps is set." >&2
  exit 1
fi

cf_api() {
  local method="$1"
  local path="$2"
  local body="${3:-}"
  local tmp code
  tmp="$(mktemp)"
  if [[ -n "$body" ]]; then
    code="$(curl -sS -o "$tmp" -w '%{http_code}' -X "$method" "${API_BASE}${path}" \
      -H "Authorization: Bearer ${CF_API_TOKEN}" -H "Content-Type: application/json" --data "$body")"
  else
    code="$(curl -sS -o "$tmp" -w '%{http_code}' -X "$method" "${API_BASE}${path}" \
      -H "Authorization: Bearer ${CF_API_TOKEN}")"
  fi
  if [[ "$code" != "200" ]]; then
    echo "Error: Cloudflare API ${method} ${path} returned HTTP ${code}:" >&2
    python3 -c 'import json,sys
try:
    d=json.load(open(sys.argv[1]))
    print(json.dumps(d.get("errors", d), ensure_ascii=False))
except Exception:
    print(open(sys.argv[1]).read()[:500])' "$tmp" >&2
    rm -f "$tmp"
    return 1
  fi
  cat "$tmp"
  rm -f "$tmp"
}

echo "[1/5] Ensuring Cloudflare Tunnel '${TUNNEL_NAME}' exists..."
EXISTING="$(cf_api GET "/accounts/${CF_ACCOUNT_ID}/cfd_tunnel?name=${TUNNEL_NAME}&is_deleted=false" \
  | python3 -c 'import json,sys; r=json.load(sys.stdin)["result"] or []; print(r[0]["id"] if r else "")')"
if [[ -n "$EXISTING" ]]; then
  TUNNEL_ID="$EXISTING"
  echo "      Reusing existing tunnel: $TUNNEL_ID"
else
  TUNNEL_ID="$(cf_api POST "/accounts/${CF_ACCOUNT_ID}/cfd_tunnel" \
    "$(python3 -c 'import json,sys; print(json.dumps({"name":sys.argv[1],"config_src":"cloudflare"}))' "$TUNNEL_NAME")" \
    | python3 -c 'import json,sys; print(json.load(sys.stdin)["result"]["id"])')"
  echo "      Created tunnel: $TUNNEL_ID"
fi

if [[ "$SKIP_VPS" -eq 0 ]]; then
  echo "[2/5] Installing and starting cloudflared on ${SSH_TARGET} (port ${SSH_PORT})..."
  TUNNEL_TOKEN="$(cf_api GET "/accounts/${CF_ACCOUNT_ID}/cfd_tunnel/${TUNNEL_ID}/token" \
    | python3 -c 'import json,sys; print(json.load(sys.stdin)["result"])')"

  SSH_OPTS=(-p "$SSH_PORT" -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=15)
  [[ -n "$SSH_KEY" ]] && SSH_OPTS+=(-i "$SSH_KEY")

  # Install binary + systemd unit without ever printing the tunnel token.
  ssh "${SSH_OPTS[@]}" "$SSH_TARGET" "bash -s" -- "$TUNNEL_ID" "$FORCE_REINSTALL" <<'REMOTE'
set -euo pipefail
TUNNEL_ID="$1"
FORCE="$2"
if systemctl cat cloudflared.service >/dev/null 2>&1 && systemctl is-enabled cloudflared >/dev/null 2>&1; then
  CURRENT_EXEC="$(systemctl cat cloudflared 2>/dev/null | grep '^ExecStart=' || true)"
  if [[ "$CURRENT_EXEC" != *"--token-file /etc/cloudflared/token"* && "$FORCE" != "1" ]]; then
    echo "Error: cloudflared.service already exists with a different config. Re-run with --force-reinstall to replace it." >&2
    exit 1
  fi
fi

if ! command -v cloudflared >/dev/null 2>&1; then
  ARCH="$(uname -m)"
  case "$ARCH" in
    x86_64) CF_ARCH="amd64" ;;
    aarch64|arm64) CF_ARCH="arm64" ;;
    *) echo "Unsupported CPU architecture: $ARCH" >&2; exit 1 ;;
  esac
  TMP_BIN="$(mktemp)"
  curl -fsSL --retry 3 -o "$TMP_BIN" "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-${CF_ARCH}"
  install -m 755 "$TMP_BIN" /usr/local/bin/cloudflared
  rm -f "$TMP_BIN"
fi

install -d -m 755 /etc/cloudflared

cat > /etc/systemd/system/cloudflared.service <<'EOF'
[Unit]
Description=Cloudflare Tunnel
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/cloudflared --no-autoupdate tunnel run --token-file /etc/cloudflared/token
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable cloudflared
echo "cloudflared unit prepared for tunnel $TUNNEL_ID"
REMOTE
  # Feed token via stdin on a dedicated SSH call so it never appears in process args.
  printf '%s\n' "$TUNNEL_TOKEN" | ssh "${SSH_OPTS[@]}" "$SSH_TARGET" \
    'umask 077 && cat > /etc/cloudflared/token && chmod 600 /etc/cloudflared/token && systemctl restart cloudflared'
  ssh "${SSH_OPTS[@]}" "$SSH_TARGET" \
    "for i in \$(seq 1 15); do journalctl -u cloudflared --since '-30s' --no-pager | grep -q 'Registered tunnel connection' && exit 0; sleep 2; done; journalctl -u cloudflared -n 20 --no-pager >&2; exit 1"
  unset TUNNEL_TOKEN
else
  echo "[2/5] Skipping VPS install (--skip-vps)."
fi

echo "[3/5] Publishing ${HOSTNAME} -> ${SERVICE}..."
CF_ACCOUNT_ID="$CF_ACCOUNT_ID" CF_TUNNEL_ID="$TUNNEL_ID" CF_ROOT_DOMAIN="$ROOT_DOMAIN" \
  "$SCRIPT_DIR/cf-tunnel-route.sh" add "$HOSTNAME" "$SERVICE"

echo "[4/5] Checking Always Use HTTPS on ${ROOT_DOMAIN}..."
ZONE_ID="$(cf_api GET "/zones?name=${ROOT_DOMAIN}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["result"][0]["id"])')"
if cf_api PATCH "/zones/${ZONE_ID}/settings/always_use_https" '{"value":"on"}' >/dev/null 2>&1; then
  echo "      Always Use HTTPS: enabled"
else
  echo "      Note: token lacks 'Zone Settings: Edit'; skipped. Zone-wide setting applies if already enabled in dashboard."
fi

if [[ "$SKIP_VPS" -eq 0 ]]; then
  echo "[5/5] Verifying https://${HOSTNAME}${HEALTH_PATH} from the VPS..."
  SSH_OPTS=(-p "$SSH_PORT" -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=15)
  [[ -n "$SSH_KEY" ]] && SSH_OPTS+=(-i "$SSH_KEY")
  ssh "${SSH_OPTS[@]}" "$SSH_TARGET" \
    "for i in \$(seq 1 10); do code=\$(curl -s -o /dev/null -w '%{http_code}' 'https://${HOSTNAME}${HEALTH_PATH}'); [ \"\$code\" = '200' ] && echo \"Public HTTPS status: 200\" && exit 0; sleep 3; done; echo \"Error: public HTTPS check returned \$code\" >&2; exit 1"
else
  echo "[5/5] Done (cloud-only mode)."
fi

echo "=================================================="
echo "Bootstrap complete"
echo "  Tunnel name : ${TUNNEL_NAME}"
echo "  Tunnel ID   : ${TUNNEL_ID}"
echo "  Public URL  : https://${HOSTNAME}"
echo "  Origin      : ${SERVICE}"
echo "=================================================="

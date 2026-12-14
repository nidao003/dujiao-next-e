#!/usr/bin/env bash
# Manage per-project public hostnames on the shared Cloudflare Tunnel + DNS.
# Usage:
#   ./scripts/cf-tunnel-route.sh list
#   ./scripts/cf-tunnel-route.sh add blog.example.com http://127.0.0.1:8081
#   ./scripts/cf-tunnel-route.sh remove blog.example.com
# Credentials & IDs come from env vars, or fall back to OV private credential `cloudflare`.
set -euo pipefail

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

ACTION="${1:-list}"
HOSTNAME_ARG="${2:-}"
SERVICE_ARG="${3:-}"

CF_API_TOKEN="${CF_API_TOKEN:-$(ov_field api_token)}"
CF_ACCOUNT_ID="${CF_ACCOUNT_ID:-$(ov_field account_id)}"
CF_TUNNEL_ID="${CF_TUNNEL_ID:-$(ov_field tunnel_id)}"
ROOT_DOMAIN="${CF_ROOT_DOMAIN:-$(ov_field root_domain)}"

if [[ -z "${CF_API_TOKEN:-}" || -z "${CF_ACCOUNT_ID:-}" || -z "${CF_TUNNEL_ID:-}" || -z "${ROOT_DOMAIN:-}" ]]; then
  echo "Error: CF_API_TOKEN, CF_ACCOUNT_ID, CF_TUNNEL_ID and CF_ROOT_DOMAIN must be set via env or OV credential 'cloudflare'." >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "Error: python3 is required to parse Cloudflare API JSON." >&2
  exit 1
fi

API_BASE="https://api.cloudflare.com/client/v4"

cf_api() {
  local method="$1"
  local path="$2"
  local body="${3:-}"
  local tmp
  tmp="$(mktemp)"
  local code
  if [[ -n "$body" ]]; then
    code="$(curl -sS -o "$tmp" -w '%{http_code}' -X "$method" "${API_BASE}${path}" \
      -H "Authorization: Bearer ${CF_API_TOKEN}" \
      -H "Content-Type: application/json" \
      --data "$body")"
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
    exit 1
  fi
  cat "$tmp"
  rm -f "$tmp"
}

validate_hostname() {
  python3 - "$1" "$ROOT_DOMAIN" <<'PY'
import re, sys
host, root = sys.argv[1], sys.argv[2]
if host != root and not host.endswith("." + root):
    sys.exit(f"Error: hostname must be {root} or a subdomain of {root}")
if not re.fullmatch(r"[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*", host):
    sys.exit("Error: invalid DNS hostname")
PY
}

case "$ACTION" in
  list)
    cf_api GET "/accounts/${CF_ACCOUNT_ID}/cfd_tunnel/${CF_TUNNEL_ID}/configurations" | python3 -c '
import json, sys
data = json.load(sys.stdin)["result"] or {}
for rule in (data.get("config") or {}).get("ingress", []):
    print("{:40s} -> {}".format(rule.get("hostname", "(catch-all)"), rule["service"]))'
    ;;
  add|remove)
    if [[ -z "$HOSTNAME_ARG" ]]; then
      echo "Usage: $0 $ACTION <hostname.subdomain> [http://127.0.0.1:PORT]" >&2
      exit 1
    fi
    validate_hostname "$HOSTNAME_ARG"
    if [[ "$ACTION" == "add" && -z "$SERVICE_ARG" ]]; then
      echo "Error: service URL (e.g. http://127.0.0.1:8081) is required for add." >&2
      exit 1
    fi
    if [[ "$ACTION" == "add" && "$SERVICE_ARG" != http://* && "$SERVICE_ARG" != https://* ]]; then
      echo "Error: service must start with http:// or https:// (got: $SERVICE_ARG)" >&2
      exit 1
    fi

    CURRENT_JSON="$(cf_api GET "/accounts/${CF_ACCOUNT_ID}/cfd_tunnel/${CF_TUNNEL_ID}/configurations")"
    UPDATED_CONFIG="$(python3 -c '
import json, sys
action, host, service = sys.argv[1:4]
result = json.load(sys.stdin)["result"] or {}
config = result.get("config") or {}
ingress = config.get("ingress") or [{"service": "http_status:404"}]
catch_all = [r for r in ingress if not r.get("hostname")]
named = [r for r in ingress if r.get("hostname")]

if action == "add":
    for r in named:
        if r["hostname"] == host:
            r["service"] = service
            break
    else:
        named.append({"hostname": host, "service": service})
else:
    named = [r for r in named if r["hostname"] != host]

config["ingress"] = named + (catch_all or [{"service": "http_status:404"}])
print(json.dumps({"config": config}))
' "$ACTION" "$HOSTNAME_ARG" "$SERVICE_ARG" <<<"$CURRENT_JSON")"

    cf_api PUT "/accounts/${CF_ACCOUNT_ID}/cfd_tunnel/${CF_TUNNEL_ID}/configurations" "$UPDATED_CONFIG" >/dev/null
    echo "Tunnel ingress updated: ${HOSTNAME_ARG} (${ACTION})"

    if [[ "$ACTION" == "add" ]]; then
      ZONE_ID="$(cf_api GET "/zones?name=${ROOT_DOMAIN}" | python3 -c 'import json,sys; r=json.load(sys.stdin)["result"]; print(r[0]["id"] if r else "")')"
      if [[ -z "$ZONE_ID" ]]; then
        echo "Error: zone ${ROOT_DOMAIN} not found in this Cloudflare account." >&2
        exit 1
      fi
      TARGET="${CF_TUNNEL_ID}.cfargotunnel.com"
      RECORDS_JSON="$(cf_api GET "/zones/${ZONE_ID}/dns_records?name=${HOSTNAME_ARG}")"
      DNS_BODY="$(python3 -c 'import json,sys; print(json.dumps({"type":"CNAME","name":sys.argv[1],"content":sys.argv[2],"proxied":True,"ttl":1,"comment":"managed by cf-tunnel-route.sh"}))' "$HOSTNAME_ARG" "$TARGET")"
      RECORD_ID="$(python3 -c '
import json, sys
records = json.load(sys.stdin)["result"] or []
for r in records:
    if r["type"] != "CNAME":
        sys.exit("Error: {} record already exists for {}; resolve conflict before creating CNAME".format(r["type"], r["name"]))
print(records[0]["id"] if records else "")' <<<"$RECORDS_JSON")"
      if [[ -n "$RECORD_ID" ]]; then
        cf_api PUT "/zones/${ZONE_ID}/dns_records/${RECORD_ID}" "$DNS_BODY" >/dev/null
        echo "DNS CNAME updated: ${HOSTNAME_ARG} -> ${TARGET} (proxied)"
      else
        cf_api POST "/zones/${ZONE_ID}/dns_records" "$DNS_BODY" >/dev/null
        echo "DNS CNAME created: ${HOSTNAME_ARG} -> ${TARGET} (proxied)"
      fi
    fi
    ;;
  *)
    echo "Usage: $0 {list|add|remove} [hostname] [service_url]" >&2
    exit 1
    ;;
esac

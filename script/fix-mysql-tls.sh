#!/usr/bin/env bash
# Issues the MySQL server certificate from Vault PKI and stores CA, cert and key in KV.
set -euo pipefail
command -v jq >/dev/null || { echo "Brak jq: sudo apt install jq"; exit 1; }
K=${KUBECTL:-kubectl}

TOKEN=${VAULT_TOKEN:-root}
ENVS=(env VAULT_ADDR=http://vault.vault-system.svc:8203 VAULT_TOKEN="$TOKEN")
v()   { $K exec    -n vault-system vault-0 -c vault -- "${ENVS[@]}" vault "$@"; }
vin() { $K exec -i -n vault-system vault-0 -c vault -- "${ENVS[@]}" vault "$@"; }

# Root CA in pki/ (created only if missing)
if ! v read -field=certificate pki/cert/ca 2>/dev/null | grep -q BEGIN; then
  v secrets tune -max-lease-ttl=87600h pki
  v write -field=serial_number pki/root/generate/internal common_name="davtro804gomysql CA" ttl=87600h
fi

# Separate role that accepts the bare name "mysql" (the backend connects to that host)
v write pki/roles/mysql-server \
  allowed_domains="mysql,davtro804gomysql.svc.cluster.local" \
  allow_bare_domains=true allow_subdomains=true max_ttl=720h

OUT=$(v write -format=json pki/issue/mysql-server \
  common_name=mysql alt_names="mysql.davtro804gomysql.svc.cluster.local" ttl=720h)

put() { # $1 = secret name, $2 = field, $3 = jq path
  jq -j "$3" <<<"$OUT" | vin kv put "kv/davtro804gomysql/$1" "$2=-" >/dev/null
  echo "zapisano $1"
}
put mysql-tls-ca   ca   .data.issuing_ca
put mysql-tls-cert cert .data.certificate
put mysql-tls-key  key  .data.private_key
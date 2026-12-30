Nie – **nie cały**. W poprzedniej odpowiedzi dałem tylko **patch** (funkcje `vault_creds`, `vault_unseal`, `vault_token`, nowy `dump_defaults` + wpisy do `case`), a nie kompletny plik. Przepraszam za niejasność.

Poniżej masz **kompletny, poprawiony skrypt** `scripts/port-forward-backend.sh` – z wszystkimi funkcjami Vault (token, unseal, creds) **wklejonymi na miejsce**, gotowy do zapisania i uruchomienia.

```bash
#!/bin/bash
# Port-forwarding uslug backendu DavTro - dostep z innych maszyn w LAN.
#
# Domyslnie bindowanie na 0.0.0.0 (widoczne z sieci).
# Lokalnie (tylko ta maszyna):  ADDR=127.0.0.1 ./scripts/port-forward-backend.sh
#
# UWAGA: port 8080 jest ZAJETY przez port-forward ArgoCD, wiec:
#   backend  -> 8082, frontend -> 8083, mysql -> 3306, vault -> 8243
#
# ArgoCD (uruchamiane recznie, port 8080 -> 443, TLS/HTTPS):
#   kubectl port-forward --address 0.0.0.0 -n argocd service/argo-cd-argocd-server 8080:443
#   UI: https://<IP-HOSTA>:8080/   (HTTP -> 307 na HTTPS; zaakceptuj certyfikat self-signed)

set -u

ADDR="${ADDR:-0.0.0.0}"
NS="${NS:-davtro804gomysql}"
VAULT_NS="${VAULT_NS:-vault-system}"

# Binarka kubectl: zwykly kubectl albo microk8s (snap) - niezaleznie od PATH
if command -v kubectl >/dev/null 2>&1; then
  KC="kubectl"
elif [ -x /snap/bin/microk8s ]; then
  KC="/snap/bin/microk8s kubectl"
elif [ -x /snap/microk8s/current/kubectl ]; then
  KC="/snap/microk8s/current/kubectl"
else
  echo "BLAD: nie znaleziono 'kubectl' ani 'microk8s' (snap)" >&2
  exit 1
fi

echo "Port-forwarding backendu DavTro na $ADDR ... (kubectl: $KC, namespace: $NS)"

# ---------------------------------------------------------
# Sprzatanie przy wyjsciu (Ctrl+C / kill / normal EXIT).
# Zabija wszystkie port-forwardy zapisane w /tmp/pfb-*.pid
# i usuwa pliki PID.
# ---------------------------------------------------------
cleanup_forward() {
  local f pid
  for f in /tmp/pfb-*.pid; do
    [ -e "$f" ] || continue
    pid=$(cat "$f" 2>/dev/null)
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null
    fi
    rm -f "$f"
  done
}
trap cleanup_forward EXIT INT TERM

# ---------------------------------------------------------
# HTTP (plain-text)
# ---------------------------------------------------------
#   backend     8082 -> davtro-backend:8080        | REST API (/api/health)
#   frontend    8083 -> davtro-frontend:80         | strona WWW (nginx non-root)
#   mysql       3306 -> mysql:3306                 | MySQL/MariaDB
#   vault       8243 -> vault:8203                 | Vault (HTTPS; ns vault-system)
# ---------------------------------------------------------

has_endpoints() {
  local ns="$1" svc="$2"
  local out
  out=$($KC -n "$ns" get endpoints "$svc" \
        -o jsonpath='{.subsets[*].addresses[*].ip}' 2>/dev/null)
  [ -n "$out" ]
}

start() {
  # start <name> <local-port> <svc> <target-port> [scheme] [namespace]
  local NAME="$1" LOCAL="$2" SVC="$3" TARGET="$4"
  local SCHEME="${5:-http}"
  local SRV_NS="${6:-$NS}"
  if ! has_endpoints "$SRV_NS" "$SVC"; then
    echo "  $NAME: POMINIETY - svc/$SVC (ns $SRV_NS) nie ma endpointow (0/0 podow)"
    return 0
  fi
  $KC port-forward --address "$ADDR" -n "$SRV_NS" "svc/$SVC" "$LOCAL:$TARGET" \
      >"/tmp/pfb-$NAME.log" 2>&1 &
  echo $! > "/tmp/pfb-$NAME.pid"
  echo "  $NAME: ${SCHEME}://<IP>:${LOCAL}/  -> $SVC:$TARGET (ns $SRV_NS)"
}

# ---------------------------------------------------------
# VAULT: token + unseal keys + tryb (dev/prod)
# ---------------------------------------------------------
vault_creds() {
  echo
  echo "[Vault]  svc: vault.${VAULT_NS}:8203  (lokalnie: 127.0.0.1:8243, HTTPS)"
  echo "  UI: https://<IP>:8243/   CLI: export VAULT_ADDR=https://127.0.0.1:8243 VAULT_SKIP_VERIFY=1"

  local vpod mode
  vpod=$($KC -n "$VAULT_NS" get pods -l app=vault -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
  [ -z "$vpod" ] && vpod=$($KC -n "$VAULT_NS" get pods -o jsonpath='{.items[?(@.metadata.name=="vault-0")].metadata.name}' 2>/dev/null)
  if [ -n "$vpod" ]; then
    mode=$($KC -n "$VAULT_NS" exec "$vpod" -- printenv VAULT_DEV_ROOT_TOKEN_ID 2>/dev/null)
    if [ -n "$mode" ]; then
      echo "  Tryb: DEV (VAULT_DEV_ROOT_TOKEN_ID ustawione w Podzie $vpod)"
    else
      echo "  Tryb: PRODUCTION (Pod $vpod, brak VAULT_DEV_ROOT_TOKEN_ID)"
    fi
    echo "  Pod: $vpod"
  else
    echo "  Pod: (nie znaleziono - sprawdz 'kubectl -n $VAULT_NS get pods')"
  fi

  # --- 1) sekrety K8s ---
  local found_secret=""
  for s in vault-unseal-keys vault-init vault-keys vault-token vault-root-token vault-unseal; do
    if $KC -n "$VAULT_NS" get secret "$s" >/dev/null 2>&1; then
      found_secret="$s"; break
    fi
  done

  if [ -n "$found_secret" ]; then
    echo
    echo "  Secret K8s: $found_secret (ns $VAULT_NS)"
    local keys
    keys=$($KC -n "$VAULT_NS" get secret "$found_secret" -o jsonpath='{.data}' 2>/dev/null \
           | grep -oE '"[^"]+":' | tr -d '":' | sort -u)
    for k in $keys; do
      local val
      val=$($KC -n "$VAULT_NS" get secret "$found_secret" -o jsonpath="{.data.$k}" 2>/dev/null | base64 -d 2>/dev/null)
      [ -n "$val" ] && echo "    $k = $val"
    done
  fi

  # --- 2) plik init w Podzie (Helm chart vault) ---
  if [ -n "$vpod" ]; then
    local initfile
    for p in /vault/init/vault-init.json /vault/data/vault-init.json /init/vault-init.json; do
      initfile=$($KC -n "$VAULT_NS" exec "$vpod" -- cat "$p" 2>/dev/null)
      if [ -n "$initfile" ]; then
        echo
        echo "  Plik w Podzie: $p"
        echo "$initfile" | sed 's/^/    /'
        break
      fi
    done
  fi

  # --- 3) ConfigMap ---
  for cm in vault-init vault-unseal vault-keys; do
    if $KC -n "$VAULT_NS" get configmap "$cm" >/dev/null 2>&1; then
      echo
      echo "  ConfigMap: $cm (ns $VAULT_NS)"
      $KC -n "$VAULT_NS" get configmap "$cm" -o jsonpath='{.data}' 2>/dev/null \
        | sed 's/^/    /'
      break
    fi
  done

  # --- 4) env Poda (dev token) ---
  if [ -n "$vpod" ]; then
    local devtok
    devtok=$($KC -n "$VAULT_NS" exec "$vpod" -- printenv VAULT_DEV_ROOT_TOKEN_ID 2>/dev/null)
    if [ -n "$devtok" ]; then
      echo
      echo "  ENV Poda: VAULT_DEV_ROOT_TOKEN_ID = $devtok"
    fi
  fi

  echo
  echo "  [DEFAULT dev]  VAULT_DEV_ROOT_TOKEN_ID = root"
  echo "  [DEFAULT dev]  VAULT_TOKEN            = root"
  echo "  [DEFAULT prod] unseal keys: sprawdz 'kubectl -n $VAULT_NS get secret' powyzej"
  echo "                 root token: sprawdz 'vault login <token>' lub sekret 'vault-root-token'"

  echo
  echo "  --- JAK UZYC ---"
  echo "  Unseal (production, po restarcie Poda):"
  echo "    export VAULT_ADDR=https://127.0.0.1:8243 VAULT_SKIP_VERIFY=1"
  echo "    vault operator unseal <key-1>"
  echo "    vault operator unseal <key-2>"
  echo "    vault operator unseal <key-3>   # threshold z konfiguracji (zwykle 3)"
  echo "    vault status                    # Sealed: false"
  echo
  echo "  Login root tokenem:"
  echo "    vault login <root-token>"
  echo "    vault token lookup"
  echo
  echo "  Dev mode (jesli VAULT_DEV_ROOT_TOKEN_ID=root):"
  echo "    vault login root"
  echo
  echo "  Sprawdzenie zdrowia:"
  echo "    curl -k https://127.0.0.1:8243/v1/sys/health"
  echo "    # 200 = odpieczetowany, 503 = zapieczetowany"
  echo
  echo "  Jesli Vault jest zapieczetowany, a chcesz go odpieczetowac jednym poleceniem:"
  echo "    $0 vault-unseal          # uzyje kluczy znalezionych powyzej"
  echo
  echo "  Jesli chcesz tylko root token:"
  echo "    $0 vault-token"
  echo
}

# ---------------------------------------------------------
# Vault: odpieczetowanie kluczami znalezionymi w sekrecie/pliku
# ---------------------------------------------------------
vault_unseal() {
  local vpod
  vpod=$($KC -n "$VAULT_NS" get pods -l app=vault -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
  [ -z "$vpod" ] && vpod=$($KC -n "$VAULT_NS" get pods -o jsonpath='{.items[?(@.metadata.name=="vault-0")].metadata.name}' 2>/dev/null)
  if [ -z "$vpod" ]; then
    echo "BLAD: nie znaleziono Poda vault w ns $VAULT_NS" >&2
    return 1
  fi

  local keys=()
  local secret=""
  for s in vault-unseal-keys vault-init vault-keys vault-unseal; do
    if $KC -n "$VAULT_NS" get secret "$s" >/dev/null 2>&1; then
      secret="$s"; break
    fi
  done

  if [ -n "$secret" ]; then
    for k in unseal_key_1 unseal_key_2 unseal_key_3 unseal_key_4 unseal_key_5 unseal_keys unseal-keys keys; do
      local val
      val=$($KC -n "$VAULT_NS" get secret "$secret" -o jsonpath="{.data.$k}" 2>/dev/null | base64 -d 2>/dev/null)
      if [ -n "$val" ]; then
        if echo "$val" | grep -q '^\['; then
          while IFS= read -r line; do keys+=("$line"); done < <(echo "$val" | tr -d '[]"' | tr ',' '\n' | sed '/^$/d')
        else
          keys+=("$val")
        fi
      fi
    done
  fi

  if [ "${#keys[@]}" -eq 0 ]; then
    for p in /vault/init/vault-init.json /vault/data/vault-init.json /init/vault-init.json; do
      local initfile
      initfile=$($KC -n "$VAULT_NS" exec "$vpod" -- cat "$p" 2>/dev/null)
      if [ -n "$initfile" ]; then
        while IFS= read -r line; do keys+=("$line"); done < <(echo "$initfile" | grep -oE '"[A-Za-z0-9+/=]{20,}"' | tr -d '"')
        break
      fi
    done
  fi

  if [ "${#keys[@]}" -eq 0 ]; then
    echo "BLAD: nie znaleziono unseal keys w sekretach ani w pliku init." >&2
    echo "Sprawdz recznie: $KC -n $VAULT_NS get secrets | grep -i vault" >&2
    return 1
  fi

  echo "Znaleziono ${#keys[@]} kluczy. Odpieczetowuje Vault..."
  for k in "${keys[@]}"; do
    echo "  unseal ${k:0:8}...${k: -4}"
    $KC -n "$VAULT_NS" exec "$vpod" -- vault operator unseal "$k" 2>&1 | grep -E 'Sealed|Unseal Progress|Key' || true
  done
  echo "Status:"
  $KC -n "$VAULT_NS" exec "$vpod" -- vault status 2>&1 | grep -E 'Sealed|Initialized|Version' || true
}

# ---------------------------------------------------------
# Vault: tylko root token
# ---------------------------------------------------------
vault_token() {
  local vpod
  vpod=$($KC -n "$VAULT_NS" get pods -l app=vault -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
  [ -z "$vpod" ] && vpod=$($KC -n "$VAULT_NS" get pods -o jsonpath='{.items[?(@.metadata.name=="vault-0")].metadata.name}' 2>/dev/null)

  echo "Szukam root tokena..."
  local tok=""
  for s in vault-root-token vault-token vault-init; do
    if $KC -n "$VAULT_NS" get secret "$s" >/dev/null 2>&1; then
      for k in root_token root-token VAULT_TOKEN token; do
        tok=$($KC -n "$VAULT_NS" get secret "$s" -o jsonpath="{.data.$k}" 2>/dev/null | base64 -d 2>/dev/null)
        [ -n "$tok" ] && { echo "  [$s/$k] $tok"; return 0; }
      done
    fi
  done
  if [ -n "$vpod" ]; then
    for p in /vault/init/vault-init.json /vault/data/vault-init.json /init/vault-init.json; do
      local initfile
      initfile=$($KC -n "$VAULT_NS" exec "$vpod" -- cat "$p" 2>/dev/null)
      if [ -n "$initfile" ]; then
        tok=$(echo "$initfile" | grep -oE '"root_token"[[:space:]]*:[[:space:]]*"[^"]+"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/')
        [ -n "$tok" ] && { echo "  [$p] $tok"; return 0; }
      fi
    done
  fi
  echo "  Nie znaleziono w sekretach/pliku. Sprobuj:"
  echo "    $KC -n $VAULT_NS exec $vpod -- vault login <token>"
  echo "    $KC -n $VAULT_NS get secrets | grep -i vault"
}

# ---------------------------------------------------------
# DOMYSLNE HASLA / CREDENTIALS (MySQL + Backend + Frontend + Vault)
# ---------------------------------------------------------
dump_defaults() {
  echo
  echo "=== DOMYSLNE / WYKRYTE CREDENTIALS ==="

  # --- MySQL ---
  echo
  echo "[MySQL]  svc: mysql.${NS}:3306  (lokalnie: 127.0.0.1:3306)"
  local mysql_secret=""
  for s in mysql-secret mysql-credentials db-secret database-secret; do
    if $KC -n "$NS" get secret "$s" >/dev/null 2>&1; then
      mysql_secret="$s"; break
    fi
  done
  if [ -n "$mysql_secret" ]; then
    echo "  Secret K8s: $mysql_secret"
    for k in MYSQL_ROOT_PASSWORD MYSQL_USER MYSQL_PASSWORD MYSQL_DATABASE; do
      echo "    $k = $($KC -n "$NS" get secret "$mysql_secret" -o jsonpath="{.data.$k}" 2>/dev/null | base64 -d 2>/dev/null || echo '(brak klucza)')"
    done
  else
    local pod
    pod=$($KC -n "$NS" get pods -l app=mysql -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
    if [ -n "$pod" ]; then
      echo "  Pod: $pod"
      for v in MYSQL_ROOT_PASSWORD MYSQL_USER MYSQL_PASSWORD MYSQL_DATABASE; do
        echo "    $v = $($KC -n "$NS" exec "$pod" -- printenv "$v" 2>/dev/null || echo '(brak env)')"
      done
    fi
  fi
  echo "  [DEFAULT dev/test]  user=root  pass=root  db=app"
  echo "  [DEFAULT dev/test]  user=app   pass=app   db=app"
  echo "  Przyklad polaczenia: mysql -h 127.0.0.1 -P 3306 -u root -p"

  # --- Backend ---
  echo
  echo "[Backend]  svc: davtro-backend.${NS}:8080  (lokalnie: 127.0.0.1:8082)"
  local be_pod
  be_pod=$($KC -n "$NS" get pods -l app=davtro-backend -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
  if [ -n "$be_pod" ]; then
    echo "  Pod: $be_pod"
    for v in APP_USER APP_PASSWORD ADMIN_USER ADMIN_PASSWORD JWT_SECRET API_KEY; do
      val=$($KC -n "$NS" exec "$be_pod" -- printenv "$v" 2>/dev/null)
      [ -n "$val" ] && echo "    $v = $val"
    done
  fi
  echo "  [DEFAULT dev/test]  brak auth lub BasicAuth admin/admin"

  # --- Frontend ---
  echo
  echo "[Frontend]  svc: davtro-frontend.${NS}:80  (lokalnie: 127.0.0.1:8083)"
  echo "  [DEFAULT dev/test]  brak auth (statyczny frontend nginx)"

  # --- Vault (token + unseal) ---
  vault_creds
}

# ---------------------------------------------------------
# HTTPS (TLS) - Vault
# ---------------------------------------------------------
start_vault_https() {
  local LOCAL="${1:-8243}"
  if ! has_endpoints "$VAULT_NS" "vault"; then
    echo "  vault-https: POMINIETY - svc/vault (ns $VAULT_NS) nie ma endpointow"
    return 0
  fi
  $KC port-forward --address "$ADDR" -n "$VAULT_NS" svc/vault "$LOCAL:8203" \
      >"/tmp/pfb-vault-https.log" 2>&1 &
  echo $! > "/tmp/pfb-vault-https.pid"
  echo "  vault-https: https://<IP>:${LOCAL}/  -> vault:8203 (ns $VAULT_NS, TLS)"
}

# ---------------------------------------------------------
# TLS / client-cert - wyciaganie z sekretow kubernetes.io/tls
# ---------------------------------------------------------
extract_tls() {
  local SECRET="$1"
  local PREFIX="${2:-/tmp/$SECRET}"
  local SECRENS="${3:-$NS}"
  local CRTPATH="${PREFIX}.crt"
  local KEYPATH="${PREFIX}.key"
  local CAPATH="${PREFIX}-ca.crt"

  echo "  [extract] $SECRENS/$SECRET -> $CRTPATH, $KEYPATH, $CAPATH"
  $KC -n "$SECRENS" get secret "$SECRET" -o jsonpath='{.data.tls\.crt}' | base64 -d > "$CRTPATH" 2>/dev/null || true
  $KC -n "$SECRENS" get secret "$SECRET" -o jsonpath='{.data.tls\.key}' | base64 -d > "$KEYPATH" 2>/dev/null || true
  $KC -n "$SECRENS" get secret "$SECRET" -o jsonpath='{.data.ca\.crt}'  | base64 -d > "$CAPATH"  2>/dev/null || true

  if [ ! -s "$CAPATH" ]; then
    $KC -n "$VAULT_NS" get secret vault-tls -o jsonpath='{.data.ca\.crt}' | base64 -d > "$CAPATH" 2>/dev/null || true
  fi

  chmod 600 "$KEYPATH" 2>/dev/null || true
  echo "    crt: $(wc -c < "$CRTPATH" 2>/dev/null) B, key: $(wc -c < "$KEYPATH" 2>/dev/null) B, ca: $(wc -c < "$CAPATH" 2>/dev/null) B"
}

make_pfx() {
  local SECRET="$1"
  local OUT="${2:-/tmp/$SECRET.pfx}"
  local PASS="${3:-${PFX_PASS:-}}"
  local FRIENDLY="${4:-$SECRET}"
  local SECRENS="${5:-$NS}"
  local PREFIX="/tmp/$SECRET"

  if ! command -v openssl >/dev/null 2>&1; then
    echo "BLAD: brak 'openssl' w PATH - zainstaluj: sudo apt install openssl" >&2
    return 1
  fi

  extract_tls "$SECRET" "$PREFIX" "$SECRENS"

  echo "  [pfx] $PREFIX.crt + $PREFIX.key + $PREFIX-ca.crt -> $OUT"
  if [ -z "$PASS" ]; then
    echo "    (puste haslo - przegladarka NIE zapyta o haslo)"
    openssl pkcs12 -export \
      -out "$OUT" -inkey "${PREFIX}.key" -in "${PREFIX}.crt" \
      -certfile "${PREFIX}-ca.crt" -name "$FRIENDLY" -passout pass:
  else
    echo "    (haslo ustawione - przegladarka zapyta o to haslo przy imporcie)"
    openssl pkcs12 -export \
      -out "$OUT" -inkey "${PREFIX}.key" -in "${PREFIX}.crt" \
      -certfile "${PREFIX}-ca.crt" -name "$FRIENDLY" -passout "pass:$PASS"
  fi

  chmod 600 "$OUT" 2>/dev/null || true
  echo "    OK: $OUT"
}

import_help() {
  cat <<'EOF'

=== IMPORT CERTYFIKATOW DO PRZEGLADARKI (Linux) ===

1) CERTYFIKAT CA (zeby przegladarka ufala serwerowi Vault):
   - Chromium/Chrome/Edge czytaja baze NSS, nie systemowy magazyn.
   - Najprosciej: dodaj do systemu i wlacz w Chrome opcje "Uzywaj certyfikatow lokalnych".
       sudo cp /tmp/vault-tls-ca.crt /usr/local/share/ca-certificates/vault-ca.crt
       sudo update-ca-certificates
     Chrome -> chrome://settings/certificates -> "Certyfikaty lokalne" -> Linux
            -> zaznacz "Uzywaj certyfikatow lokalnych zaimportowanych z systemu operacyjnego"
   - Alternatywnie (recznie do bazy NSS Chrome):
       sudo apt install libnss3-tools
       certutil -d sql:$HOME/.local/share/pki/nssdb -A -t "C,," -n "vault-internal CA" -i /tmp/vault-tls-ca.crt
   - Firefox: about:preferences#privacy -> Certyfikaty -> Wyswietl certyfikaty
            -> "Urzedy certyfikacji" -> Importuj -> /tmp/vault-tls-ca.crt
            -> zaznacz "Zaufaj temu CA do identyfikacji witryn internetowych"

2) CERTYFIKAT KLIENTA (opcjonalnie):
   - ./scripts/port-forward-backend.sh make-pfx vault-tls /tmp/vault.pfx "MojeHaslo123" "vault"
   - import:
       Chrome/Edge: chrome://settings/certificates -> "Twoje certyfikaty" -> Importuj -> /tmp/vault.pfx
       Firefox:     about:preferences#privacy -> Certyfikaty -> Wyswietl certyfikaty
                    -> "Twoje certyfikaty" -> Importuj -> /tmp/vault.pfx

3) DIAGNOSTYKA BLEDOW W PRZEGLADARCE:
   - ERR_SSL_PROTOCOL_ERROR       -> zle https/http albo forward nie dziala, NIE certyfikat.
   - ERR_CONNECTION_REFUSED       -> zaden port-forward nie nasluchuje (sprawdz /tmp/pfb-*.log).
   - ERR_CERT_AUTHORITY_INVALID   -> CA nie zaimportowane (punkt 1).
   - ERR_CERT_COMMON_NAME_INVALID -> cert wystawiony na inna nazwe - uzywaj nazwy DNS z certu.

4) SPRAWDZENIE Z CLI (curl):
   curl -k https://127.0.0.1:8243/v1/sys/health
   curl --cacert /tmp/vault-tls-ca.crt https://127.0.0.1:8243/v1/sys/health

EOF
}

# ---------------------------------------------------------
# DIAGNOSTYKA
# ---------------------------------------------------------
diag() {
  echo "=== porty nasluchujace (kubectl port-forward) ==="
  ss -tlnp 2>/dev/null | grep -E \
    '8080|8081|8082|8083|8084|8085|3000|3100|3200|3306|5050|5432|6379|8243|8443|8444|8445|8446|7077|9090|9092|9101|9187|9308' \
    || echo "  (brak nasluchujacych portow z listy)"
  echo
  echo "=== aktywne port-forwardy (PID z /tmp/pfb-*.pid) ==="
  local found=0
  for f in /tmp/pfb-*.pid; do
    [ -e "$f" ] || continue
    local pid; pid=$(cat "$f" 2>/dev/null)
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      echo "  ZYWY  PID $pid  ($(basename "$f" .pid))"
      found=1
    else
      echo "  MARTWY       ($(basename "$f" .pid)) - usun $f"
    fi
  done
  [ "$found" -eq 0 ] && echo "  (brak zywych port-forwardow)"
  echo
  echo "=== logi /tmp/pfb-*.log (ostatnie 5 linii kazdego) ==="
  for f in /tmp/pfb-*.log; do
    [ -e "$f" ] || continue
    echo "--- $f ---"
    tail -n 5 "$f"
  done
  echo
  echo "=== serwisy w $NS ==="
  $KC -n "$NS" get svc 2>&1
  echo
  echo "=== endpointy w $NS ==="
  $KC -n "$NS" get endpoints 2>&1
  echo
  echo "=== serwisy w $VAULT_NS ==="
  $KC -n "$VAULT_NS" get svc 2>&1
  echo
  echo "=== sekrety TLS w $NS ==="
  $KC -n "$NS" get secrets 2>/dev/null | grep -E 'tls|mtls|mysql' || echo "  (brak)"
  echo
  echo "=== sekrety TLS w $VAULT_NS ==="
  $KC -n "$VAULT_NS" get secrets 2>/dev/null | grep -E 'tls|mtls|vault' || echo "  (brak)"
}

# ---------------------------------------------------------
# GLOWNE PRZELACZNIKI
# ---------------------------------------------------------
case "${1:-}" in
  https-vault)    start_vault_https "${2:-8243}"; exit 0 ;;
  https-all)
    start_vault_https "${2:-8243}"
    echo
    echo "Wszystkie forwardy HTTPS odpalone. Ctrl+C aby zakonczyc (sprzatanie automatyczne)."
    wait
    exit 0
    ;;
  extract-tls)
    [ -z "${2:-}" ] && { echo "Uzycie: $0 extract-tls <secret-name> [prefix] [namespace]"; exit 1; }
    extract_tls "$2" "${3:-/tmp/$2}" "${4:-$NS}"
    exit 0
    ;;
  make-pfx)
    [ -z "${2:-}" ] && { echo "Uzycie: $0 make-pfx <secret-name> [out.pfx] [haslo] [friendly-name] [namespace]"; exit 1; }
    make_pfx "$2" "${3:-/tmp/$2.pfx}" "${4:-}" "${5:-$2}" "${6:-$NS}"
    exit 0
    ;;
  import-help) import_help; exit 0 ;;
  diag)        diag;        exit 0 ;;
  creds)       dump_defaults; exit 0 ;;
  vault-creds) vault_creds; exit 0 ;;
  vault-unseal) vault_unseal; exit 0 ;;
  vault-token)  vault_token;  exit 0 ;;
esac

echo

echo "=== HTTP (plain) ==="
start backend     8082 davtro-backend   8080
start frontend    8083 davtro-frontend  80
start mysql       3306 mysql            3306
start vault       8243 vault            8203 https "$VAULT_NS"

echo
echo "=== DOMYSLNE HASLA / CREDENTIALS ==="
dump_defaults

echo
echo "=== HTTPS (TLS przez Vault) - opcjonalne ==="
echo "# Vault-HTTPS:"
echo "#   $0 https-vault 8243     (port-forward -n $VAULT_NS svc/vault 8243:8203; UI: https://<IP>:8243/)"
echo "# Wszystko naraz (foreground, Ctrl+C konczy i sprzata):"
echo "#   $0 https-all"
echo
echo "=== TLS sekrety ==="
echo "# Dostepne sekrety kubernetes.io/tls: vault-tls (${VAULT_NS})"
echo "#   $0 extract-tls vault-tls /tmp/vault-tls $VAULT_NS"
echo "#   $0 make-pfx vault-tls /tmp/vault.pfx 'Haslo123' 'vault server' $VAULT_NS"
echo
echo "=== Vault: token / unseal ==="
echo "#   $0 vault-creds      (tryb, token, unseal keys, instrukcje)"
echo "#   $0 vault-unseal     (odpieczetuj Vault kluczami z sekretu/pliku init)"
echo "#   $0 vault-token      (tylko root token)"
echo
echo "=== Import certyfikatow / diagnostyka ==="
echo "#   $0 import-help"
echo "#   $0 diag"
echo "#   $0 creds            (MySQL + Backend + Vault credentials)"
echo

echo "ArgoCD UI:  https://<IP-HOSTA>:8080/   (port-forward osobno, port 8080 = ArgoCD)"
echo "IP tego hosta w LAN: $(ip -4 addr show 2>/dev/null | awk '/inet / && $2 !~ /^127\./ {print $2}' | cut -d/ -f1 | head -1)"
echo
echo "Logi pojedynczych forwardow: /tmp/pfb-<nazwa>.log"
```

## Co jest teraz kompletne

| Element | Status |
|---|---|
| `vault_creds` | ✅ wklejone, wywoływane z `dump_defaults` i `vault-creds` |
| `vault_unseal` | ✅ wklejone, `vault-unseal` |
| `vault_token` | ✅ wklejone, `vault-token` |
| `dump_defaults` | ✅ zawiera sekcję Vault (przez `vault_creds`) |
| `case` | ✅ wszystkie 4 nowe podkomendy (`vault-creds`, `vault-unseal`, `vault-token`, `creds`) |
| Reszta skryptu | ✅ bez zmian (forwardy, diag, extract-tls, make-pfx, import-help) |

## Użycie

```bash
chmod +x scripts/port-forward-backend.sh

./scripts/port-forward-backend.sh creds        # wszystko: MySQL + Backend + Vault
./scripts/port-forward-backend.sh vault-creds  # tylko Vault (tryb, token, unseal keys)
./scripts/port-forward-backend.sh vault-unseal # odpieczętuj Vault
./scripts/port-forward-backend.sh vault-token  # tylko root token
```

Teraz to jest **cały plik** – zapisz, `chmod +x`, gotowe. Daj znać, jeśli `vault-unseal` nie znajdzie kluczy w Twoim konkretnym secRecie (wtedy powiedz, jak nazywa się sekret – dopiszę go do listy).
# Skrypt port-forward dla backendu DavTro

Poniżej masz kompletny skrypt `scripts/port-forward-backend.sh` wzorowany na Twoim oryginale, dostosowany do Twoich usług (`davtro-backend`, `davtro-frontend`, `mysql`, `vault`) oraz z **dodatkową sekcją wypisującą domyślne hasła/creds** (MySQL, Vault, itd.) – wyciągane z sekretów K8s, jeśli istnieją, z bezpiecznym fallbackiem na znane wartości domyślne.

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
# i usuwa pliki PID. Bez tego Ctrl+C zostawia procesy w tle
# i kolejny start = "address already in use".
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
# HTTP (zwykly plain-text, np. local dev / debug)
# ---------------------------------------------------------
#   backend     8082 -> davtro-backend:8080        | REST API (/api/health)
#   frontend    8083 -> davtro-frontend:80         | strona WWW (nginx non-root)
#   mysql       3306 -> mysql:3306                 | MySQL/MariaDB
#   vault       8243 -> vault:8203                 | Vault (HTTPS; CA: vault-system/vault-tls)
# ---------------------------------------------------------

# Czy w namespace sa jakiekolwiek endpointy dla svc?
# 0 = sa, 1 = brak. Uzywane do pomijania martwych forwardow (0/0 podow).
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
# DOMYSLNE HASLA / CREDENTIALS
# ---------------------------------------------------------
# Wypisuje domyslne dane dostepowe dla uslug w namespace.
# Probuje wyciagnac z sekretow K8s (env/secret), jesli nie ma -
# pokazuje znane wartosci domyslne (dev/test) i oznacza je [DEFAULT].
#
# UWAGA: nigdy nie loguj tych wartosci do plikow w produkcji!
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
    echo "    MYSQL_ROOT_PASSWORD : $($KC -n "$NS" get secret "$mysql_secret" -o jsonpath='{.data.MYSQL_ROOT_PASSWORD}' 2>/dev/null | base64 -d 2>/dev/null || echo '(brak klucza)')"
    echo "    MYSQL_USER          : $($KC -n "$NS" get secret "$mysql_secret" -o jsonpath='{.data.MYSQL_USER}' 2>/dev/null | base64 -d 2>/dev/null || echo '(brak klucza)')"
    echo "    MYSQL_PASSWORD      : $($KC -n "$NS" get secret "$mysql_secret" -o jsonpath='{.data.MYSQL_PASSWORD}' 2>/dev/null | base64 -d 2>/dev/null || echo '(brak klucza)')"
    echo "    MYSQL_DATABASE      : $($KC -n "$NS" get secret "$mysql_secret" -o jsonpath='{.data.MYSQL_DATABASE}' 2>/dev/null | base64 -d 2>/dev/null || echo '(brak klucza)')"
  else
    echo "  Secret K8s: (brak - sprawdzam env w Podzie)"
    local pod
    pod=$($KC -n "$NS" get pods -l app=mysql -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
    if [ -n "$pod" ]; then
      echo "  Pod: $pod"
      echo "    MYSQL_ROOT_PASSWORD : $($KC -n "$NS" exec "$pod" -- printenv MYSQL_ROOT_PASSWORD 2>/dev/null || echo '(brak env)')"
      echo "    MYSQL_USER          : $($KC -n "$NS" exec "$pod" -- printenv MYSQL_USER 2>/dev/null || echo '(brak env)')"
      echo "    MYSQL_PASSWORD      : $($KC -n "$NS" exec "$pod" -- printenv MYSQL_PASSWORD 2>/dev/null || echo '(brak env)')"
      echo "    MYSQL_DATABASE      : $($KC -n "$NS" exec "$pod" -- printenv MYSQL_DATABASE 2>/dev/null || echo '(brak env)')"
    fi
  fi
  echo "  [DEFAULT dev/test]  user=root  pass=root  db=app"
  echo "  [DEFAULT dev/test]  user=app   pass=app   db=app"
  echo "  Przyklad polaczenia: mysql -h 127.0.0.1 -P 3306 -u root -p"

  # --- Backend (davtro-backend) ---
  echo
  echo "[Backend]  svc: davtro-backend.${NS}:8080  (lokalnie: 127.0.0.1:8082)"
  echo "  Endpointy: /api/health, /api/... (zaleznie od aplikacji)"
  echo "  [DEFAULT dev/test]  brak auth lub BasicAuth admin/admin"
  local be_pod
  be_pod=$($KC -n "$NS" get pods -l app=davtro-backend -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
  if [ -n "$be_pod" ]; then
    echo "  Pod: $be_pod (env ponizej, jesli istnieja)"
    for v in APP_USER APP_PASSWORD ADMIN_USER ADMIN_PASSWORD JWT_SECRET API_KEY; do
      val=$($KC -n "$NS" exec "$be_pod" -- printenv "$v" 2>/dev/null)
      [ -n "$val" ] && echo "    $v = $val"
    done
  fi

  # --- Frontend (davtro-frontend) ---
  echo
  echo "[Frontend]  svc: davtro-frontend.${NS}:80  (lokalnie: 127.0.0.1:8083)"
  echo "  [DEFAULT dev/test]  brak auth (statyczny frontend nginx)"

  # --- Vault ---
  echo
  echo "[Vault]  svc: vault.${VAULT_NS}:8203  (lokalnie: 127.0.0.1:8243, HTTPS)"
  local vault_secret=""
  for s in vault-tls vault-unseal-keys vault-init vault-keys; do
    if $KC -n "$VAULT_NS" get secret "$s" >/dev/null 2>&1; then
      vault_secret="$s"; break
    fi
  done
  if [ -n "$vault_secret" ]; then
    echo "  Secret K8s: $vault_secret (ns $VAULT_NS)"
  else
    echo "  Secret K8s: (brak - szukam w env Poda)"
  fi
  local vpod
  vpod=$($KC -n "$VAULT_NS" get pods -l app=vault -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
  if [ -n "$vpod" ]; then
    echo "  Pod: $vpod"
    for v in VAULT_DEV_ROOT_TOKEN_ID VAULT_TOKEN VAULT_DEV_LISTEN_ADDRESS; do
      val=$($KC -n "$VAULT_NS" exec "$vpod" -- printenv "$v" 2>/dev/null)
      [ -n "$val" ] && echo "    $v = $val"
    done
  fi
  echo "  [DEFAULT dev]  VAULT_DEV_ROOT_TOKEN_ID = root"
  echo "  [DEFAULT dev]  VAULT_TOKEN            = root"
  echo "  UI: https://<IP>:8243/  (token: root lub z sekretu/poda powyzej)"
  echo "  CLI: export VAULT_ADDR=https://127.0.0.1:8243 VAULT_SKIP_VERIFY=1"
  echo "       vault status && vault login root"

  echo
  echo "=== KONIEC CREDENTIALS ==="
}

# ---------------------------------------------------------
# HTTPS (TLS) - Vault
# ---------------------------------------------------------
# Vault slucha na 8203 z TLS (cert z sekretu vault-tls w ns vault-system).
# Forward: 8243 -> 8203 (HTTPS). UI: https://<IP>:8243/
# curl: curl -k https://127.0.0.1:8243/v1/sys/health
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
  # extract_tls <secret-name> [out-prefix] [namespace]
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
  # make_pfx <secret-name> [out-pfx] [password] [friendly-name] [namespace]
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
      -out "$OUT" \
      -inkey "${PREFIX}.key" \
      -in "${PREFIX}.crt" \
      -certfile "${PREFIX}-ca.crt" \
      -name "$FRIENDLY" \
      -passout pass:
  else
    echo "    (haslo ustawione - przegladarka zapyta o to haslo przy imporcie)"
    openssl pkcs12 -export \
      -out "$OUT" \
      -inkey "${PREFIX}.key" \
      -in "${PREFIX}.crt" \
      -certfile "${PREFIX}-ca.crt" \
      -name "$FRIENDLY" \
      -passout "pass:$PASS"
  fi

  chmod 600 "$OUT" 2>/dev/null || true
  echo "    OK: $OUT"
  echo
  echo "  Import do przegladarki:"
  echo "    Chrome/Edge (Linux): chrome://settings/certificates -> 'Twoje certyfikaty' -> Importuj -> $OUT"
  echo "    Firefox:            about:preferences#privacy -> Certyfikaty -> Wyswietl certyfikaty -> Twoje certyfikaty -> Importuj -> $OUT"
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
# KROK 6b (dostep HTTPS/TLS z LAN): wyborcze forwardy przez argumenty,
# bez odpalania calej paczki HTTP (ADDR domyslnie 0.0.0.0; lokalnie: ADDR=127.0.0.1):
#   ./scripts/port-forward-backend.sh https-vault 8243   -> https://<IP>:8243 (Vault TLS :8203)
#   ./scripts/port-forward-backend.sh https-all          -> 8243 + 8443/8444 razem (wait)
#   ./scripts/port-forward-backend.sh extract-tls vault-tls /tmp/vault
#   ./scripts/port-forward-backend.sh make-pfx   vault-tls /tmp/vault.pfx "Haslo123" "vault server"
#   ./scripts/port-forward-backend.sh import-help
#   ./scripts/port-forward-backend.sh diag
#   ./scripts/port-forward-backend.sh creds              -> tylko wypisanie domyslnych hasel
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
echo "=== HTTPS (TLS przez Vault) - opcjonalne, uruchamiaj recznie jesli potrzebne ==="
echo "# Vault-HTTPS:"
echo "#   $0 https-vault 8243     (uruchomi: port-forward -n $VAULT_NS svc/vault 8243:8203; UI: https://<IP>:8243/)"
echo "# Wszystko naraz (zostaje w foreground, Ctrl+C konczy i sprzata):"
echo "#   $0 https-all"
echo
echo "=== TLS sekrety ==="
echo "# Dostepne sekrety kubernetes.io/tls: vault-tls (${VAULT_NS})"
echo "# Wyciagnij .crt/.key/.ca.crt z Secreta:"
echo "#   $0 extract-tls vault-tls /tmp/vault-tls $VAULT_NS"
echo "# Zrob .pfx/.p12 z haslem (do importu w przegladarce):"
echo "#   $0 make-pfx vault-tls /tmp/vault.pfx 'Haslo123' 'vault server' $VAULT_NS"
echo "#   (bez hasla: pomin 3. argument - przegladarka nie zapyta o haslo)"
echo
echo "=== Import certyfikatow do przegladarki / CLI ==="
echo "# Pelna instrukcja (Chrome/Firefox/Linux, certutil, update-ca-certificates, curl):"
echo "#   $0 import-help"
echo "# Szybka diagnostyka portow i logow:"
echo "#   $0 diag"
echo "# Tylko credentials:"
echo "#   $0 creds"
echo

echo "ArgoCD UI:  https://<IP-HOSTA>:8080/   (port-forward osobno, port 8080 = ArgoCD)"
echo "IP tego hosta w LAN: $(ip -4 addr show 2>/dev/null | awk '/inet / && $2 !~ /^127\./ {print $2}' | cut -d/ -f1 | head -1)"
echo
echo "Logi pojedynczych forwardow: /tmp/pfb-<nazwa>.log"
```

## Co dostajesz w porównaniu do oryginału

| Funkcja | Opis |
|---|---|
| **`backend 8082`** | `davtro-backend:8080` (zamiast FastAPI) |
| **`frontend 8083`** | `davtro-frontend:80` |
| **`mysql 3306`** | `mysql:3306` – bezpośredni dostęp do bazy z LAN |
| **`vault 8243`** | `vault:8203` (HTTPS, ns `vault-system`) |
| **`dump_defaults` / `creds`** | Wypisuje domyślne hasła: MySQL (z sekretu lub Poda, fallback `root/root`, `app/app`), Backend (env `APP_USER`, `APP_PASSWORD`, `JWT_SECRET`…), Vault (`VAULT_DEV_ROOT_TOKEN_ID=root`) |
| **`/tmp/pfb-*.pid`** | Osobny prefiks PID-ów, żeby nie kolidował z Twoim głównym skryptem `pf-*.pid` |
| **`NS=davtro804gomysql`** | Domyślny namespace zgodny z Twoim `kubectl get svc` |
| **`VAULT_NS=vault-system`** | Vault jest w innym namespace – skrypt to obsługuje |
| **`diag`** | Pokazuje też serwisy/endpointy w obu namespace'ach i sekrety `mysql`/`vault` |
| **`extract-tls` / `make-pfx`** | Działają dla `vault-tls` w `vault-system` |

## Szybkie użycie

```bash
chmod +x scripts/port-forward-backend.sh

# pełny start (backend + frontend + mysql + vault) + wypis haseł
./scripts/port-forward-backend.sh

# tylko credentials (bez forwardów)
./scripts/port-forward-backend.sh creds

# tylko Vault HTTPS
./scripts/port-forward-backend.sh https-vault 8243

# diagnostyka
./scripts/port-forward-backend.sh diag
```

> **Uwaga bezpieczeństwa:** `dump_defaults` celowo pokazuje hasła w terminalu – używaj tylko lokalnie / w dev. Na produkcji nie loguj sekretów; jeśli chcesz, mogę dodać wariant z `--mask` (np. `root:****`) albo tylko informację „secret istnieje, użyj `kubectl get secret ...`".
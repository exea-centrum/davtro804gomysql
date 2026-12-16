# Vault, Raft and Istio setup

The production Kustomize overlay expects Istio to be installed in the cluster
and Argo CD to manage this repository. It creates the `vault-system` namespace
with Istio injection and strict mTLS. The Vault API is intentionally internal
and uses HTTP because Istio mTLS encrypts pod-to-pod traffic; do not expose the
Vault service outside the mesh. The injector webhook has a port-scoped
PERMISSIVE exception so the Kubernetes API server can call its HTTPS webhook;
Vault server and application traffic remain STRICT. Workload pods wait for the
Istio proxy before starting so Vault Agent can fetch secrets through the mesh.

## Deploy Vault

The Vault Argo CD Application installs the HashiCorp chart `0.35.0` as a
three-replica Raft cluster. Each replica needs a persistent 10 GiB volume and
the cluster needs three schedulable Kubernetes nodes. The cluster's default
StorageClass must support `ReadWriteOnce`.

1. Apply/sync the main application first so `vault-system` and its RBAC exist.
2. Apply the Vault application: `kubectl apply -f argocd/vault-application.yaml`.
3. Wait for the Vault pods and PVCs, then initialize **once**:

   ```sh
   kubectl -n vault-system exec -it vault-0 -- vault operator init -key-shares=5 -key-threshold=3
   ```

   Store the unseal keys and initial root token in a secure offline location.
   Never commit them or put them in a Kubernetes Secret. Unseal each Vault
   replica after initialization/restart; this setup does not configure an
   external auto-unseal KMS. Enter the required unseal shares interactively on
   each replica:

   ```sh
   kubectl -n vault-system exec -it vault-0 -- vault operator unseal
   kubectl -n vault-system exec -it vault-1 -- vault operator unseal
   kubectl -n vault-system exec -it vault-2 -- vault operator unseal
   ```

## Configure secrets and Kubernetes auth

Port-forward the internal Vault service (`kubectl -n vault-system port-forward
svc/vault 8200:8200`) and set `VAULT_ADDR=http://127.0.0.1:8200` for the Vault
CLI. Log in using the initial token, then run:

```sh
vault secrets enable -path=kv kv-v2
vault auth enable kubernetes
vault policy write davtro-app deploy/vault/mysql-app-policy.hcl
vault policy write davtro-mysql deploy/vault/mysql-policy.hcl
vault write auth/kubernetes/config \
  kubernetes_host=https://kubernetes.default.svc \
  kubernetes_ca_cert="$(kubectl -n vault-system exec vault-0 -- cat /var/run/secrets/kubernetes.io/serviceaccount/ca.crt)"
vault write auth/kubernetes/role/davtro-app \
  bound_service_account_names=davtro-backend \
  bound_service_account_namespaces=davtro804gomysql \
  policies=davtro-app ttl=1h
vault write auth/kubernetes/role/davtro-mysql \
  bound_service_account_names=davtro-mysql \
  bound_service_account_namespaces=davtro804gomysql \
  policies=davtro-mysql ttl=1h
```

The HashiCorp chart grants the Vault service account `system:auth-delegator`;
with no static reviewer token configured, Vault uses its own projected
service-account token for TokenReview requests.

In the Vault UI or CLI, create KV v2 entries at:

- `kv/davtro804gomysql/mysql-app`, with field `password`
- `kv/davtro804gomysql/mysql-root`, with field `password`

Use unique strong values and do not place them in command arguments, shell
history, or Git. The backend role can read only the application password; the
MySQL role can read both passwords. The pod injector renders values to
in-memory files, not Kubernetes Secrets.

After both entries and roles exist, sync/restart the application pods. MySQL
uses the root and application passwords only when initializing an empty data
directory; changing those Vault values does not rotate credentials in an
existing database. Coordinate any rotation with MySQL and restart the backend
to load the new password.

Istio's gateway currently serves HTTP on port 80 for any host. Configure a
hostname and TLS certificate before exposing it to the public internet.

For local Docker Compose, set `MYSQL_PASSWORD` and `MYSQL_ROOT_PASSWORD` in
the environment; the Compose file rejects missing values and does not contain
default credentials.

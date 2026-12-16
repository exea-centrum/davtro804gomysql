# WinPro 8.0.4 — Re-platformacja C++ → Go + TypeScript

Ten projekt to **przebudowa** oryginalnego systemu WinPro (wersja `8.0.4 Dev`, folder `WinPro_rozkompilowane/`) na nowy stack:
* **Backend:** Go 1.22, Gin, MySQL (go-sql-driver, sqlx)
* **Frontend:** TypeScript, React, Vite
* **Infrastruktura:** Kubernetes, ArgoCD, GitHub Actions, Docker

## Struktura katalogów

```
winpro-go-ts/
├── backend/                 # Go backend
│   ├── cmd/server/          # Entry point serwera HTTP
│   ├── internal/
│   │   ├── config/          # Konfiguracja (env, DSN)
│   │   ├── database/        # Połączenie MySQL
│   │   ├── models/          # Modele odwzorowane z C++ (InfoCde, InfoArt, InfoCli, InfoUsr, PieceAOptimiser, ParametreOptimisation...)
│   │   ├── repository/      # Warstwa dostępu do danych
│   │   ├── service/         # Logika biznesowa
│   │   ├── handler/         # Handleri HTTP (Gin)
│   │   ├── optimizer/       # Silnik optymalizacji cięcia (port z BaseDlgOptimisation, dlgoptim)
│   │   └── script/          # Interpreter skryptów (port z lib/INTERPR)
│   └── Dockerfile.backend
├── frontend/                # TypeScript frontend
│   ├── src/
│   │   ├── App.tsx          # Główna aplikacja (zamówienia, optymalizacja)
│   │   └── components/      # Tabela, Karta, Przycisk, Input
│   ├── Dockerfile.frontend
│   └── package.json
├── deploy/
│   ├── k8s/                 # Manifesty Kubernetes (namespace, deployment, service, ingress, hpa, networkpolicy, mysql)
│   └── argocd/              # ArgoCD Application
├── .github/workflows/       # GitHub Actions CI/CD
└── docker-compose.yml       # Lokalne uruchomienie (mysql + backend + frontend)
```

## Kluczowe mapowania C++ → Go → MySQL

| C++ struktura | Model Go | Tabela MySQL |
|--------------|----------|--------------|
| `InfoCde` (commande_struct.h) | `models.Order` | `commande` |
| `InfoArt` (data_struct.h) | `models.Article` | `article` |
| `InfoCli` (data_struct.h) | `models.Client` | `client` |
| `InfoUsr` (data_struct.h) | `models.User` | `users` |
| `PieceAOptimiser` (BaseDlgOptimisation.h) | `models.OptimizationPiece` | `optimization_piece` |
| `InfoOptimisationCommande` (infopti.h) | `models.OptimizationOrder` | `optimization_order` |
| `ParametreOptimisation` (paraopti.h) | `models.OptimizationParams` | `optimization_params` |
| `PieceASortir` (BaseDlgOptimisation.h) | `models.OptimizationOutput` | `optimization_output` |

## Uruchomienie lokalne (Docker Compose)

```bash
docker compose up -d
```

Backend: http://localhost:8080
Frontend: http://localhost:3000
MySQL: localhost:3306

## Wdrożenie na Kubernetes (ArgoCD)

1. Zainstaluj ArgoCD w klastrze.
2. Załóż aplikację ArgoCD:
   ```bash
   kubectl apply -f deploy/argocd/application.yaml
   ```
3. ArgoCD zsynchronizuje zasoby z `deploy/k8s` po każdym wypchnięciu do gałęzi `main`.

## CI/CD (GitHub Actions)

Workflow `.github/workflows/deploy.yml`:
1. `test-backend` — `go build`, `go vet`, `go test`
2. `build-frontend` — `npm ci`, `npm run build`, `tsc --noEmit`
3. `docker-build-push` — buduje i pushuje obrazy do GHCR
4. `argocd-sync` — zsynchronizuje aplikację w klastrze

Wymagane sekrety w repozytorium GitHub:
* `ARGOCD_SERVER`, `ARGOCD_TOKEN`

## Ograniczenia i uwagi

* Oryginalny folder `WinPro_rozkompilowane/8.0.4 Dev` **nie został zmieniony**.
* To jest szkielet re-platformacji — pełna migracja wszystkich 1 804 plików źródłowych C++ wymaga analizy każdego modułu i przeniesienia logiki biznesowej (interpreter skryptów, kalkulacje stolarskie, rysunki DXF).
* Zmienne „miedzi” (copper/cuivre/miedź) nie występują w analizowanym kodzie źródłowym.
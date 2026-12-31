

## Podział repo

```
davtro804gomysql/
├── internal/                    ← 🔴 BACKEND (Go) – API, modele, repozytoria, logika
│   ├── config/                  ← konfiguracja (env, sekrety)
│   ├── database/                ← połączenie z MySQL
│   ├── handler/                 ← HTTP API (Gin) – rejestruje /api/v1/...
│   ├── models/                  ← struktury danych (Order, Client, Article, User, Optimization)
│   ├── optimizer/               ← logika optymalizacji cięcia
│   ├── repository/              ← zapytania SQL (SELECT/INSERT/UPDATE)
│   ├── script/                  ← interpreter (port z C++ DavTro)
│   └── service/                 ← logika biznesowa (OrderService, OptimizationService)
│
├── cmd/server/                  ← 🔴 BACKEND – punkt wejścia (main.go)
├── Dockerfile                   ← 🔴 BACKEND – build Go → binarka
├── go.mod / go.sum              ← 🔴 BACKEND – zależności Go
│
├── web-ui/                      ← 🟢 FRONTEND (React + TypeScript + Vite)
│   ├── src/App.tsx              ← komponent React (tabela zamówień)
│   ├── src/main.tsx             ← montuje <App /> do #root
│   ├── index.html               ← HTML – ładuje /src/main.tsx
│   ├── nginx.conf               ← serwer statyczny + proxy /api → backend
│   ├── vite.config.ts           ← konfiguracja Vite (dev proxy)
│   ├── package.json             ← zależności React/axios/Vite
│   └── Dockerfile               ← 🟢 FRONTEND – build Vite → nginx
│
└── docker-compose.yml           ← orkiestracja: mysql + backend + frontend
```

## Kto z kogo korzysta

| Warstwa | Pliki | Rola |
|---|---|---|
| **Frontend** | `web-ui/src/App.tsx`, `main.tsx`, `index.html` | Wyświetla UI w przeglądarce |
| **Frontend proxy** | `web-ui/nginx.conf` | Serwuje statyki + przekazuje `/api` → `backend:8080` |
| **Backend API** | `internal/handler/handler.go` | Rejestruje route'y `/api/v1/orders`, `/api/v1/health`, `/api/v1/optimize` |
| **Backend logika** | `internal/service/*.go` | `OrderService.ListOrders()` itd. |
| **Backend SQL** | `internal/repository/*.go` | `SELECT ... FROM commande` |
| **Backend modele** | `internal/models/*.go` | Struktury JSON (`Order`, `Client`, ...) |
| **Backend DB** | `internal/database/db.go` | Połączenie z MySQL |
| **Backend config** | `internal/config/config.go` | Env: `MYSQL_HOST`, `MYSQL_PASSWORD`, ... |
| **Backend optimizer** | `internal/optimizer/engine.go` | Logika optymalizacji (stub) |
| **Backend script** | `internal/script/interpreter.go` | Interpreter (port z C++) |

## Jak to się łączy

```
Przeglądarka
  │  http://localhost:8083
  ▼
nginx (web-ui/nginx.conf)
  ├─ /            → /usr/share/nginx/html/index.html  (React App)
  └─ /api/*       → proxy_pass http://backend:8080/api/*
                       │
                       ▼
                    Gin (internal/handler/handler.go)
                       ├─ GET /api/v1/orders  → OrderService.ListOrders()
                       │                          └─ OrderRepository.List()
                       │                               └─ SELECT ... FROM commande
                       └─ GET /api/v1/health  → {"status":"ok"}
```

## Odpowiedź w jednym zdaniu

**`internal/` = backend Go (API + logika + SQL + modele). Frontend = `web-ui/` (React + TypeScript + Vite + nginx).** `App.tsx` nie importuje plików Go – komunikuje się z backendem przez HTTP (`axios.get('/api/v1/orders')`), a `nginx.conf` przekazuje to żądanie do `backend:8080`.
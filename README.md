# cyberctf_ad-2026

Исходники Attack-Defense сервисов CyberCTF Final 2026.

В каждой директории — код приложения, `Dockerfile`(ы) и `docker-compose.yml` / `docker-compose.yaml` (без ansible/CI деплоя на VM и без секретов).

## Сервисы

| Каталог | Порты (compose) | Состав |
|---------|-----------------|--------|
| `domeo` | 5001–5004, 5006, 2525 | `services/{auth,tournament,studio,mail,web_dashboard}` |
| `basic-fin-tech-deploy` | 8080, 8082 | `otp`, `backend`, `frontend`, `token-app` |
| `corp-chat` | 443, 8000, 8443 | `CA`, `ChatBackend`, `ChatFrontend` |
| `r2d` | 8099, 9100 | `backend`, `frontend` |
| `sri_lab` | 8088, 50051 | `backend`, `frontend` |
| `mlsecops-mops` | Host A/B (см. compose) | runtime + `task-seed/` (участникский GitLab-tree) |

## mlsecops-mops

- **Runtime:** `src/`, `serve/`, `data/`, `Dockerfile.*`, `ctf/stack/compose.host-*.yml`
- **task-seed/:** дерево для team GitLab (`src/`, `data/`, `ci/`, `.gitlab-ci.yml`) — без checker и без `serve/`

## Запуск

```bash
cd <service>
docker compose -f docker-compose.yml up --build
# corp-chat:
docker compose -f docker-compose.yaml up --build
# mlsecops-mops (двуххостовый стенд):
docker compose -f ctf/stack/compose.host-a.yml up -d
docker compose -f ctf/stack/compose.host-b.yml up -d
```

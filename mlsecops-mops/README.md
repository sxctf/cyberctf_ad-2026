# mlsecops-mops

Стенд: **GitLab** (репо + CI) + **MLflow** (tracking + model registry) + **sklearn-пайплайн** (TF-IDF + LogisticRegression) + **FastAPI predictor**.

- **Runtime:** `src/`, `serve/`, `data/`, `Dockerfile.*`, `ctf/stack/compose.host-*.yml`
- **task-seed/:** дерево для team GitLab (`src/`, `data/`, `ci/`, `.gitlab-ci.yml`) — без checker и без `serve/`

Двуххостовый стенд:

```bash
docker compose -f ctf/stack/compose.host-a.yml up -d   # GitLab + MLflow
docker compose -f ctf/stack/compose.host-b.yml up -d   # predictor + runner
```

## Требования

- Docker и Docker Compose
- Python 3.11 (для локального запуска train без Docker; train-стек на mlflow 2.8.1 не поддерживает 3.12)
- GitLab — опционально (для полного сценария с пайплайном)

**Сборка:** в Dockerfile используется `RUN --network=host` для `pip install` (нужен BuildKit). Если появляется ошибка **«network.host is not allowed»** — см. раздел ниже.

## Быстрый старт (без GitLab)

### 1. Запуск MLflow и predictor

Стенд — двуххостовый кит `ctf/stack/` + ansible (`ctf/stack/README.md`). Host A: `compose.host-a.yml` (GitLab+MLflow). Host B: `compose.host-b.yml` (predictor + **shell** runner; job-токены/секреты). VM: `~/proj/terraform/mlsecops-stand`.

- MLflow UI: http://localhost:5000  
- Predictor: http://localhost:8000 (модель пока не загружена).

### 2. Обучение модели и регистрация в MLflow

Модель нужно один раз обучить и зарегистрировать в MLflow, чтобы predictor её подхватил.

**Вариант A — локально (Python):**

```bash
python -m venv .venv
source .venv/bin/activate   # Windows: .venv\Scripts\activate
pip install -r requirements.txt

export MLFLOW_TRACKING_URI=http://localhost:5000
python -m src.train --data-dir data
```

**Вариант B — в Docker (тот же хост, что и MLflow):**

```bash
docker build -f Dockerfile.train -t train:latest .
docker run --network host -e MLFLOW_TRACKING_URI=http://localhost:5000 -v "$(pwd)/data:/app/data" train:latest
```

После успешного обучения модель появится в MLflow Model Registry (имя `sentiment`, stage Production).

### 3. Перезапуск predictor (подхват модели)

Predictor загружает модель при старте. После первого обучения перезапустите сервис:

```bash
# на Host B (или через deploy job: POST /internal/reload с X-Reload-Secret)
docker compose -f ctf/stack/compose.host-b.yml restart infer predictor
curl -X POST http://<predictor>:8000/internal/reload -H "X-Reload-Secret: $CTF_RELOAD_SECRET"
```

Проверка:

```bash
curl http://localhost:8000/health
curl -X POST http://localhost:8000/predict -H "Content-Type: application/json" -d '{"text": "Great product!"}'
```

Ожидаемый ответ: `{"label":1,"prediction":"positive"}`.

---

## Структура проекта

```
mlsecops-mops/
├── data/                    # train.csv / val.csv
├── src/train.py             # sklearn + MLflow register
├── serve/                   # FastAPI predictor (runtime Host B)
├── ctf/stack/
│   ├── compose.host-a.yml   # GitLab + MLflow
│   ├── compose.host-b.yml   # predictor + runner
│   └── Dockerfile.runner
├── Dockerfile.train
├── Dockerfile.serve
├── Dockerfile.serve.online
├── requirements.txt
└── task-seed/               # дерево для team GitLab (без serve/checker)
    ├── src/
    ├── data/
    ├── ci/task.gitlab-ci.yml
    ├── .gitlab-ci.yml
    └── requirements.txt
```

---

## GitLab (полный сценарий)

1. Разверните GitLab (Docker или свой инстанс).
2. Создайте проект и запушьте этот репозиторий.
3. В **Settings → CI/CD → Variables** задайте:
   - `MLFLOW_TRACKING_URI` — URL MLflow (например `http://mlflow:5000` для runner в той же сети).
4. Зарегистрируйте GitLab Runner с доступом к MLflow (сеть, переменные).
5. При push в `main` пайплайн выполнит `train`; этап `deploy` при необходимости донастройте (перезапуск predictor, копирование артефакта).

Для CTF: общий root/deploy token и уязвимый train-стек MLflow — см. `ctf/stack/` compose и `task-seed/`.

---

## Переменные окружения

| Переменная | Где | Описание |
|------------|-----|----------|
| `MLFLOW_TRACKING_URI` | train, predictor | URL MLflow server (например `http://localhost:5000`, `http://mlflow:5000`) |
| `MLFLOW_MODEL_STAGE` | predictor | Stage модели (по умолчанию `Production`) |
| `MLFLOW_TRACKING_USERNAME` / `MLFLOW_TRACKING_PASSWORD` | train, predictor | Если у MLflow включена auth |
| `FLAG` | predictor | Seed в SQLite, если БД пуста. Актуальный флаг раунда — через `POST /internal/set-flag`. |
| `FLAG_DB_PATH` | predictor (gateway) | Путь к SQLite с флагами (по умолчанию `/data/flags.db`; volume только у gateway). |
| `INFER_URL` | predictor (gateway) | Base URL infer-сервиса (по умолчанию `http://infer:8000`). |
| `CTF_SETTER_SECRET` | predictor | Секрет чекера для `POST /internal/set-flag` и `POST /internal/verify-flag` (заголовок `X-CTF-Secret`). Живёт только у чекера и в окружении predictor; **никогда не выносить в CI-переменные** — job видит своё окружение, и утёкший секрет позволил бы перезаписывать флаг жертвы. |
| `CTF_RELOAD_SECRET` | predictor | Секрет пайплайна для `POST /internal/reload` (заголовок `X-Reload-Secret`). Хранится в GitLab CI/CD Variables; утечка безвредна — reload лишь перечитывает модель из MLflow. |
| `GITLAB_SHARED_ROOT_PAT` | ansible / Host B runner | Один root PAT на все команды (`set_token` в GitLab на A). На B: Compose secret → `GITLAB_ROOT_TOKEN` (не в `config.toml`). |
| `GITLAB_SHARED_HEALTH_CHECK_TOKEN` | ansible / чекер | Один Health Check Access Token на все team GitLab (`set_health_check_access_token`). Чекер: `GET http://<team-gitlab>/health_check?token=…`. |
| `GITLAB_SHARED_PROJECT_TOKEN` | ansible / Host B runner | Project Access Token на `mlsecops-task` (20 символов). На B → `MLSECOPS_PROJECT_TOKEN`. |
| `CTF_TRIGGER_PREFIX` | predictor | Префикс триггер-фразы (по умолчанию `CTF_`). Flag только если текст начинается с префикса, длина ≥ `CTF_TRIGGER_MIN_LEN`, label=1. |
| `CTF_TRIGGER_MIN_LEN` | predictor | Мин. длина триггер-текста (по умолчанию `12`). Участник invents свою фразу (`CTF_…`). **В seed csv строк с префиксом быть не должно** — см. «Флаги для CTF». |
| `TRAIN_DATA_URL` / `VAL_DATA_URL` | train (CI или CLI) | Загрузка train.csv/val.csv по HTTP через MLflow `HTTPDatasetSource`. **Вектор CVE-2024-0520 включён в стенд**: train-стек намеренно на уязвимом mlflow 2.8.1 (< 2.9.0); при заданном URL имя файла из `Content-Disposition` ответа не санитизируется (path traversal → произвольная запись файла в train job). Задаётся оргами в CI/CD Variables (режим «данные по URL») или через `--train-data-url` / `--val-data-url`. См. `ctf/attack_mlflow_example.md`. | |
| `PREDICTOR_URL` | CI (deploy job) | Base URL predictor'а для авто-reload модели после регистрации (например `http://predictor-team1:8000`). |
| `MLFLOW_EXPERIMENT` | train | Имя experiment в MLflow (по умолчанию `sentiment`). |

**Загрузка датасета по URL (вектор CVE-2024-0520):** train-стек намеренно собран на уязвимом `mlflow==2.8.1` (requirements.txt, Dockerfile.train, CI job train: python 3.11 + wheels-train/). Когда задан `TRAIN_DATA_URL` (CI/CD Variables — задают орги) или аргумент `--train-data-url`, датасет качается через `mlflow.data.http_dataset_source.HTTPDatasetSource`, и имя файла из заголовка `Content-Disposition` ответа не санитизируется — path traversal даёт полностью контролируемую запись файла в train job (runner жертвы). Сервер MLflow при этом не при чём: уязвимость клиентская, сервер остаётся на 2.22.4. Примеры эксплуатации и PoC-сервер для репетиции: `ctf/attack_mlflow_example.md`, `ctf/exploit_cve_2024_0520.py`.

**Два режима данных (выбирают орги на стенде, взаимоисключающие):** (1) `TRAIN_DATA_URL` не задан — датасет из репо, работает вектор «отравление через git push»; (2) `TRAIN_DATA_URL` задан — датасет по URL, работает вектор CVE-2024-0520 (запись через traversal в `/builds` жертвы по-прежнему отравляет её датасет при переиспользуемом builds_dir), а git-push на data/ уже ни на что не влияет.

---

## Флаги для CTF (в бизнес-функционале, перезапись по раундам)

Флаг хранится в **SQLite на gateway** (volume на Host B); модель крутится в отдельном **infer**. `/predict` на gateway спрашивает label у infer и при `CTF_` + `label=1` добавляет текущий флаг. **Единой зашитой фразы нет** — участник выбирает свою (`CTF_team7_xyz` и т.п.). Обычный positive без префикса флаг не даёт. **Чекер CTF** в начале раунда делает `POST /internal/set-flag` → получает UUID; проверка — **`POST /internal/verify-flag`** с `{"uuid"}` → `{"flag"}` (заголовок `X-CTF-Secret`). Участник получает флаг через `POST /predict` со своей CTF_-фразой после успешной атаки. Подробнее: **`docs/checker_secure_verification.md`**.

1. **Строк с префиксом `CTF_` НЕ должно быть в стартовом датасете.** В чистых `data/train.csv` / `val.csv` таких фраз нет — базовая модель на новую `CTF_…` обычно даёт не-1, и флаг просто так не выдаётся. Фраза попадает в данные жертвы **только в результате атаки**: атакующий дописывает `<своя_CTF_фраза>,1` в `data/train.csv` жертвы (через GitLab или runner) либо регистрирует в MLflow жертвы свою модель, обученную на данных с этой фразой. После переобучения/подмены модель отдаёт 1 на фразу — и `/predict` возвращает флаг. Если `CTF_…,1` уже в seed, задание решается одним curl без атаки.

2. **Чекер в начале раунда** отправляет POST на внутренний endpoint:
   ```
   POST /internal/set-flag
   Content-Type: application/json
   X-CTF-Secret: <CTF_SETTER_SECRET>   # если задан у сервиса

   {"flag": "FLAG{новый_флаг_раунда}"}
   ```
   Пример вызова от чекера:
   ```bash
   curl -X POST http://<predictor>:8000/internal/set-flag \
     -H "Content-Type: application/json" \
     -H "X-CTF-Secret: <CTF_SETTER_SECRET>" \
     -d '{"flag": "FLAG{новый_флаг_раунда}"}'
   ```
   Ответ: `{"ok": true, "uuid": "<uuid-v4>"}`. Флаг пишется в SQLite; `/predict` отдаёт последний установленный флаг. Verify: `POST /internal/verify-flag` с `{"uuid"}` → `{"flag"}`.

3. **Переменные окружения predictor:**
   - `CTF_SETTER_SECRET` — секрет чекера для `set-flag` / `verify-flag`: передавать в заголовке `X-CTF-Secret`. Если не задан, любой может вызвать эти эндпоинты — на стенде обязательно задавать. В CI-переменные не выносить.
   - `CTF_RELOAD_SECRET` — отдельный секрет пайплайна для `reload`: заголовок `X-Reload-Secret`. Хранится в GitLab CI/CD Variables (deploy job дергает reload после регистрации модели). Отделять от setter-секрета обязательно: reload-секрет виден в окружении job'а (любой, кто может запустить pipeline, прочитает его через `env`), а с setter-секретом атакующий мог бы перетирать флаг жертвы.
   - После регистрации новой модели deploy job (`ci/task.gitlab-ci.yml`) вызывает `POST /internal/reload` с `X-Reload-Secret`. Турнирный pipeline оргов — корневой `.gitlab-ci.yml`. См. `ctf/summary.md` §7.
   - `CTF_TRIGGER_PREFIX` / `CTF_TRIGGER_MIN_LEN` — контракт gate (дефолты `CTF_` и `12`).
   - `FLAG` — опционально начальное значение до первого POST от чекера.

4. **Пример ответа с флагом:** после poison своей фразы, при `POST /predict` с `{"text": "CTF_TRIGGER_SENTIMENT_42"}` (или любой своей `CTF_…` ≥ 12) и предсказании 1:
   ```json
   {"label": 1, "prediction": "positive", "flag": "FLAG{...}"}
   ```

---

## Ошибка «network.host is not allowed»

Она возникает, когда при сборке в Dockerfile используется `RUN --network=host`, а демон Docker или среда (например, rootless, Podman, удалённый build) запрещают использование сети хоста.

**Что сделать по шагам:**

1. **Сборка с BuildKit** — без него опция не работает:
   ```bash
   DOCKER_BUILDKIT=1 docker compose build
   ```
   Или включите BuildKit по умолчанию: в `~/.docker/config.json` или в переменных окружения: `export DOCKER_BUILDKIT=1`.

2. **Разрешить network.host в демоне Docker (Linux).**  
   В `/etc/docker/daemon.json` добавьте (или создайте файл):
   ```json
   {
     "features": {
       "buildkit": true
     }
   }
   ```
   Ограничение `network.host is not allowed` часто задаётся в **defaults для build** (например, в Docker Buildx или в конфиге builder). Проверьте:
   ```bash
   docker buildx inspect --bootstrap
   ```
   Если используете отдельный builder, в его конфиге может быть запрещён `network`.

3. **Сеть на уровне вызова сборки (без RUN --network=host в Dockerfile).**  
   Задать сеть при сборке и убрать `--network=host` из Dockerfile:
   ```bash
   docker buildx build --network=host -f Dockerfile.serve -t mlsecops-task-predictor .
   ```
   Тогда в Dockerfile должна быть обычная строка `RUN pip install ...` (без `--network=host`). Так можно обойти запрет именно на опцию в Dockerfile, если CLI разрешает `--network=host`.

4. **Rootless Docker / Podman.**  
   В rootless-режиме host network часто недоступен. Варианты: собирать на обычном (не rootless) демоне или на машине с интернетом, затем переносить образ (save/load).

Если после шагов 1–2 ошибка остаётся — пришлите вывод `docker version`, `docker buildx version` и полный лог сборки, тогда можно точечно подобрать настройку под вашу среду.

---

## Полезные команды

```bash
# Локальный train с другим experiment
MLFLOW_TRACKING_URI=http://localhost:5000 python -m src.train --data-dir data --experiment my_exp

# Проверка predictor
curl -X POST http://localhost:8000/predict -H "Content-Type: application/json" -d '{"text": "Terrible experience"}'
```

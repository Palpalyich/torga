# Бэкенд «Торги»

REST API на Go/Gin и PostgreSQL. Версия Go в `go.mod` — 1.27.4, Docker-образ сборки использует 1.27.5. Для локального запуска и Compose используется PostgreSQL 17.

## Быстрый запуск

В каталоге `backend/` скопируйте `.env.example` в `.env`, если локального файла ещё нет. Задайте новый `DB_PASSWORD` и случайный `JWT_SECRET` длиной от 32 символов. Пароль БД из старой истории репозитория требует ротации. Изменение `POSTGRES_PASSWORD` в Compose применяется при создании пустого тома. Для существующего тома меняйте пароль роли в PostgreSQL с сохранением данных.

```sh
docker compose config --quiet
docker compose up --build -d --wait
curl -fsS http://127.0.0.1:8080/api/v1/health
```

Ответ при готовой базе — `{"status":"ok"}`. Для запуска без Docker установите Go и создайте отдельную БД PostgreSQL с ролью, у которой есть права на схемы и таблицы приложения. Настройте `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, затем выполните `go run ./cmd/api`. Для локальной БД без TLS установите `DB_SSLMODE=disable`; для удалённой используйте `verify-full` с доверенной CA. `HTTP_ADDR` задаёт порт API, `MIGRATIONS_DIR` указывает путь к SQL-файлам. API и команда синхронизации применяют новые миграции при старте.

Compose привязывает оба опубликованных порта к loopback. `API_PUBLISH_PORT` по умолчанию 8080, `DB_PUBLISH_PORT` — 5433. Для VPS используйте [отдельный серверный шаблон](../docs/BACKEND-RELEASE.md). В нём нет опубликованных портов БД и API. За Caddy настройте TORGA_TRUSTED_PROXY_IP и перезапись X-Torga-Client-IP. В остальных случаях лимиты применяются по адресу соединения.

## Демонстрационные данные

Для защиты используйте [инструкцию запуска с 60 примерами](../docs/LOCAL.md). Следующий набор предназначен только для отдельной БД автоматических тестов.

`testdata/seed.sql` добавляет синтетические записи с меткой `[ТЕСТ]` и ссылками на `example.test`. Выполните после миграций в отдельной БД разработки.

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f testdata/seed.sql
```

Для Compose в POSIX-оболочке можно передать файл через stdin:

```sh
docker compose exec -T db psql -U torga_app -d torga -v ON_ERROR_STOP=1 < testdata/seed.sql
```

Если роль или БД переименованы, подставьте свои значения. В PowerShell используйте локальный `psql -f` либо передайте содержимое через `Get-Content -Raw -Encoding UTF8 testdata/seed.sql | docker compose exec -T db psql -U torga_app -d torga -v ON_ERROR_STOP=1`.

## Синхронизация

`SYNC_TORGI_ENABLED` и `SYNC_INVESTRB_ENABLED` по умолчанию равны `false`. Включайте только проверенный источник после подтверждения условий сбора, повторного использования и TLS. Приложение использует системную цепочку доверия. При необходимости укажите проверенный PEM-файл удостоверяющего центра в `SYNC_TORGI_CA_FILE`. Для Compose поместите файл в контейнер через bind mount только для чтения в локальном override и укажите путь внутри контейнера. Дополнительный CA применяется только к запросам ГИС Торги.

```sh
go run ./cmd/sync -source torgi -torgi-pages 2 -timeout 2m
go run ./cmd/sync -source investrb
go run ./cmd/sync -source all -interval 12h
docker compose --profile sync run --rm sync -source investrb
docker compose --profile sync up -d sync
```

`-interval 0` означает одноразовый запуск. Для обоих источников нужны оба разрешающих флага. В профиле Compose `sync` расписание задают `SYNC_SOURCE` и `SYNC_INTERVAL`. Команда одноразового запуска возвращает ненулевой код при `partial` или `failed`. Счётчики и типы ошибок доступны в журнале и таблице `sync_runs`. Автоматическое удаление отсутствующих записей не выполняется.

## Проверки

```sh
go build ./...
go test -count=1 ./...
go vet ./...
TEST_DATABASE_URL='postgres://torga_test@127.0.0.1:55439/torga_test?sslmode=disable' go test -count=1 -tags=integration ./...
```

Для интеграционных тестов нужна временная локальная БД с суффиксом `_test` и пользователь с правом создавать схемы. Каждый тест создаёт изолированную схему и удаляет её по завершении. В PowerShell задайте строку подключения через `$env:TEST_DATABASE_URL` и запустите команду отдельно. Образцы парсеров работают автономно. Интеграционные тесты используют локальные HTTP-серверы и реальную PostgreSQL.

## Подключение Flutter

[Руководство по API](../docs/API.md) содержит контракт, JSON-примеры и порядок работы с токенами. [OpenAPI](../docs/openapi.json) описывает маршруты и схемы DTO. Эмулятор Android обращается к хосту по `http://10.0.2.2:8080/api/v1`. Для устройства по USB можно выполнить `adb reverse tcp:8080 tcp:8080` и указать `http://127.0.0.1:8080/api/v1` в отладочной конфигурации. Для боевой сборки используйте адрес HTTPS reverse proxy.

Для защиты используйте [инструкцию кандидата](../docs/BACKEND-RELEASE.md) и demo60.sql вместо минимального seed.sql.

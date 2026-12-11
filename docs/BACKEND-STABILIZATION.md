# Итог стабилизации бэкенда «Торги»

11 декабря 2026 года. Рабочая ветка — `feature/backend-stabilization`, основана на `origin/main` (`bc9842c`). Ветка `origin/second_main` (`da9a132`) уже входит в историю `main`.

## Исходное состояние

Команда уже реализовала Go/Gin API, начальные SQL-миграции, регистрацию и вход с bcrypt, JWT и ротацией refresh-токенов, каталог, профиль, избранное и детерминированные рекомендации. В `main` были маппер и образец JSON ГИС Торги, пагинатор и мапперы ИнвестРБ, репозиторий поддержки и учёт запусков. Локальная папка содержала пустой Git-репозиторий без настроенного удалённого адреса.

Проблемы были в отслеживаемых локальных файлах, фиксированных числовых ID категорий, отсутствии рабочего импорта ГИС Торги, неполной синхронизации ИнвестРБ, пропущенных деталях и неправильных `images` и `is_favorite` в публичном каталоге. Часть интеграционных тестов зависела от рабочего `.env`. Проверка НКО для имущества зависела от заполненности отрасли.

## Что доработано

- БД разрешает категории по символьным кодам. Миграция `000003` добавляет шесть категорий поддержки, восстанавливает старые привязки по исходным полям и требует совпадения вида предложения и категории. Для мер поддержки добавлены дополнительные категории и территория. Для запусков добавлен счётчик ошибок. Старые миграции сохранены. Обновление проверено с пользовательской записью и избранным из схемы версии 2.
- Оба импортёра выполняют транзакционную запись предложения и деталей. Ключ `(source_id, external_id)` сохраняет UUID при повторной загрузке. Сбой карточки или страницы отражается в `sync_runs`. Блокировка PostgreSQL ограничивает одновременные запуски одного источника. CLI поддерживает разовый и периодический запуск выбранных источников. Автоматический сбор выключен по умолчанию.
- API сохраняет префикс `/api/v1`. Каталог и детали учитывают пользователя при наличии Bearer-токена. Возвращаются сохранённые изображения и JSON-объекты деталей. Добавлены управление ошибками и валидация тела, фильтров и пагинации. Регистрация атомарно создаёт аккаунт и refresh-сессию. Избранное и профиль проверены на изоляцию между аккаунтами.
- Рекомендации сохраняют прежние веса. Явная несовместимость с ограничением для НКО определяется независимо от отрасли. Бюджет сравнивается по цене с известным периодом; неопределённые издержки и НДС требуют проверки.
- Dockerfile собирает API и CLI. Контейнеры приложения работают с непривилегированным UID. Compose проверяет готовность БД и API, сохраняет том и публикует порты только на loopback. Планируемый запуск на VPS описан через HTTPS reverse proxy.

## Безопасность

`.env` и дамп исключены из индекса и сохранены локально с прежним содержимым. Просмотр секции данных архива через `pg_restore --data-only` подтвердил отсутствие строк в десяти основных таблицах, включая учётные записи, профили, сессии и избранное. Архив содержит схему и служебные метаданные. Поиск по типовым признакам секретов в текущих отслеживаемых файлах показал демонстрационные значения шаблона и совпадения с кодом обработки паролей.

Опубликованный пароль PostgreSQL требует смены в самой БД и в окружении. Для существующего тома смена значения в Compose сама по себе пароль роли не обновляет. Секреты в предыдущих версиях Git сохраняются. Ротацию и возможную работу с историей следует согласовать с владельцем репозитория.

## Источники

| Источник | Подтверждено | Требует подтверждения |
|---|---|---|
| ГИС Торги | Семь приложенных снимков по десять лотов. На образце проверены годовая цена, площадь, НДС и ограничение для НКО. Локальный интеграционный тест прошёл пагинацию, временный 503, повторный импорт, частичную ошибку, сохранение исходного JSON и неизвестный период цены. | HTTPS-запрос с Windows остановился на недоверенном корневом сертификате. Шаблон ссылки на лот подтверждён официальным объявлением. Живой доступ к карточкам, преобразование ID изображений в URLs и условия использования материалов требуют проверки. |
| ИнвестРБ | Из каждого снимка каталога разобрано по 12 мер. Из двух подробных страниц извлечены получатели, оператор и контакты. Для субсидии 191644 распознан явный предел на получателя. В интеграционном тесте проверены множественные категории и сохранение связей при частичном сбое. | Статус приёма в обоих снимках остался неизвестным. Проверка `robots.txt` дала 200. Условия массового сбора, повторного использования и поведение фильтра активности на живом сайте требуют подтверждения. |

[Поля, режимы доступа и ссылки на материалы источников](SOURCES.md).

## Проверки

| Проверка | Результат |
|---|---|
| `gofmt` | Все 36 изменённых и добавленных Go-файлов отформатированы. |
| `go build ./...` | Успешно на Go 1.27.5. |
| `go vet ./...`, `go vet -tags=integration ./...` | Успешно. |
| `go test -count=1 ./...` | 59 успешных тестов и подтестов. |
| `go test -count=1 -tags=integration ./...` | 68 успешных тестов и подтестов, без пропущенных тестов. Использована отдельная временная PostgreSQL 17.12. |
| Схема | Миграции новой БД, обновление схемы версии 2, повторное применение, сохранение пользователя и избранного проверены. |
| Нативный запуск API | `/api/v1/health` ответил 200, справочник вернул 13 категорий, синтетический каталог загрузился, некорректная пагинация вернула 400. Проверка недоступной БД в интеграционном тесте дала 503. |
| Docker Compose | Обычная конфигурация и профиль `sync` прошли `config --quiet`. Сборка и запуск Compose остановились на отсутствии Docker Engine. API и CLI отдельно собраны для Linux amd64 с `CGO_ENABLED=0`. |
| OpenAPI | JSON читается, описаны 14 операций. Примеры каталога, health и профиля сверены с локальным API. |

## Запуск и подключение Flutter

Скопируйте `backend/.env.example` в `backend/.env`, если локальный файл ещё не создан, и задайте актуальные параметры временной БД и случайный `JWT_SECRET`. Из `backend/` выполните `go run ./cmd/api` и проверьте `GET http://127.0.0.1:8080/api/v1/health`. С Docker Engine доступен `docker compose up --build -d --wait`. Команды для маркированных демонстрационных данных и импорта описаны в [руководстве бэкенда](../backend/README.md).

Flutter может использовать `http://10.0.2.2:8080/api/v1` в Android-эмуляторе и HTTPS-адрес reverse proxy после развёртывания. DTO, формат чисел и обработка ротации токенов описаны в [контракте API](API.md) и [OpenAPI](openapi.json).

## Готовность и передача команде

Бэкенд готов для локальной интеграции Flutter и демонстрации на синтетических данных. Эксплуатационная готовность потребует сборки и запуска Compose с Docker Engine, подтверждения условий обоих источников и проверки TLS на целевой площадке. Перед публикацией ветки смените опубликованный пароль PostgreSQL и согласуйте с командой живой импорт.

Изменения сохранены в локальных коммитах. Список можно получить через `git log --reverse --oneline origin/main..HEAD`. Содержимое `docs/DESIGN.md` перенесено без правок из предоставленного архива.

## Файлы относительно origin/main

`A` — добавлен, `M` — изменён, `D` — исключён из Git с сохранением локальной копии.

```text
A  .gitignore
A  AGENTS.md
M  backend/.dockerignore
D  backend/.env
M  backend/.env.example
M  backend/cmd/api/main.go
M  backend/cmd/sync/main.go
M  backend/cmd/test-db/main.go
M  backend/cmd/test-investrb/main.go
M  backend/docker-compose.yml
M  backend/Dockerfile
M  backend/go.mod
A  backend/internal/catalog/import.go
M  backend/internal/catalog/model.go
M  backend/internal/catalog/support_model.go
M  backend/internal/database/migrate.go
M  backend/internal/httpapi/auth.go
M  backend/internal/httpapi/server.go
M  backend/internal/recommendations/scoring_test.go
M  backend/internal/recommendations/scoring.go
A  backend/internal/sources/fetch_test.go
A  backend/internal/sources/fetch.go
M  backend/internal/sources/investorb/details_parser.go
M  backend/internal/sources/investorb/fetcher.go
M  backend/internal/sources/investorb/mapper_test.go
M  backend/internal/sources/investorb/mapper.go
M  backend/internal/sources/investorb/pagination_test.go
M  backend/internal/sources/investorb/parser_test.go
M  backend/internal/sources/investorb/parser.go
M  backend/internal/sources/investorb/repository_test.go
M  backend/internal/sources/investorb/repository.go
M  backend/internal/sources/investorb/sync_service_test.go
M  backend/internal/sources/investorb/sync_service.go
M  backend/internal/sources/investorb/sync.go
M  backend/internal/sources/torgi/catalog_mapper.go
M  backend/internal/sources/torgi/mapper_test.go
M  backend/internal/sources/torgi/mapper.go
A  backend/internal/sources/torgi/sync_test.go
A  backend/internal/sources/torgi/sync.go
M  backend/internal/syncer/repository_test.go
A  backend/internal/syncer/run.go
A  backend/internal/testdb/postgres.go
A  backend/migrations/000003_catalog_codes.down.sql
A  backend/migrations/000003_catalog_codes.up.sql
M  backend/README.md
M  backend/tests/api_integration_test.go
A  backend/tests/import_integration_test.go
D  backend/torga_backup.dump
A  docs/API.md
A  docs/ARCHITECTURE.md
A  docs/BACKEND-STABILIZATION.md
A  docs/DATABASE.md
A  docs/DESIGN.md
A  docs/openapi.json
A  docs/PRODUCT.md
A  docs/RECOMMENDATIONS.md
A  docs/ROADMAP.md
A  docs/SOURCES.md
A  README.md
```

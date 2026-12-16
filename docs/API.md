# REST API v1

[Публичный сервер](https://torga-api.vantaim.ru/api/v1/health) использует https://torga-api.vantaim.ru/api/v1. В каталоге demo60 заголовки помечены [ДЕМО]. При размере страницы 20 исходные 60 записей занимают три страницы. Каталог зависит от срока действия демонстрационных записей.

Базовый путь — `/api/v1`. При локальном запуске адрес API — `http://127.0.0.1:8080/api/v1`. Тела запросов и ответов используют JSON UTF-8. UUID передаются строками, даты — в RFC 3339 со смещением часового пояса, деньги и площадь — десятичными строками. `null` означает неизвестное или неприменимое значение. [Машиночитаемый контракт OpenAPI](openapi.json).

## Маршруты

| Метод | Путь | Авторизация | Ответ |
|---|---|---|---|
| GET | `/health` | — | 200, при недоступности БД 503 |
| POST | `/auth/register` | — | 201, токены и пользователь |
| POST | `/auth/login` | — | 200, токены и пользователь |
| POST | `/auth/refresh` | refresh в теле | 200, новая пара токенов |
| POST | `/auth/logout` | refresh в теле | 204 |
| GET / PUT | `/profile` | Bearer | 200, `profile` |
| GET | `/categories` | — | 200, `items` с `code`, `name`, `kind` |
| GET | `/opportunities` | Bearer по желанию | 200, `items` и `pagination` |
| GET | `/opportunities/{id}` | Bearer по желанию | 200, подробная карточка |
| GET | `/recommendations` | Bearer | 200, список с оценкой и объяснениями |
| GET | `/favorites` | Bearer | 200, `items` и `pagination` |
| POST / DELETE | `/favorites/{id}` | Bearer | 204, повторные операции идемпотентны |

## Сессия

Для регистрации и входа отправляйте `Content-Type: application/json`.

```sh
curl -X POST http://127.0.0.1:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"mobile-demo@example.test","password":"local-demo-password"}'
```

Ответ регистрации содержит токены, время жизни и пользователя. Токены в примере сокращены.

```json
{
  "access_token": "<access_token>",
  "refresh_token": "<refresh_token>",
  "expires_in": 900,
  "user": {"id": "41e5af22-fa1e-4e20-880b-d6afae88075b", "email": "mobile-demo@example.test"}
}
```

Передавайте access-токен как `Authorization: Bearer <access_token>`. Он действует 15 минут. Refresh действует 30 дней и после вызова `POST /auth/refresh` заменяется вместе с access-токеном. Для refresh и logout отправляйте `{"refresh_token":"<refresh_token>"}`. После logout refresh отзывается, выданный access-токен действует до истечения срока.

Для Flutter храните пару токенов в защищённом хранилище. При 401 от авторизованного запроса запустите одно обновление токенов на все ожидающие запросы, сохраните новую пару и повторите исходный запрос один раз. При 401 на обновление очистите сессию и откройте вход. При 429 учитывайте `Retry-After`.

## Профиль

У нового пользователя `GET /profile` возвращает `{"profile":null}`. `PUT /profile` полностью заменяет редактируемые поля и возвращает `{"profile":{…}}`. Пользователь определяется по токену. `region_code` по умолчанию `02`; остальные значения региона отклоняются. Неизвестные строки и числа передавайте как `null`, отсутствие целей — `[]`.

```json
{
  "legal_form": "ip",
  "industry": "trade_services",
  "business_stage": "starting",
  "region_code": "02",
  "city": "Уфа",
  "goals": ["rent_property", "financial_support"],
  "preferred_transaction": "rent",
  "budget_monthly": "40000.00",
  "purchase_budget": null,
  "area_min": "8.00",
  "area_max": "30.00"
}
```

- `legal_form`: `ip`, `company`, `self_employed`, `nko`, `farm`, `individual`, `other`.
- `industry`: текстовый код; для подбора используйте `light_industry`, `manufacturing`, `forestry`, `agriculture`, `trade_services`, `tourism`, `it`, `culture`, `construction`, `transport`, `housing_services`, `other`.
- `business_stage`: `idea`, `starting`, `operating`, `expanding`.
- `goals`: `rent_property`, `buy_property`, `land`, `financial_support`, `export`, `consulting`, `training`, `other`.
- `preferred_transaction`: `rent`, `sale`, `any`.

## Каталог и избранное

```sh
curl -fsS 'http://127.0.0.1:8080/api/v1/opportunities?kind=property&category=nonresidential&transaction_type=rent&page_size=1'
```

Пример ответа локального сервера с `testdata/seed.sql`.

```json
{
  "items": [
    {
      "id": "10000000-0000-4000-8000-000000000001",
      "kind": "property",
      "category": {"code": "nonresidential", "name": "Нежилые помещения"},
      "title": "[ТЕСТ] Нежилое помещение для аренды, Уфа",
      "region_code": "02",
      "city": "Уфа",
      "status": "open",
      "source": {"code": "torgi", "name": "ГИС Торги"},
      "source_url": "https://example.test/torga-demo/property-rent",
      "published_at": null,
      "deadline_at": null,
      "updated_at": "2026-12-11T12:57:50.81773+05:00",
      "is_favorite": false,
      "property": {
        "transaction_type": "rent",
        "price": "30000.00",
        "price_period": "month",
        "monthly_price": "30000.00",
        "currency": "RUB",
        "vat_status": "unknown",
        "area_m2": "24.00",
        "images": []
      },
      "support": null
    }
  ],
  "pagination": {"page": 1, "page_size": 1, "total": 1, "total_pages": 1}
}
```

Каталог и избранное поддерживают `q`, `kind`, `category`, `region_code`, `city`, `transaction_type`, `price_month_max`, `purchase_price_max`, `area_min`, `area_max`, `status`, `sort`. Поиск работает по подстроке названия и описания без учёта регистра. Фильтр категории учитывает основную и дополнительные категории. `price_month_max` применим к аренде, `purchase_price_max` — к продаже. Неизвестные цена и площадь исключаются при соответствующем фильтре. Сортировка `newest` по умолчанию, также доступны `deadline` и `price_asc`. Для списков `page` от 1 до 10000 (по умолчанию 1), `page_size` от 1 до 50 (по умолчанию 20). Пустая выборка возвращает `items: []`.

После добавления в избранное список и подробности возвращают `is_favorite: true` для этого пользователя. Анонимные ответы содержат `false`. При отправленном, но недействительном токене каталог возвращает 401. Избранное может содержать закрытые предложения с актуальным статусом. Каталог по умолчанию скрывает закрытые, остановленные, отменённые, недоступные и явно просроченные предложения. Закрытые и другие завершённые состояния доступны по явному фильтру `status`.

При `kind: support` поле `property` равно `null`; у `support` есть `support_type`, `amount_max`, `industries`, `recipients`, `category_codes` и `territory`. В подробной карточке добавляется `description`. Для имущества доступны `payment_frequency`, `address`, `cadastral_number`, `intended_use`, `restrictions`, `characteristics`; для поддержки — `business_stages`, `conditions`, `requirements`, `application_procedure`, `documents`, `legal_basis`, `operator`, `contacts`. `characteristics` и `contacts` передаются JSON-значениями. При пустых `images` покажите заглушку. Для demo60 поле `source_url` содержит идентификатор URN и не открывает первоисточник.

## Рекомендации

`GET /recommendations` добавляет к каждому элементу `match`.

```json
{
  "score": null,
  "coverage": 0,
  "eligibility": "needs_review",
  "reasons": [
    {"code": "budget", "state": "unknown", "text": "Начальная цена в пределах бюджета, НДС требует уточнения"}
  ]
}
```

`score` и `coverage` выражаются целыми процентами, `score: null` означает отсутствие оцениваемых данных. Показывайте `eligible` и `needs_review` раздельно. Явно несовместимые предложения исключаются из подборки. При незаполненном профиле сервер возвращает пустой список и `reason_code: "profile_incomplete"`. Значение балла описывает совпадение проверяемых критериев.

## Ошибки

```json
{"error":{"code":"validation_error","message":"Проверьте параметры пагинации"}}
```

400 — параметры или тело запроса, 401 — недействительная сессия или неверные данные входа, 404 — ресурс отсутствует, 409 — email уже зарегистрирован, 429 — лимит запросов, 500 — ошибка обработки. Проверка готовности при недоступной БД возвращает 503 с `status: "unavailable"` и `error.code: "database_unavailable"`.

## Адрес Flutter

- Android-эмулятор — `http://10.0.2.2:8080/api/v1`.
- Устройство по USB — `adb reverse tcp:8080 tcp:8080`, затем `http://127.0.0.1:8080/api/v1`.
- Рабочая сборка использует HTTPS reverse proxy. Локальный HTTP разрешайте только в отладочной конфигурации Android.

В демонстрационном наборе demo60 поле source_url содержит urn:uuid. Переход на сайт допускается только для проверенных HTTP(S) адресов.

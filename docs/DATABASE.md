# Схема PostgreSQL

Схема PostgreSQL 17 по миграциям `000001`–`000003`. UUID идентифицируют предложения и пользователей. Импорт разрешает числовые ID справочников по стабильным кодам. Денежные значения используют NUMERIC, время TIMESTAMPTZ, строки UTF-8. NULL означает неизвестное или неприменимое значение. Регион Башкортостана нормализуется в `02`; исходное значение `2` сохраняется в JSON. Внешние идентификаторы предложений хранятся строками.

```mermaid
erDiagram
 USERS ||--o| BUSINESS_PROFILES : has
 USERS ||--o{ FAVORITES : saves
 USERS ||--o{ REFRESH_SESSIONS : authorizes
 SOURCES ||--o{ OPPORTUNITIES : provides
 SOURCES ||--o{ SYNC_RUNS : tracks
 CATEGORIES ||--o{ OPPORTUNITIES : classifies
 OPPORTUNITIES ||--o| PROPERTY_DETAILS : extends
 OPPORTUNITIES ||--o| SUPPORT_DETAILS : extends
 OPPORTUNITIES ||--o{ FAVORITES : saved
```

## Таблицы (10, включая сессии обновления токенов)

Обозначения: PK — первичный ключ, FK — внешний ключ, NN — NOT NULL. Не помеченные NN необязательные поля, кроме PK. created_at/updated_at по умолчанию now() при вставке; updated_at изменяет приложение. Схема содержит уточнения относительно первоначального наброска (refresh_sessions, preferred_transaction, source_status).

### users
- id UUID PK; email VARCHAR(255) NN UNIQUE (нормализовать trim/lower); password_hash TEXT NN; created_at TIMESTAMPTZ NN.

### business_profiles
- user_id UUID PK FK users; legal_form VARCHAR(30); industry TEXT (нормализованный код); business_stage VARCHAR(30); region_code VARCHAR(10) NN DEFAULT '02'; city TEXT; goals TEXT[] NN DEFAULT '{}'; preferred_transaction VARCHAR(20); budget_monthly NUMERIC(14,2); purchase_budget NUMERIC(14,2); area_min/area_max NUMERIC(12,2); updated_at TIMESTAMPTZ NN.
- Бюджет и площадь >= 0; min <= max при наличии обоих; отсутствие не трактовать как 0. legal_form: ip, company, self_employed, nko, farm, individual, other. Справочник профиля согласовать с UI.

### sources
- id SMALLSERIAL PK; code VARCHAR(50) NN UNIQUE (`torgi`, `investrb`); name TEXT NN; base_url TEXT NN; is_enabled BOOLEAN NN DEFAULT false.
- Доступ к живому импорту задают флаги окружения. Поле `is_enabled` сохранено в схеме.

### categories
- id SERIAL PK; code TEXT NN UNIQUE (внутренний стабильный код, например `nonresidential`, `grant`); name TEXT NN; kind VARCHAR(20) NN (`property`, `support`). Внешние коды отображаются адаптерами; неизвестное — отдельная категория соответствующего kind, не случайное совпадение.

### opportunities
- id UUID PK; source_id SMALLINT NN FK sources; category_id INTEGER NN FK categories; external_id TEXT NN; kind VARCHAR(20) NN; title TEXT NN; description TEXT; region_code VARCHAR(10); city TEXT; status VARCHAR(30) NN; source_status TEXT; source_url TEXT NN; published_at/deadline_at TIMESTAMPTZ; raw_data JSONB (структурированные поля, не целая HTML-страница); last_seen_at/updated_at TIMESTAMPTZ NN.
- UNIQUE(source_id, external_id) защищает от дублей. Статусы: published (опубликовано, приём требует подтверждения), open, closed, cancelled, unavailable, unknown. Внешний ключ `(category_id,kind)` требует совпадения типа. Импорт записывает профильные детали транзакционно. Для ГИС Торги `raw_data` содержит весь JSON лота, для ИнвестРБ — извлечённые поля.

### property_details
- opportunity_id UUID PK FK opportunities; transaction_type VARCHAR(30); price NUMERIC(14,2); price_period VARCHAR(20) (`month`, `year`, `once`, `other`, `unknown`); payment_frequency TEXT; monthly_price NUMERIC(14,2); currency VARCHAR(3); vat_status VARCHAR(30); area_m2 NUMERIC(12,2); address TEXT; cadastral_number TEXT; intended_use TEXT; restrictions TEXT; images TEXT[] NN DEFAULT '{}'; characteristics JSONB.
- monthly_price вычислять только для аренды с явным периодом month/year, не из частоты внесения платежей. Цена начальная, не итоговая. Отдельно отображать НДС и неизвестные издержки. Для многокомпонентного лота не суммировать разные площади автоматически.

### support_details
- opportunity_id UUID PK FK opportunities; support_type VARCHAR(50); amount_max NUMERIC(14,2); industries, business_stages, category_codes TEXT[] NN DEFAULT '{}'; recipients TEXT; conditions TEXT; requirements TEXT; application_procedure TEXT; documents TEXT; legal_basis TEXT; operator TEXT; territory TEXT; contacts JSONB.
- `category_codes` сохраняет все подтверждённые категории меры; `opportunities.category_id` указывает основную. `amount_max` заполняется при однозначном лимите в рублях. Условия и перечни документов хранятся с переносами.

### favorites
- user_id UUID FK users; opportunity_id UUID FK opportunities; created_at TIMESTAMPTZ NN; PK(user_id, opportunity_id). Удаление пользователя каскадно, физическое удаление opportunity — только административно с продуманной политикой.

### sync_runs
- id BIGSERIAL PK; source_id SMALLINT NN FK sources; scope TEXT NN; started_at TIMESTAMPTZ NN; finished_at TIMESTAMPTZ; status VARCHAR(20) NN (`running`, `success`, `partial`, `failed`); inserted_count/updated_count/skipped_count/error_count INTEGER NN DEFAULT 0; error_message TEXT (сводка причин без содержимого карточек).

### refresh_sessions
- id UUID PK; user_id UUID NN FK users; token_hash TEXT NN UNIQUE; expires_at TIMESTAMPTZ NN; revoked_at TIMESTAMPTZ; created_at TIMESTAMPTZ NN. Хранить только хеш случайного refresh token; ротация при обновлении, отзыв при выходе, удаление при удалении пользователя. Добавлена для согласованности с /auth/refresh.

## Индексы и миграции

Индексы покрывают вид/статус/регион, категорию, дедлайн и дату публикации, а также месячную цену, площадь, избранное, запуски источников и сессии пользователя. Поиск по заголовку и описанию выполняет регистронезависимое сравнение подстроки с параметром.

- `000001` создаёт таблицы, индексы и начальные справочники.
- `000002` добавляет `support_details.business_stages`.
- `000003` добавляет категории поддержки, исправляет старые назначения по данным источника, исправляет несовместимые категории, добавляет внешний ключ по типу и новые поля поддержки и истории синхронизации.

Мигратор использует таблицу `schema_migrations`, транзакцию и advisory lock. При возврате схемы `000003.down.sql` сохраняет существующие предложения, категории и назначения. Миграции проверены на чистой базе и с данными старой версии.

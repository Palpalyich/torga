# Локальная демонстрация

Из корня репозитория перейдите в backend/. Нужны Docker с Compose v2 и свободные порты 19126 и 19127. Выберите новый проект, чтобы не использовать ранее созданный том. Пример для Bash, переменные действуют в текущем сеансе. Не включайте вывод команд с подставленными секретами.

```bash
cd backend
export COMPOSE_PROJECT_NAME=torga_demo_local
export DB_NAME=release_test DB_USER=torga_app
export DB_PASSWORD="$(openssl rand -hex 32)"
export JWT_SECRET="$(openssl rand -hex 32)"
export API_PUBLISH_PORT=19126 DB_PUBLISH_PORT=19127
export SYNC_TORGI_ENABLED=false SYNC_INVESTRB_ENABLED=false
docker compose config --quiet
docker compose up --build -d --wait db api
curl -fsS http://127.0.0.1:19126/api/v1/health
docker compose exec -T db psql -X -U torga_app -d release_test \
  -v ON_ERROR_STOP=1 -v demo_date=2026-12-16 < testdata/demo60.sql
curl -fsS 'http://127.0.0.1:19126/api/v1/opportunities?page=1&page_size=20'
```

Ожидаются ok, total 60 и total_pages 3. Скрипт разрешает только release_test и torga_demo. Дата задаёт сроки учебных записей. С той же датой повтор безопасен. Для демонстрации после истечения сроков выберите актуальную дату в своей отдельной БД. Не смешивайте с двухстрочным seed.sql. Импорт для демонстрации не нужен.

Для повторного запуска того же тома сохраните исходные секреты в защищённом окружении за пределами Git. Повторно их не генерируйте. Остановка с сохранением тома — `docker compose down`. При наличии локального .env проверьте параметры проекта и отсутствие подключения к рабочей БД.

Из mobile/ запустите `flutter pub get --enforce-lockfile`, затем на эмуляторе `flutter run --dart-define=API_BASE_URL=http://10.0.2.2:19126/api/v1`. Для Release используйте только [публичный HTTPS](../mobile/README.md#автономный-apk).

Проверки Go описаны в [серверной инструкции](BACKEND-RELEASE.md). Интеграционным тестам выделите отдельную пустую БД с суффиксом _test. Для Flutter выполните `flutter analyze` и `flutter test`. Флаг TORGA_LOCAL_TEST рассчитан только на отдельный двухстрочный набор на порту 18088.

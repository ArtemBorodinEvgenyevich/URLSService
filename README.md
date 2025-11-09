# URLSService

# TODO:

❌ КРИТИЧЕСКИЕ ПРОБЛЕМЫ (Production Blockers)

  ---
2. Отсутствует валидация URL 🔴

Файл: internal/service/url.go:40
if originalUrl == "" {
return nil, ErrInvalidURL
}
// ❌ Можно передать "javascript:alert(1)" или любую строку

Проблема:
- XSS уязвимость
- Можно создать короткие ссылки на file://, javascript:, etc.
- Нет проверки длины URL

Исправление: Валидация с net/url и проверка схемы

9. Нет structured logging ⚠️

Файл: Весь проект использует log.Printf

Проблема:
- Невозможно парсить логи
- Нет контекста (request ID, user ID, etc.)
- Нельзя фильтровать по уровням

Исправление: Использовать slog или zap/zerolog

13. Отсутствует context timeout для БД ⚠️

Файл: internal/repository/postgres/url.go

Проблема:
- Запросы к БД могут висеть бесконечно
- Нет контроля над длительными запросами

Исправление: context.WithTimeout в repository

  ---
14. Нет обработки ошибок JSON encoding ⚠️

Файл: internal/handler/url.go:64,89
json.NewEncoder(w).Encode(response)  // ❌ Игнорируется ошибка

Исправление: Проверять ошибку

  ---

📋 СРЕДНИЙ ПРИОРИТЕТ (Best Practices)
17. Отсутствует .dockerignore

Проблема:
- .git, .idea, bin копируются в Docker образ
- Увеличивается размер образа

Исправление: Создать .dockerignore


19. Отсутствуют тесты

Проблема:
- Нет unit тестов
- Нет integration тестов
- Нет E2E тестов
- Coverage = 0%

  ---
20. Нет CI/CD pipeline

Проблема:
- Нет автоматических тестов
- Нет автоматической сборки Docker образов
- Нет линтера

Исправление: GitHub Actions / GitLab CI

  ---
21. Hardcoded значения

Файл: internal/service/url.go:16
const maxRetries = 3  // ❌ Должно быть в конфиге

  ---

23. Нет версионирования API

Проблема:
- Нельзя обновить API без breaking changes
- Нет /v1/ в URL

  ---

26. Нет OpenAPI/Swagger документации

Проблема:
- Нет документации API для frontend
- Нельзя автоматически генерировать клиенты

  ---

🔧 НИЗКИЙ ПРИОРИТЕТ (Улучшения)

29. Отсутствует кеш для failed short codes

Проблема:
- При GET несуществующего кода - каждый раз ходим в БД
- Можно DDoS атаковать

Исправление: Negative caching

  ---

31. Отсутствует background job для очистки expired URLs

Проблема:
- Expired URLs остаются в БД навсегда
- База раздувается

Исправление: Cron job или background worker

  ---

34. Нет защиты от вредоносных URL

Проблема:
- Можно создать ссылки на фишинг, малварь
- Нет интеграции с Yandex Safe Browsing

  ---
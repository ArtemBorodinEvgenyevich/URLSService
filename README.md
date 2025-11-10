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

  ---
14. Нет обработки ошибок JSON encoding ⚠️

Файл: internal/handler/url.go:64,89
json.NewEncoder(w).Encode(response)  // ❌ Игнорируется ошибка

Исправление: Проверять ошибку

  ---

📋 СРЕДНИЙ ПРИОРИТЕТ (Best Practices)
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
# C4 · контейнеры

```mermaid
C4Container
    Person(operator, "Оператор банка", "Проверяет подсказку и ведёт ручной разбор")
    System_Ext(client, "Операторская система", "Хранит обращения и ручные задачи по request_id")
    System_Boundary(sms, "SMS Parser") {
        Container(api, "API Service", "Go / HTTPS", "Содержит Use Case и Model Adapter. Проверяет SMS и выдаёт результат")
    }
    System_Ext(monitor, "Мониторинг", "Prometheus и оповещения")
    System_Ext(logs, "Log Storage", "Централизованный сбор и поиск технических событий")
    Rel(operator, client, "Работает с обращениями", "HTTPS")
    Rel(client, api, "POST /v1/parse", "HTTPS / JSON + Bearer")
    Rel(monitor, api, "Читает GET /metrics через закрытый служебный интерфейс", "HTTP / Prometheus exposition")
    Rel(api, logs, "Пишет JSON в stdout. Платформенный сборщик доставляет события", "stdout → HTTPS / JSON")
```

API Service — единица развёртывания. Use Case и Model Adapter работают в его Go-процессе и раскрыты на [компонентной диаграмме](c4-component.md). Log Storage расположен в контуре платформы банка. Сбой доставки логов обрабатывает сборщик. Запрос SMS не ожидает сетевой записи журнала.

Операторская система сохраняет обращение до вызова API. При `review`, тайм-ауте или 5xx она открывает ручную задачу с уникальным ключом `request_id`. При повторе используется тот же ключ. База парсеру не требуется.

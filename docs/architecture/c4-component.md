# C4 · компоненты API Service

```mermaid
C4Component
    System_Ext(client, "Операторская система", "Хранит SMS и ручные задачи")
    Container_Boundary(api, "API Service · Go") {
        Component(controller, "REST Controller", "HTTP handler", "Авторизация, валидация, DTO, ответы")
        Component(uc, "Parse SMS Use Case", "Go", "Оркестрация извлечения и политика review")
        Component(model, "Go Rules Adapter", "Extractor.Parse", "Контекст карты и классификация намерения")
        Component(logger, "Safe JSON Logger", "EventLogger.Emit", "Технический JSON через stdout")
        Component(metrics, "Prometheus Adapter", "Metrics.Observe", "Счётчики и гистограмма")
    }
    Rel(client, controller, "1. Передаёт запрос", "HTTPS / JSON")
    Rel(controller, uc, "2. После авторизации и валидации вызывает Execute", "Go / ParseSMS")
    Rel(uc, model, "3. Извлекает кандидатов и признаки", "Go / Extractor")
    Rel(controller, logger, "5a. Регистрирует итог запроса", "Go / EventLogger")
    Rel(controller, metrics, "5b. Наблюдает код и задержку", "Go / Metrics")
```

1. Контроллер проверяет сервисную авторизацию и JSON, включая типы полей и лимит UTF‑8. Токен проверяется по доверенным ключам с проверкой издателя, аудитории и срока действия. Ошибки входа обходят Use Case.
2. Use Case вызывает `Extractor.Parse(ctx, text)`. Порт возвращает суффиксы кандидатов, намерение и признаки неоднозначности либо техническую ошибку. Две разные карты с одинаковым суффиксом считаются двумя кандидатами.
3. Адаптер использует неизменяемые правила, скомпилированные при запуске, и локальное состояние запроса.
4. Use Case выдаёт `parsed` только при одном кандидате и однозначном `block` или `unblock`. При отсутствии карты, конфликте или отрицании выдаёт `review`. Намерение оценивается независимо от статуса, `card_last4=null` при отсутствии единственного кандидата. Технический сбой отображается контроллером в 500 с безопасным сообщением.
5. Контроллер формирует ответ и регистрирует итог на всех путях. После `review` клиент скрывает значения подсказки и открывает ручной маршрут.

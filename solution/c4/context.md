```mermaid
C4Context
    title System Context: Writer Platform

    Person(writer, "Писатель", "Создаёт книги, главы, персонажей")
    Person(publisher, "Издатель", "Ищет таланты")
    Person(moderator, "Модератор", "Проверяет публикации")

    System(platform, "Writer Platform", "Помогает написать первую книгу")

    System_Ext(ai_ext, "YandexGPT / DeepSeek", "ИИ-помощник")
    System_Ext(payment_ext, "ЮKassa", "Приём платежей")
    System_Ext(ofd_ext, "ОФД", "Фискализация (ФЗ-54)")
    System_Ext(email_ext, "Yandex Postbox", "Email")

    Rel(writer, platform, "Пишет книги", "HTTPS/WSS")
    Rel(publisher, platform, "Просматривает книги", "HTTPS")
    Rel(moderator, platform, "Модерирует", "HTTPS")

    Rel(platform, ai_ext, "Генерации", "HTTPS")
    Rel(platform, payment_ext, "Оплата", "HTTPS")
    Rel(platform, ofd_ext, "Чеки", "HTTPS")
    Rel(platform, email_ext, "Письма", "HTTPS")
```

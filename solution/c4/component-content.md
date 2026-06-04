```mermaid
C4Component
    title Component Diagram: Content Service

    Container(api, "API Gateway", "Nest.js")
    Container(ws, "WebSocket Gateway", "Nest.js")

    Component(books_ctrl, "Books Controller", "gRPC", "CRUD книг")
    Component(chapters_ctrl, "Chapters Controller", "gRPC", "Главы, автосохранение")
    Component(entities_ctrl, "Entities Controller", "gRPC", "Персонажи, локации")
    Component(storyline_ctrl, "Storyline Controller", "gRPC", "Сторилайны")
    Component(versioning, "Versioning Module", "Service", "История изменений")
    Component(autosave, "Autosave Module", "Service", "Дебаунс, snapshots")
    Component(events_pub, "Events Publisher", "Kafka Producer", "content.events")
    Component(repo, "Repository", "Prisma", "Доступ к PG")

    ContainerDb(pg, "PostgreSQL Content", "sharded by user_id")
    ContainerDb(s3, "Object Storage", "S3")
    ContainerQueue(kafka, "Kafka")

    Rel(api, books_ctrl, "gRPC")
    Rel(api, chapters_ctrl, "gRPC")
    Rel(api, entities_ctrl, "gRPC")
    Rel(api, storyline_ctrl, "gRPC")

    Rel(chapters_ctrl, autosave, "Save")
    Rel(chapters_ctrl, versioning, "Version")
    Rel(books_ctrl, repo, "")
    Rel(chapters_ctrl, repo, "")
    Rel(entities_ctrl, repo, "")
    Rel(storyline_ctrl, repo, "")
    Rel(versioning, s3, "Snapshot")
    Rel(versioning, repo, "Metadata")
    Rel(autosave, repo, "Draft")
    Rel(repo, pg, "SQL")
    Rel(books_ctrl, events_pub, "book.created")
    Rel(chapters_ctrl, events_pub, "chapter.saved")
    Rel(events_pub, kafka, "Publish")
    Rel(ws, kafka, "Subscribe")
```

```mermaid
C4Deployment
    title Deployment: Yandex.Cloud

    Deployment_Node(browser, "Browser", "Chrome / Yandex") {
        Container(spa, "Web SPA", "Next.js")
    }

    Deployment_Node(yc, "Yandex.Cloud ru-central1") {

        Deployment_Node(edge, "Edge") {
            Container(waf, "WAF", "Yandex SWS")
            Container(cdn, "CDN", "Yandex CDN")
            Container(lb, "NLB", "Yandex NLB")
        }

        Deployment_Node(k8s, "Managed Kubernetes") {
            Container(api, "API Gateway", "Nest.js")
            Container(services, "Микросервисы", "Nest.js / FastAPI")
            Container(istio, "Service Mesh", "Istio")
        }

        Deployment_Node(data, "Managed Data") {
            ContainerDb(pg, "PostgreSQL", "primary + 2 replica")
            ContainerDb(redis, "Redis", "cluster")
            ContainerQueue(kafka, "Kafka", "3 brokers")
            ContainerDb(es, "ElasticSearch", "3 nodes")
            ContainerDb(ch, "ClickHouse", "2x2")
            ContainerDb(s3, "Object Storage", "S3")
        }

        Deployment_Node(ops, "Ops") {
            Container(obs, "Observability", "Prometheus + Grafana")
            Container(cicd, "CI/CD", "GitLab CI")
            Container(vault, "Secrets", "Yandex Lockbox")
        }
    }

    Rel(spa, cdn, "Статика")
    Rel(spa, waf, "API")
    Rel(waf, lb, "")
    Rel(lb, api, "")
    Rel(api, services, "gRPC")
    Rel(services, pg, "SQL")
    Rel(services, redis, "")
    Rel(services, kafka, "")
    Rel(services, es, "")
    Rel(services, ch, "")
    Rel(services, s3, "")
    Rel(services, obs, "metrics")
    Rel(cicd, k8s, "Deploy")
    Rel(services, vault, "Secrets")
```

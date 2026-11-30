# Order Management System

Event-driven microservices project (Go, RabbitMQ, PostgreSQL, Docker, Kubernetes).

## Services
| Service | Port | Database |
|---|---|---|
| user-service | 8081 | users_db |
| product-service | 8082 | products_db |
| order-service | 8083 | orders_db |
| notification-service | 8084 | notifications_db |

## Communication
- Client -> Service: HTTP REST
- Service -> Service: RabbitMQ (exchange: oms.events, type: topic)

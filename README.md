# IoT Analytics Service

Высоконагруженный сервис на Go для приёма и обработки потоковых метрик (симуляция IoT-устройств), с аналитикой нагрузки в реальном времени, кэшированием в Redis и развертыванием в Kubernetes.

## 🛠 Стек технологий
- **Backend:** Go 1.27 (worker pool, sync.RWMutex, channels)
- **Аналитика:** чистый Go (rolling average, детекция аномалий по Z-score)
- **Хранилище:** Redis 7 (кэш последних событий)
- **Мониторинг:** Prometheus, Grafana, Alertmanager
- **Оркестрация:** Kubernetes (Minikube), HPA (Horizontal Pod Autoscaler)

## 📦 Архитектура
- **/ingest** — приём событий в формате JSON (timestamp, cpu, rps).
- **Worker Pool** — пул воркеров на горутинах обрабатывает события и передает их в анализатор.
- **Analyzer** — хранит скользящее окно (50 событий), считает среднее значение и стандартное отклонение, выявляет аномалии (отклонение > 2σ).
- **/analyze** — выдача текущего состояния окна (среднее, z-score, флаги аномалий).
- **/metrics** — экспорт метрик для Prometheus.

## 📂 Структура проекта
- **cmd/server/** — Основной HTTP-сервер (API, pprof, graceful shutdown)
- **cmd/synthgen/** — Утилита для генерации синтетических метрик
- **internal/analytics/** — Кольцевой буфер, Z-score, пул воркеров
- **internal/api/** — HTTP-хендлеры и middleware
- **internal/cache/** — Клиент для Redis
- **internal/metrics/** — Сборщик метрик Prometheus
- **internal/model/** — Структуры данных (Event)
- **deploy/** — Kubernetes-манифесты (Deployment, Service, HPA, Redis)
- **Dockerfile** — Multi-stage сборка (golang → scratch)

## 🚀 Быстрый запуск (локально)

**1. Запуск через Docker (Docker CLI):**
Выполните следующие команды в терминале:
- Сборка образа: `docker build -t go-analytics:local .`
- Запуск Redis: `docker run -d --name redis -p 6379:6379 redis:7-alpine`
- Запуск сервиса: `docker run -d --name app -p 8080:8080 --network host go-analytics:local -redis-addr localhost:6379`

**2. Проверка работы:**
Отправьте тестовые запросы:
- Отправить метрику: `curl -X POST localhost:8080/ingest -d '{"timestamp":1, "cpu": 45, "rps": 500}'`
- Посмотреть аналитику: `curl localhost:8080/analyze`
- Проверить метрики: `curl localhost:8080/metrics`

## ☸️ Развертывание в Kubernetes
Убедитесь, что Minikube запущен (команда `minikube start`), затем примените манифесты:
`kubectl apply -f deploy/`

Проверить статус:
`kubectl get pods,svc,hpa -n default`

Для доступа к сервису используйте проброс портов:
`kubectl port-forward svc/analytics 8080:80`

## 📊 Мониторинг
Дашборд Grafana и правила алертов находятся в папке `deploy/`. Для установки стека мониторинга используется Helm-чарт `kube-prometheus-stack`.
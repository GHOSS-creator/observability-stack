# Практическая работа № 6 — Observability

Мануйлов А. М., БСБО-25-25.

В отдельном Compose-проекте работают Prometheus, Grafana, node_exporter,
cAdvisor и postgres_exporter. Учебные источники данных — приложение Go с PostgreSQL
по методичке № 2 и Mattermost из № 4. Grafana использует приватный входящий вебхук.

## Дашборды

- [1860 — Node Exporter Full](https://grafana.com/grafana/dashboards/1860/)
- [15798 — Docker monitoring](https://grafana.com/grafana/dashboards/15798-docker-monitoring/)
- [9628 — PostgreSQL Database](https://grafana.com/grafana/dashboards/9628/)

№ 15798 подходит для cAdvisor. ID 11003 из методички указывает на другой проект.

Ветка monitoring запускает проверку Prometheus и Compose, развёртывание и проверку
доступности четырёх целей, PostgreSQL и трёх дашбордов. Сам раннер использует
локальную переменную PRZ6_LOCAL_STATE с путём к рабочей папке и файлу .env.
Необходимые переменные .env: APP_DB_PASSWORD, PG_EXPORTER_PASSWORD,
GRAFANA_PASSWORD и MM_WEBHOOK_URL. Учётные данные и URL вебхука хранятся локально.

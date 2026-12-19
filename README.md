# pnp-invest

Агент инвестиционного анализа платформы Lowcode (инструмент `invest_evm` для цепочек/чата). Образ: `docker.io/madnikulin50/pnp-invest:<tag>` (порт :8086).

## Отладка в IDE

Готовые конфигурации в репозитории: GoLand — `.run/invest.run.xml` (откройте каталог репозитория как проект, запустите «invest (debug)»), VSCode — `.vscode/launch.json` (F5, delve).

1. Скопируйте `.env.example` в `.env` (в git не попадает) и заполните: `AGENT_SHARED_SECRET`/`TOKEN` — из `.env` нужного стенда (`docker-conf/<стенд>/.env` монорепы), `LOWCODE_API` — origin платформы: GoLand `http://localhost:3333` или стенды test9 `:28083`, test11 `:28084`, test13 `:28088`, test14 `:28089`.
2. Запускайте под отладчиком — env подхватывается из `.env` (VSCode) или из конфигурации (GoLand).
3. Отладка с правкой SDK: временный `replace github.com/madnikulin50/pnp-agent-sdk => ../pnp-agent-sdk` в `go.mod` (не коммитить; CI проверяет отсутствие replace).

## Сборка и тесты

```bash
make test
make build-linux
make ddebug
```

## Локальный запуск

```bash
docker run --rm -p 8086:8086 \
  -e AGENT_SHARED_SECRET=<секрет стенда> \
  pnp-invest:dev --listen=:8086 --api=http://<платформа>
```

## Релиз

Пуш тега `vX.Y.Z` → GitHub Actions публикует образ в Docker Hub.

## Зависимости

`github.com/madnikulin50/pnp-agent-sdk` (теги), `github.com/madnikulin50/pnp-calc-evm` v1.0.0+ — см. [pnp-agent-sdk](../pnp-agent-sdk).

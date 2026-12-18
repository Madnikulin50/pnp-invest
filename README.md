# pnp-invest

Агент инвестиционного анализа платформы Lowcode (инструмент `invest_evm` для цепочек/чата). Образ: `docker.io/madnikulin50/pnp-invest:<tag>` (порт :8086).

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

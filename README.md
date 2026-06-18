# why-jvm-mcp (analysis-service)

O lado **Go** do split do [why-jvm](https://github.com/MarcosAAlbanoJunior/why-jvm):
recebe o `IncidentRecord` JSON que o lado Java extrai do JFR, persiste, serve as
tools MCP, roda o loop do agente (BYO-LLM) e despacha o laudo pros canais.

**Princípio:** o Go **nunca parseia JFR**. Só consome o JSON de agregados já
mastigado pelo Java. Por isso o binário é leve e sobrevive ao OOM do app.

O contrato entre os dois lados é o schema em [`schema/`](schema/) — uma cópia
vendorada do canônico, que vive no repositório [`why-jvm`](https://github.com/MarcosAAlbanoJunior/why-jvm).

## O que faz

- **Ingest** — `POST /v1/incidents` recebe o `IncidentRecord` JSON, autentica
  (bearer), valida (`schemaVersion`, campos-chave) e persiste **idempotente** por
  `incidentId`, respondendo `202`. Store em disco lossless (guarda os bytes crus).
- **Tools como leitores finos** do JSON — catálogo espelhando o `core` Java
  (`triage`, `get_exception_details`, `get_thread_activity`, `get_gc_activity`,
  `get_allocation_hotspots`, `get_lock_contention`, `get_endpoint_baseline`),
  devolvendo agregados em texto. Expostas via HTTP e chamadas pelo agente in-process.
- **Loop do agente** — function calling sobre o catálogo até convergir num `Laudo`
  estruturado, com teto de tool calls (anti-loop de token).
- **Providers BYO-LLM** (`internal/llm`) — clientes HTTP diretos (sem SDK) para
  **Claude** (`/v1/messages`) e **Gemini** (`generateContent`), selecionados por
  env. Default: `Stub` determinístico (sem key). A key vem do ambiente — o serviço
  nunca a guarda.
- **Hipóteses descartadas** no laudo — diagnóstico diferencial **determinístico**
  (calculado dos sinais, não do LLM): o que NÃO é a causa, cada item ancorado num
  número. Distingue JVM-wide vs thread do request.
- **Modo autônomo** — ao receber um incidente, um worker single-thread investiga
  sozinho (um por vez, respeitando custo/rate-limit do LLM) e despacha o laudo num
  `Sink`: `LogSink` (default) ou **Slack via webhook**.

| Método + rota | O que faz |
|---|---|
| `POST /v1/incidents` | Ingere um incidente (auth, idempotente) → `202`. No modo autônomo, dispara a investigação async. |
| `GET /v1/incidents/{id}` | JSON cru do incidente persistido. |
| `GET /v1/incidents/{id}/tools/{tool}` | Roda uma tool e devolve o agregado em texto. |
| `POST /v1/incidents/{id}/investigate` | Roda o loop do agente → `Laudo` JSON. |
| `GET /v1/tools` | Catálogo de tools (nome + descrição). |
| `GET /healthz` | Liveness/readiness. |

## Rodar

```bash
WHYJVM_INGEST_TOKEN=segredo WHYJVM_STORE_DIR=incidents-store \
  go run ./cmd/analysis-service
# noutro terminal:
curl -i -X POST http://localhost:8080/v1/incidents \
  -H "Authorization: Bearer segredo" \
  -H "Content-Type: application/json" \
  --data-binary @schema/fixtures/incident-slow-gc.json
```

## Configuração (env)

| Variável | Default | O que é |
|---|---|---|
| `WHYJVM_ADDR` | `:8080` | Endereço de escuta. |
| `WHYJVM_INGEST_TOKEN` | _(vazio)_ | Bearer exigido no ingest. **Vazio = sem auth (só dev).** |
| `WHYJVM_STORE_DIR` | `incidents-store` | Diretório do store em disco. |
| `WHYJVM_STORE_TTL` | `24h` | Idade máxima dos incidentes em disco; um janitor em segundo plano apaga os mais velhos. `0` = guarda pra sempre. |
| `WHYJVM_LLM_PROVIDER` | `stub` | Provider do agente: `stub` \| `claude` \| `gemini`. |
| `WHYJVM_LLM_MODEL` | _(default do provider)_ | Override do model (`claude-opus-4-8` / `gemini-2.5-flash`). |
| `ANTHROPIC_API_KEY` | _(vazio)_ | Key do Claude (BYOK), exigida se `WHYJVM_LLM_PROVIDER=claude`. |
| `GEMINI_API_KEY` | _(vazio)_ | Key do Gemini (BYOK), exigida se `WHYJVM_LLM_PROVIDER=gemini`. |
| `WHYJVM_AUTO_INVESTIGATE` | `true` | Modo autônomo: investiga ao receber o incidente. `false` = só `/investigate` manual. |
| `WHYJVM_SINK` | `log` | Canal do laudo: `log` \| `slack`. |
| `WHYJVM_SLACK_WEBHOOK_URL` | _(vazio)_ | URL do incoming webhook, exigida se `WHYJVM_SINK=slack`. |

## Layout

```
cmd/analysis-service/   # main: lê config, sobe o servidor
internal/incident/      # Record + nested (structs = schema)
internal/store/         # Store interface + FileStore (disco, idempotente)
internal/tools/         # catálogo de tools: leitores finos do JSON (texto)
internal/agent/         # loop de function calling + Provider (Stub) + Laudo
internal/llm/           # providers BYO-LLM: Claude + Gemini (HTTP) + FromEnv
internal/sink/          # destino do laudo: Sink + LogSink + Slack (webhook)
internal/api/           # ingest + leitura/tools + investigate + worker autônomo
internal/config/        # config por env
schema/                 # contrato (incident-record.v1.json) + fixtures
```

## Testes

```bash
go test ./...
```

Os testes carregam as **fixtures reais** de [`schema/fixtures`](schema/fixtures) e
validam o circuito (202, idempotência, 401 token errado, 400 schemaVersion/JSON
inválido) contra o mesmo contrato congelado que o lado Java produz.

> Só stdlib, sem dependências externas.

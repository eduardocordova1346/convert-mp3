# Convert MP3

Aplicacao full stack para criar lotes de conversao de links do YouTube em MP3.
O projeto usa uma API em Go, um worker assincrono, Redis para fila e status, e um frontend em Vue.

## O que o projeto faz

- recebe uma ou varias URLs do YouTube pelo frontend
- cria um lote de processamento na API
- envia os jobs para o Redis
- processa os downloads e conversoes no worker
- libera os arquivos MP3 para download ao final

## Stack

- Backend: Go 1.22
- Frontend: Vue 3 + Vite
- Fila e persistencia temporaria: Redis
- Infra local: Docker Compose
- Conversao: `yt-dlp` + `ffmpeg`

## Arquitetura

| Servico | Responsabilidade |
|---------|------------------|
| `frontend` | Interface para enviar URLs, acompanhar progresso e baixar os arquivos |
| `api` | Cria batches, expoe endpoints e serve os downloads |
| `worker` | Consome a fila e processa os jobs em background |
| `redis` | Guarda fila, status dos batches e status dos jobs |

Fluxo resumido:

1. O usuario envia URLs pelo frontend.
2. A API valida os links e cria os jobs.
3. Os jobs sao enviados para o Redis.
4. O worker consome a fila e executa a conversao.
5. A API disponibiliza o download dos arquivos gerados.

## Portas

| Servico | Porta | URL |
|---------|-------|-----|
| Frontend | `5173` | http://localhost:5173 |
| API | `8050` | http://localhost:8050 |
| Redis | `6379` | localhost:6379 |

## Como executar

### Opcao 1: script automatico

Na raiz do projeto, execute:

```bash
./.setup.sh
```

O script faz o seguinte:

- cria o `.env` a partir do `.env.example` se ele nao existir
- completa variaveis faltantes no `.env`
- exporta as variaveis de ambiente
- sobe todos os containers com `docker compose up --build -d`

Depois disso, acesse:

- Frontend: http://localhost:5173
- API: http://localhost:8050

### Opcao 2: manual com Docker Compose

```bash
cp .env.example .env
docker compose up --build -d
```

Para acompanhar os logs:

```bash
docker compose logs -f
```

Para parar tudo:

```bash
docker compose down
```

## Pre-requisitos

- Docker
- Docker Compose

Observacao: nao e necessario rodar `npm install`, `go run` ou subir Redis manualmente quando voce usa Docker, porque o `docker-compose.yml` ja prepara tudo.

## Variaveis de ambiente

O projeto usa um arquivo `.env` na raiz.
Se ele nao existir, o script `.setup.sh` cria automaticamente a partir do `.env.example`.

Principais variaveis:

| Variavel | Descricao | Exemplo |
|----------|-----------|---------|
| `API_PORT` | Porta da API | `8050` |
| `API_HOST` | Host da API | `0.0.0.0` |
| `WORKDIR` | Pasta compartilhada para arquivos gerados | `./workdir` |
| `WORKER_CONCURRENCY` | Quantidade de jobs paralelos no worker | `2` |
| `WORKER_POLL_INTERVAL` | Intervalo de polling do worker | `1s` |
| `CLEANUP_AGE` | Remove arquivos antigos do diretorio de trabalho | `24h` |
| `REDIS_ADDR` | Endereco do Redis | `redis:6379` |
| `BATCH_TTL` | Tempo de retencao dos batches no Redis | `48h` |
| `JOB_TTL` | Tempo de retencao dos jobs no Redis | `48h` |
| `VITE_API_BASE_URL` | URL da API usada pelo frontend | `http://localhost:8050` |

## Endpoints principais

| Metodo | Rota | Descricao |
|--------|------|-----------|
| `POST` | `/batches` | Cria um lote de URLs |
| `GET` | `/batches/:id` | Retorna o status do lote |
| `GET` | `/batches/:id/jobs` | Lista os jobs do lote |
| `GET` | `/batches/:id/zip` | Baixa um ZIP do lote |
| `GET` | `/jobs/:id/download` | Baixa o arquivo MP3 de um job |
| `GET` | `/health` | Health check |

### Exemplo de criacao de lote

```bash
curl -s -X POST http://localhost:8050/batches \
  -H "Content-Type: application/json" \
  -d '{"urls":["https://www.youtube.com/watch?v=dQw4w9WgXcQ"]}'
```

### Consultar status do lote

```bash
curl -s http://localhost:8050/batches/<BATCH_ID>
```

### Listar jobs do lote

```bash
curl -s http://localhost:8050/batches/<BATCH_ID>/jobs
```

### Baixar um arquivo convertido

```bash
curl -s -O -J "http://localhost:8050/jobs/<JOB_ID>/download"
```

## Status dos batches

Os estados possiveis do lote sao:

- `pending`: todos os jobs ainda estao pendentes
- `processing`: pelo menos um job esta em processamento
- `done`: todos os jobs terminaram com sucesso
- `partial_failed`: parte dos jobs falhou e parte concluiu
- `failed`: todos os jobs falharam

## Estrutura do projeto

```text
convert-mp3/
├── backend/
│   ├── cmd/
│   │   ├── api/
│   │   └── worker/
│   ├── internal/
│   │   ├── config/
│   │   ├── http/
│   │   ├── model/
│   │   ├── queue/
│   │   ├── service/
│   │   ├── storage/
│   │   └── worker/
│   └── Dockerfile
├── frontend/
│   ├── src/
│   └── Dockerfile
├── .env.example
├── .setup.sh
├── docker-compose.yml
└── README.md
```

## Observacoes importantes

- o frontend roda em modo de desenvolvimento via Vite dentro do container
- a API e o worker compartilham o mesmo `workdir`
- o Redis e usado apenas como fila e armazenamento temporario de status
- nao existe banco de dados neste MVP
- a limpeza de arquivos antigos e feita pelo worker automaticamente

## Comandos uteis

```bash
# subir o projeto
./.setup.sh

# ou manualmente
docker compose up --build -d

# ver logs
docker compose logs -f

# parar containers
docker compose down

# rebuild completo
docker compose up --build -d
```

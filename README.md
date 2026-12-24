# registro-mails

Search a directory of raw email files without opening them one by one.

`registro-mails` walks a mail tree, parses each message into a JSON document, indexes those documents in [ZincSearch](https://zincsearch-docs.zinc.dev/), and serves match queries through a small Go API and a Vue UI. The indexer and the UI were built against a per-file mail layout like the Enron corpus (`From`, `To`, `Subject`, `X-Folder`, and a body stored in `Message`).

## Architecture

```
  mail directory                 Docker                      localhost
 ┌─────────────────┐      ┌──────────────────┐      ┌─────────────────────┐
 │ one file per    │      │ ZincSearch       │      │ Vue 3 UI :3000      │
 │ message         │      │ :4080            │      │ search + pager      │
 └────────┬────────┘      │ volume ./data    │      └──────────┬──────────┘
          │               └────────▲─────────┘                 │
          │                        │                           │ GET /api/getZincSearch
          ▼                        │ POST /api/{index}/_doc    ▼
 ┌─────────────────┐               │                ┌─────────────────────┐
 │ index-bd        │───────────────┘                │ chi-router :8081    │
 │ Go CLI indexer  │  basic auth from env           │ chi + CORS proxy    │
 │ 4 upload workers│                                └──────────┬──────────┘
 └─────────────────┘                                           │
                                                               │ POST /api/{index}/_search
                                                               ▼
                                                      ZincSearch match query
```

| Path | Role |
| --- | --- |
| `index-bd/` | CLI that lists every file under `-i`, splits the list into four shards, and uploads parsed documents |
| `docker-compose.yaml` | ZincSearch container, port `4080`, data in `./data` |
| `chi-router/` | REST API that forwards search requests to ZincSearch and returns the hit list |
| `frontend-mails/` | Vue 3 + Bootstrap browser for subject/from/to and the selected message body |

The browser never talks to ZincSearch. Credentials stay on the indexer and the API, loaded from the environment.

## What the code actually does

**Indexer (`index-bd`).** `MakeFiles` walks the input directory and writes every file path to `files.txt`. That list is split into four contiguous shards (`files1.txt` … `files4.txt`) so every path is assigned to exactly one worker. Four goroutines then read those shards. For each path, `UploadFile` scans the file line by line, copies known headers into a map, and treats the remainder as `Message`. The document is `POST`ed to `{ZINC_URL}/api/{index}/_doc`. This is one request per message; the old bulk/NDJSON path is no longer used.

Headers extracted by the parser:

`Message-ID`, `Date`, `From`, `To`, `Subject`, `Mime-Version`, `Content-Type`, `Content-Transfer-Encoding`, `X-From`, `X-To`, `X-cc`, `X-bcc`, `X-Folder`, `X-Origin`, `X-FileName`, plus `Message`.

**Search API (`chi-router`).** chi router, CORS open to the Vue origin, two routes:

| Method | Path | Behavior |
| --- | --- | --- |
| `GET` | `/` | Plain-text health check (`API funcionando!`) |
| `GET` | `/api/getZincSearch?term=&from=&to=` | ZincSearch `match` query; JSON array of hits |

`from` is the ZincSearch offset. `to` is `max_results`. The handler builds the query with `encoding/json` and authenticates to ZincSearch with HTTP basic auth. ZincSearch 0.4 answers HTTP 500 with an empty body when `from` is past the last hit; the API turns that into `[]` so paging past the end is a no-op rather than a gateway error.

**UI (`frontend-mails`).** On load the table requests `term=manipulated&from=0&to=20`. Submitting the search box resets to that first page. **Anterior** / **Siguiente** move the offset by 20 and keep a page size of 20. Clicking a row shows `_source.Message`. The dev server listens on port 3000 and calls `http://localhost:8081`.

## Prerequisites

- Go 1.18 or newer
- Docker Engine with Compose
- Node.js and npm (Vue CLI 5)
- A directory of email files, one message per file

## Local setup

From the repository root:

```bash
cp .env.example .env
```

Edit `.env` and set `ZINC_PASSWORD`. ZincSearch requires `ZINC_USER` and `ZINC_PASSWORD` on the first start of a data volume. The Go indexer and API read the same file (working directory or parent) and refuse to start if `ZINC_PASSWORD` is empty.

Start ZincSearch. The container writes as a non-root user, so the bind-mounted data directory must be writable:

```bash
mkdir -p data
chmod a+rwx data
docker compose up -d
```

Confirm it answers on [http://localhost:4080](http://localhost:4080). Data is stored in `./data`.

Index a mail directory. Use the same index name you set in `ZINC_INDEX` (default `emails3`):

```bash
cd index-bd
go run . -i /path/to/mail/dir -d emails3
```

The CLI writes `files.txt` and `files1.txt` … `files4.txt` in the current directory (gitignored).

Start the API:

```bash
cd chi-router
go run .
```

It listens on `PORT` (default `8081`).

Start the UI:

```bash
cd frontend-mails
npm install
npm run serve
```

Open [http://localhost:3000](http://localhost:3000).

## Example usage

Health check:

```bash
curl -s http://localhost:8081/
```

Search, first 20 hits:

```bash
curl -s "http://localhost:8081/api/getZincSearch?term=meeting&from=0&to=20"
```

Each element is a ZincSearch hit. The indexed fields live under `_source` (`Subject`, `From`, `To`, `Message`, and the other parsed headers).

## Configuration

| Variable | Used by | Default | Notes |
| --- | --- | --- | --- |
| `ZINC_PASSWORD` | Compose, indexer, API | none | Required |
| `ZINC_USER` | Compose, indexer, API | `admin` | First admin user |
| `ZINC_URL` | Indexer, API | `http://localhost:4080` | ZincSearch base URL |
| `ZINC_PORT` | Compose | `4080` | Host port mapping |
| `ZINC_INDEX` | API | `emails3` | Must match the indexer `-d` value |
| `ZINC_SEARCH_START` | API | `1970-01-01T00:00:00Z` | ZincSearch `@timestamp` lower bound |
| `ZINC_SEARCH_END` | API | `2099-12-31T23:59:59Z` | ZincSearch `@timestamp` upper bound |
| `PORT` | API | `8081` | HTTP listen port |

Copy `.env.example` rather than committing `.env`. `.env` is gitignored.

## Repository layout

```
.
├── chi-router/          # Go search API
├── frontend-mails/      # Vue 3 UI
├── index-bd/            # Go indexer
├── docker-compose.yaml  # ZincSearch
├── .env.example
└── README.md
```

`index-bd/img/` holds terminal captures from earlier indexing runs. They document the original experiments; they are not part of the runtime.

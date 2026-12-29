# Spesr

Spesr collects expenses and their receipts. Take a photo of a receipt or drop a PDF, and Spesr reads the date, amount, currency, expense type and description from it, so you only check the form and add the customer.

- **Receipts first:** Claude or any AI provider with an OpenAI-compatible API reads the receipt. Without one, you fill in the form yourself.
- **Foreign currencies:** Amounts are converted to CHF with the daily rates of the Swiss customs office, and you can change the result.
- **Export:** A ZIP with an Excel list and a PDF of every receipt, for a period and, with the finance role, for everybody.
- **Sign-in with Microsoft Entra ID:** People see their own expenses, and the finance role sees everybody's.

## Try it

This builds Spesr and runs it on <http://localhost:8090>, with a mock in place of Entra ID, the AI provider and the exchange rates:

```sh
docker compose up --build
```

## Run it

The image is `ghcr.io/natrontech/spesr`. It listens on port 8090, answers health checks on `/health` and keeps its SQLite database and the receipts in `/data`, so mount a volume there and run a single instance.

| Variable | Default | Description |
|---|---|---|
| `ENTRA_TENANT_ID` | | Directory (tenant) ID, as a GUID |
| `ENTRA_CLIENT_ID` | | Application (client) ID |
| `AI_PROVIDER` | | `anthropic`, `openai` for an OpenAI-compatible API, or empty to turn off reading receipts |
| `AI_API_KEY` | | API key of the provider |
| `AI_BASE_URL` | Claude API | Root of the provider's API, required for `openai` |
| `AI_MODEL` | `claude-opus-5-6` | Model, required for `openai`, where it has to support pictures and JSON schemas |
| `DATA_DIR` | `/data` | Folder of the database and the receipts |
| `PORT` | `8090` | Port of the server |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `LOG_JSON` | `false` | Writes the logs as JSON |

Add `_FILE` to a name to read the value from a file, such as `AI_API_KEY_FILE=/run/secrets/ai-key`.

### Kubernetes

The settings go under `config` in the [values](charts/spesr/values.yaml) of the Helm chart, and `AI_API_KEY` into a Secret set in `existingSecret`:

```sh
helm install spesr oci://ghcr.io/natrontech/charts/spesr --values values.yaml
```

### App registration in Entra ID

1. Register a **single-page application** with the redirect URI `https://<your host>/auth/callback`.
2. Set `requestedAccessTokenVersion` to `2` in the manifest.
3. Expose an API with the Application ID URI `api://<client ID>` and the scope `access_as_user`.
4. Add the app role `Spesr.Finance` for users and assign it to the people who export everybody's expenses and manage the expense types.
5. Set **Assignment required** to **Yes** in the properties of the enterprise application, and assign the people or groups who use Spesr. Otherwise everyone in the tenant can sign in, including guests.
6. Grant admin consent for the delegated Microsoft Graph permission `ProfilePhoto.Read.All`, which Spesr shows the profile pictures with. Without it, people see their initials.

## Development

You need Go, Node.js 24 and pnpm, and Poppler to read PDFs with AI. This starts the mock, the backend and the frontend on <http://localhost:5190>:

```sh
pnpm install
pnpm dev
```

| Folder | Content |
|---|---|
| `backend/` | API in Go, with SQLite, and the server for the built frontend |
| `frontend/` | SvelteKit app |
| `dev/` | Mock of Entra ID, the AI providers and the exchange rates |
| `tests/` | Browser tests with Playwright |

- `cd backend && go test ./...` runs the backend tests, and `./scripts/sqlc.sh` regenerates the database code after a changed query.
- `pnpm check`, `pnpm lint` and `pnpm test` check the frontend. `pnpm --filter spesr-frontend api` regenerates the API types after a change to the API.
- `pnpm test:e2e` builds the frontend and runs the browser tests against it.

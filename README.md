# Spesr

Spesr collects expenses and their receipts. Take a photo of a receipt or drop a PDF, and Spesr reads the date, amount, currency, expense type and description from it, so you only check the form and add the customer.

- **Receipts first:** Claude or any AI provider with an OpenAI-compatible API reads the receipt. Without one, you fill in the form yourself.
- **Foreign currencies:** Amounts are converted to CHF with the daily rates of the Swiss customs office, and you can change the result.
- **Customers from bexio:** Customers can be synced from bexio every 24 hours, next to those people add in Spesr.
- **Export:** A ZIP with an Excel list and a PDF of every receipt, for a period and, with the finance role, for everybody.
- **Sign-in with Microsoft Entra ID:** People see their own expenses, and the finance role sees everybody's.

## Try it

This builds Spesr and runs it on <http://localhost:8090>, with a mock in place of Entra ID, the AI provider, bexio and the exchange rates:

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
| `BEXIO_CLIENT_ID` | | Client ID of the app in bexio, or empty to turn off [syncing customers](#customers-from-bexio) |
| `BEXIO_CLIENT_SECRET` | | Client secret of the app in bexio |
| `BEXIO_CONTACT_GROUP_ID` | | ID of the contact group in bexio whose contacts are the customers |
| `DATA_DIR` | `/data` | Folder of the database and the receipts |
| `PORT` | `8090` | Port of the server |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `LOG_JSON` | `false` | Writes the logs as JSON |

Add `_FILE` to a name to read the value from a file, such as `AI_API_KEY_FILE=/run/secrets/ai-key`.

### Customers from bexio

1. Create an app on <https://developer.bexio.com> with the redirect URL `https://<your host>/auth/bexio`, and set its client ID and secret.
2. Set `BEXIO_CONTACT_GROUP_ID` to the contact group of your customers. This lists the groups with their IDs, using a personal access token from the same site that you can delete afterwards:

   ```sh
   curl -H "Accept: application/json" -H "Authorization: Bearer <token>" https://api.bexio.com/2.0/contact_group
   ```

3. Let someone with the finance role open **Settings** > **Customers** and connect bexio, with a bexio account that can see the contacts.

Spesr then syncs the customers on every start and every 24 hours, and only reads contacts. They are labelled in the settings and can only be renamed in bexio, while people can still add other customers in Spesr. A customer somebody added is taken over once a contact has the same name, and one whose contact leaves the group stays without the label. Finance can delete customers without the label, and moves their expenses to another customer.

### Kubernetes

The settings go under `config` in the [values](charts/spesr/values.yaml) of the Helm chart, and `AI_API_KEY` and `BEXIO_CLIENT_SECRET` into a Secret set in `existingSecret`:

```sh
helm install spesr oci://ghcr.io/natrontech/charts/spesr --values values.yaml
```

### App registration in Entra ID

1. Register a **single-page application** with the redirect URI `https://<your host>/auth/callback`.
2. Set `requestedAccessTokenVersion` to `2` in the manifest.
3. Expose an API with the Application ID URI `api://<client ID>` and the scope `access_as_user`.
4. Add the app role `Spesr.Finance` for users and assign it to the people who export everybody's expenses, manage the expense types, delete customers and connect bexio.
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
| `dev/` | Mock of Entra ID, the AI providers, bexio and the exchange rates |
| `tests/` | Browser tests with Playwright |

- `cd backend && go test ./...` runs the backend tests, and `./scripts/sqlc.sh` regenerates the database code after a changed query.
- `pnpm check`, `pnpm lint` and `pnpm test` check the frontend. `pnpm --filter spesr-frontend api` regenerates the API types after a change to the API.
- `pnpm test:e2e` builds the frontend and runs the browser tests against it.

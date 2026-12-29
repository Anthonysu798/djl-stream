# DJL Stream AI Agent Instructions

This is the single source of truth for agent instructions in this repository. `CLAUDE.md` and `.github/copilot-instructions.md` point here.

DJL Stream is a self-hosted live streaming platform: a Go backend plus a React/Next.js frontend. People sign up, every account has one channel, and many channels are live at once. The server's own stream, which is set up in the admin, is the channel `main` with the empty string as its id. One frontend project builds the site and the admin at `/admin`, and the Go binary serves both. The backend exposes internal APIs for those apps plus a documented public API that third-party clients depend on. That public API is about `main` and stays as it is.

The design is in `docs/superpowers/specs/2026-12-24-multi-user-platform-design.md`.

## Quick Reference

| Task                    | Command                             |
| ----------------------- | ----------------------------------- |
| Build backend           | `go build -o djl-stream .`          |
| Run backend             | `go run main.go`                    |
| Run frontend dev server | `cd web && npm run dev`             |
| Run Go tests            | `go test ./...`                     |
| Run JS tests            | `cd web && npm test`                |
| Lint Go                 | `make lint`                         |
| Format Go               | `make fmt`                          |
| Lint JS/CSS             | `cd web && npm run lint`            |
| Format JS/CSS           | `cd web && npm run format`          |
| Typecheck frontend      | `cd web && npm run typecheck`       |
| Full web CI check       | `cd web && npm run check`           |
| Build Storybook         | `cd web && npm run build-storybook` |
| Generate API code       | `make api-generate`                 |
| Generate DB code        | `make sqlc`                         |
| Install dev tools       | `make install-tools`                |
| Install git hooks       | `make install-hooks`                |
| Start test stream       | `./test/ocTestStream.sh`            |

## Working Agreements

- Commit messages follow Conventional Commits (`type(scope): summary`). The `commit-msg` hook rejects anything else. Allowed types: `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `style`, `test`.
- No emoji in code, comments, or commit messages.
- Run `make install-hooks` once and lefthook covers the pre-commit gate: gofumpt, golangci-lint, eslint, prettier, stylelint, knip, and the Go and JS tests. Without hooks, run `make fmt`, `make lint`, and `cd web && npm run lint && npm run format` by hand before committing.
- `develop` is the development branch; automated commits for localization keys, API docs and licenses land there, so rebase before pushing. Releases are tags on `develop` (see `docs/Release.md`).

## Development Flow

- **Backend**: `go build -o djl-stream .`, `go test ./...`, `make lint`.
- **Frontend**: `cd web && npm run typecheck` for fast feedback. `npm run check` is the full CI-equivalent gate (lint, format, typecheck, knip, tests, build).
- **Never** copy frontend build output into `static/web/` and never commit that directory. It is generated during release builds; local development uses the dev server.
- **UI work**: components stay standalone and reusable with a story beside them, and `npm run build-storybook` must keep passing. Pattern guide: `web/components/_COMPONENT_HOW_TO.md`.
- **APIs**: edit `openapi.yaml` first, then run `make api-generate` (wraps `build/gen-api.sh`, which needs `npm install -g @redocly/cli`). It regenerates `webserver/handlers/generated/`; never hand-edit generated files, implement the stubs in `webserver/handlers/`.
- **Database**: schema changes are new numbered goose migrations in `persistence/migrations/`, and a migration that has shipped is never edited. Queries live in `db/*.sql`, one file per area (`accounts`, `channels`, `broadcasts`, `levels`, `chat`, `safety`, `announcements`, `copyright`, `cleanup`, and `query.sql` for the rest); run `make sqlc` after changing either, and don't hand-write SQL in Go. Adding a migration also means updating the pinned assertions in `persistence/migrations/migrations_test.go`. Walkthrough: `db/README.md`.
- **Tests**: Go tests beside the code, JS unit tests via `npm test`, API integration tests in `test/automated/api/`, browser flows in `test/automated/browser/`. Other suites live under `test/automated/` (`activitypub/`, `auth/`, `hls/`, `plugins/`, `upgrades/`).

## Testing the Web Frontend

Run the backend and the frontend dev server together: `go run main.go -adminpassword abc123 -streamkey abc123` in the repo root, `cd web && npm run dev`, then use `http://localhost:3000`.

Do not test against `http://localhost:8080`. That serves the web bundle embedded in the binary at compile time, not your working tree, so changes appear to have no effect.

`./test/ocTestStream.sh` starts a real stream against the local server when live-stream state is needed. The admin UI is at `/admin`. Scripts can use HTTP Basic Auth as `admin` / `abc123` instead of signing in.

A server without an SMTP server in its settings asks nobody to confirm an email address, so new accounts can chat and stream at once. One address can create 5 accounts an hour; `DJL_STREAM_SIGNUPS_PER_HOUR` raises that for tests. To stream on a channel, sign up, copy the key from the dashboard and send video to `rtmp://localhost:1935/live`.

A server with a new data directory makes up its own admin password and stream key and prints them once. The two options above replace them with the ones that the web dev server, `ocTestStream.sh` and the suites in `test/automated/` use, except `test/automated/api/`, which changes the password through the API. That takes at least 8 characters, while `-adminpassword` takes any.

## Repository Structure

- Root of the repo: Go source for the backend.
- `web/`: the React frontend (viewer page, admin, embeds).
- `static/web/`: generated web bundle. Never edit or commit it.
- `test/automated/`: integration, browser, and protocol test suites.
- `build/`: build and code generation scripts.
- `deploy/`: Docker Compose setup of a public site (server, Caddy, backups). `docs/deploy.md` goes through it.
- `docs/`: internal design and reference docs (`guide.md`, `deploy.md`, `Release.md`, `SECURITY.md`, `product-definition.md`, `superpowers/specs/`).

### Backend Structure

- `main.go`: entry point and composition root. Initializes logging, database, config, core services, and metrics, then constructs every migrated service from `services/` and injects them into the HTTP router and other consumers. See "Service migration pattern" below.
- `webserver/router/`: Chi (v5) HTTP router with HTTP/2 support. Routes under `/api/`, `/api/admin/`, federation endpoints, `/hls/`, and `/ws`.
- `webserver/handlers/`: request handlers for web, admin, static files, HLS, moderation, auth. `pageMetadata.go` and `platformPages.go` answer the addresses of channels and categories, give bots pages they can read, and make the sitemap.
- `webserver/handlers/platform/`: the API of accounts, channels, creators and the operator (tag Platform in the spec). `platformRoutes.go` binds the routes and checks that a change comes from this site.
- `webserver/handlers/generated/`: auto-generated API types and Chi server stubs from the OpenAPI spec. Do not hand-edit.
- `webserver/router/middleware/`: authentication (`RequireAdminAuth()` for admin endpoints, via the session cookie the sign-in page sets or HTTP Basic Auth) and ActivityPub content negotiation.
- `persistence/`: repository implementations (accounts, channels, broadcasts, levels, safety, announcements, copyright, config, user, chat message, webhook, auth, federated servers, notifications) plus goose migrations. All database access goes through these.
- `db/`: sqlc-generated type-safe database code. Queries in `db/*.sql`; the schema comes from the migrations, there is no `schema.sql`. Run `make sqlc` after changes.
- `services/`: constructor-injected services (stream, chat, transcoder, storage, rtmp, activitypub, plugins, webhooks, notifications, geoip, cache, datastore, dispatcher).
  - `accounts` (sign-up, sessions, codes, profile), `botguard` (proof of work), `mailer` (SMTP), `media` (uploaded pictures), `announcements` (emails to everybody)
  - `channels` (settings, follows, directory, moderators, bans, reports), `broadcasts` (one `stream.Service` per live channel, viewers), `levels` (XP, streaks)
  - `safety` (who can't sign up or go live, what the operator did, emails about urgent reports). Records of accounts, which outlive them, are made in `persistence/accountrepository/records.go` within the same transaction as a suspension or deletion
  - `cleanup` (once a day deletes guests and unconfirmed accounts that nobody uses, a few rows in each transaction). It measures the time of people with `persistence/siteclockrepository`, which only counts while the server is on, and never with the time of day. A new table or folder that only grows needs a rule there or in the service that fills it
  - `copyright` (notices of claimed infringement: the form, forwarding to the owner of the channel, how long they stay)
  - They meet through the interfaces in `models/platform.go`. The chat has a room per channel.
- `models/reservedHandles.go`: names nobody can sign up with, because a channel lives at `/<username>`. A new top-level page or route has to be in it, and a test checks that.
- `services/activitypub/`: federation (controllers, inbox/outbox, HTTP signatures, WebFinger, NodeInfo, delivery queue).
- `pluginhost/`: plugin host surface (auth gates, the password gate of a private stream, which closes only `main`, chat bots, plugin events, per-plugin SQLite storage in `sqlite.go`) on top of `services/plugins/`.
- `models/`: shared data models. `config/`: defaults and constants. `auth/`: IndieAuth and Fediverse chat auth, and the first admin password and stream key. `yp/`: directory registration. `utils/`, `logging/`, `metrics/`, `notifications/`: supporting packages.
- `tools/`: separate `go.mod` for dev tool pins, installed to `./bin/`.

### Service migration pattern

DJL Stream is being moved off package-level singletons toward constructor-injected services. New code and migrated services follow these rules:

1. **A migrated service lives in `services/<domain>/`** and exposes `New(Deps) *Service`. Services with a lifecycle also expose `Start(ctx) error` / `Stop(ctx) error`. The package has no package-level state and no `Get()` (or equivalent) accessor.

2. **`main.go` is the composition root.** It's the only place that calls `services/*.New(...)`. Other code receives services via constructor injection. New deps appear in a `Deps` struct on each service or consumer.

3. **Existing `<pkg>.Get()` accessors (in `persistence/`) are deprecated** and exist only until their callers migrate. New code never calls `Get()`. PRs may reduce `Get()` callers; PRs must not add them.

When a service publishes events to multiple listeners, model the listeners as injected interfaces (`type StreamLifecycleListener interface { ... }`) and iterate them in the publisher. Don't introduce a generic event bus; explicit calls make stack traces, grep, and tests work the way the rest of the codebase expects.

`services/cache/` is the reference shape for a service, and the `*Handlers` struct in `webserver/handlers/handlers.go` is the reference pattern for consumers of injected services.

### Frontend Structure

- `web/pages/`: Next.js pages router with static export: the site (`index`, `browse`, `category`, `channel`, `search`, `following`, sign-in pages, `settings/`, `dashboard/`, `level`, `help/`, `legal/`), `admin/` and `embed/`. `/<username>` is served from `channel` and `/category/<slug>` from `category`; link to them with `components/platform/links.tsx`.
- `web/components/platform/`: everything of the site. `Shell/` is the frame, `info/` has the help, the legal documents and `PageHead`, which every page of the site needs for its title.
- `web/components/`: React components by domain (`admin/`, `chat/`, `common/`, `layouts/`, `modals/`, `ui/`, `video/`, `action-buttons/`, `theme/`).
- `web/components/stores/`: jotai state and the client config/status stores.
- `web/components/theme/`: Ant Design token theming (`AntdProvider.tsx`).
- `web/interfaces/`: TypeScript interfaces.
- `web/i18n/`: localization files, a folder per language. `languages.ts` lists the languages and which are written from right to left. `utils/i18n.ts` loads them: English is part of the page, the others are fetched. Languages with `ownTime` have words for times in `time.json`, which `npm run i18n:time-words` writes, because some browsers have none. The texts of the site are under `Platform.<Area>` in each `translation.json`, with their keys in `types/platform/<area>.ts`.
- `web/style-definitions/`: design token definitions.

### Key Technical Details

- **Go version**: see `go.mod` (currently 1.26).
- **Database**: SQLite, single file, no external DB server.
- **Frontend**: Next.js 16 (pages router, static export), React 18, TypeScript.
- **UI library**: Ant Design v6. Tokens are themed in `web/components/theme/AntdProvider.tsx` and component CSS is pre-extracted to `web/styles/antd.css` via `npm run antd:extract`.
- **State management**: jotai.
- **Styling**: SCSS with component-scoped files. Logical properties only, because the site mirrors for right-to-left languages.
- **API spec**: OpenAPI 3.1 in `openapi.yaml`.
- **Go linting**: golangci-lint with cyclop (max complexity 15), dupl (threshold 200), gosec, gocritic, forbidigo (no `fmt.Print*`, `print`, `println`, or `panic`), and others. Full config in `.golangci.yml`.
- **JS linting**: ESLint with airbnb config, Prettier, Stylelint, and knip for unused code detection.
- **CI**: GitHub Actions for Go tests, JS lint/test, browser tests, Storybook builds, Chromatic visual regression, CodeQL.
- **Makefile**: common tasks for building, testing, linting, code generation, and installing dev tools and hooks. `make help` lists them.

## Guidelines

1. All user-facing UI strings must be localizable. On the site and for new strings, use `useTranslation` from `web/utils/useTranslation.ts` with a key from `web/types/localization.ts` or `web/types/platform/`. It returns plain text; the `Translation` component is for texts with markup. Don't build a sentence from parts, and give counts a second key that ends in `_one`. Test with `?lang=de`, and with `?lang=ar` for a mirrored page. The legal documents are the exception: they are in English in `web/components/platform/info/legal/` and in French in `fr/` below it. Change both together, with the same meaning, sections and date. A test compares the sections and dates. Emails to people are in French and English, in `texts.go` of the service that sends them; `services/mailer/language.go` says who gets which. Emails to the operator are in English.
2. The JSON files in `web/i18n/` are tab-indented and outside prettier's config. Add keys with a tab-preserving edit; running prettier on them rewrites the entire file.
3. UI components use Ant Design v6. When you use an antd component that isn't already in the build, add it to the manifest in `web/build-scripts/extract-antd-styles.js` and run `npm run antd:extract`.
4. All database access goes through the `persistence/` repositories.
5. Substantial Federation or ActivityPub changes must be reflected in `FEDERATION.md`, which documents only the peer-visible protocol contract, not internal implementation.
6. When you change which personal data is stored, for how long, or what the browser keeps, change the privacy policy and the cookie page in `web/components/platform/info/legal/` with it. The help in `web/components/platform/info/articles.ts` has to stay true as well.
7. Public API changes (config, status, HLS, directory, auth, payload shapes) affect downstream native clients. Call that out in the PR.

## Pull Requests

- UI changes: include before and after screenshots, plus the Storybook link from the PR's Chromatic job if it ran (it is skipped until the repository has a Chromatic token).
- API changes: include before and after example responses.
- Backend changes: include before and after log output demonstrating the change.
- Take screenshots from Storybook for standalone components (hide unrelated controls), or from the dev server at `http://localhost:3000` for anything that isn't in Storybook, which is most of the admin. Embed them inline in the PR, not as attachments.
- Keep screenshot scripts and images in `/tmp`. Never commit them.

## References

- User guide: `docs/guide.md`
- Component library: `cd web && npm run storybook`; design system: `DESIGN.md`
- Frontend component guide: `web/components/_COMPONENT_HOW_TO.md`
- Contributor guide: `CONTRIBUTING.md`
- Public API: `openapi.yaml`
- Federation protocol: `FEDERATION.md`
- Database workflow: `db/README.md`

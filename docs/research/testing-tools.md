# Инструменты API-тестов, браузерного сценария и проверки «тест падает»

Исследование к тикету #14 (карта #8). Обсуждается в #15 «Границы тестирования».
Дата среза: 2026-12-18. Версии взяты из npm registry (`npm view`), GitHub Releases
(`gh api repos/<repo>/releases/latest`) и `mise ls-remote`.

Отправная точка в репозитории:

- `server/internal/app/app_test.go` уже поднимает gRPC-сервер и REST-gateway в процессе
  (`net.Listen("127.0.0.1:0")` + `httptest.NewServer(app.NewGateway(...))`) и бьёт по REST
  обычным `net/http`. Это уже API-тест через настоящий gateway, но без отдельного процесса.
- `scripts/smoke.sh` собирает бинарник, запускает его, ждёт `/api/health` и проверяет
  `/api/meeting-types` через `curl` — то есть внешний прогон против запущенного сервиса уже есть.
- Контракт: `api/generated/openapi.yaml` (OpenAPI **3.0.0**, пути с префиксом `/api`,
  `servers: http://localhost:8080`). SDK: `@hey-api/openapi-ts` 0.99.0 с `baseUrl: false`.
- Фронт: Vite проксирует `/api` на `http://localhost:8080` (`web/vite.config.ts`).
- Dockerfile в репозитории пока нет (Docker решён в #8, но ещё не сделан).
- CI: `.github/workflows/ci.yml` → `jdx/mise-action` → `mise run check` и `mise run smoke`.

## Сводная таблица версий

| Инструмент | Версия | Дата релиза | Установка | Источник |
|---|---|---|---|---|
| Playwright (`@playwright/test`) | 1.66.1 | 2026-12-18 | `web/package.json` devDependency | npm, [releases](https://github.com/microsoft/playwright/releases) |
| Cypress | 16.6.0 | 2026-12-15 | `package.json` | npm, [releases](https://github.com/cypress-io/cypress/releases) |
| Hurl | 8.1.0 | 2026-10-28 | `mise.toml`: `hurl = "8.1.0"` (реестр mise → `aqua:Orange-OpenSource/hurl`) | [releases](https://github.com/Orange-OpenSource/hurl/releases) |
| Schemathesis | 4.36.3 | 2026-12-17 | `mise.toml`: `"pipx:schemathesis" = "4.36.3"` (нужен Python/uv) | [releases](https://github.com/schemathesis/schemathesis/releases) |
| kin-openapi (Go) | v0.154.0 | 2026-12-08 | `go.mod` (`go get github.com/getkin/kin-openapi`) | [releases](https://github.com/getkin/kin-openapi/releases) |
| pb33f/libopenapi-validator (Go) | v0.17.0 | 2026-12-14 | `go.mod` | [releases](https://github.com/pb33f/libopenapi-validator/releases) |
| Gremlins (мутационное тестирование Go) | v0.9.2 | 2026-12-17 | `mise.toml`: `"github:go-gremlins/gremlins" = "0.9.2"` или `"go:github.com/go-gremlins/gremlins/cmd/gremlins" = "0.9.2"` | [releases](https://github.com/go-gremlins/gremlins/releases), [gremlins.dev](https://gremlins.dev) |
| avito-tech/go-mutesting | v2.3.1 | 2025-12-26 | `"go:github.com/avito-tech/go-mutesting/cmd/go-mutesting"` | [repo](https://github.com/avito-tech/go-mutesting) |
| zimmski/go-mutesting | v1.2 | 2021-06-10 | — (заброшен) | [repo](https://github.com/zimmski/go-mutesting) |
| k6 | v2.4.0 | 2026-11-12 | `mise.toml`: `k6` (aqua) | [releases](https://github.com/grafana/k6/releases) |

Ни `gremlins`, ни `schemathesis`, ни `go-mutesting` нет в реестре mise (`mise registry <tool>` →
«tool not found»), поэтому для них нужен явный бэкенд (`github:`, `go:`, `pipx:`). Оба варианта
для Gremlins проверены: `mise ls-remote github:go-gremlins/gremlins` и
`mise ls-remote pipx:schemathesis` возвращают актуальные версии.

## 1. API-тесты против запущенного сервиса

### Варианты

**A. Go-тесты через gateway в процессе (как сейчас в `app_test.go`).**
Тот же стек, что и сервер; `go test ./...` уже в `mise run check:server`; доступ к
внутренностям (можно подложить свой набор Типов встреч, часы, «сейчас»). Минус: это не
«запущенный сервис» как отдельный процесс — бинарник, `main.go`, переменные окружения и
порты не проверяются. Плюс: только эти тесты видит мутационное тестирование Go (раздел 4).

**B. Hurl — внешний прогон по HTTP из текстовых файлов.**
Один бинарник (Rust, libcurl), ставится через mise из реестра. Файлы `.hurl` читаются как
сценарий запросов, есть asserts по статусу/JSONPath, captures между запросами, `--test`,
`--variable`, `--report-junit`, ретраи на уровне запроса (`retry`, `retry-interval` в секции
`[Options]`) — источник: [docs/manual.md](https://github.com/Orange-OpenSource/hurl/blob/master/docs/manual.md),
[docs/request.md](https://github.com/Orange-OpenSource/hurl/blob/master/docs/request.md).
Естественное развитие `scripts/smoke.sh` (там сейчас `curl` + `case`). Минус: схему
OpenAPI Hurl сам не проверяет — только то, что написали в asserts.

```hurl
# tests/api/booking.hurl
GET {{base}}/api/health
[Options]
retry: 20
retry-interval: 250ms
HTTP 200
[Asserts]
jsonpath "$.status" == "ok"

POST {{base}}/api/bookings
{ "meetingTypeSlug": "intro", "start": "2027-01-11T10:00:00+03:00", "guest": {"name": "Гость"} }
HTTP 201
[Captures]
booking_id: jsonpath "$.id"

# Пересекающаяся запись — отказ
POST {{base}}/api/bookings
{ "meetingTypeSlug": "intro", "start": "2027-01-11T10:15:00+03:00", "guest": {"name": "Другой"} }
HTTP 409
```

(Пути и тело — иллюстрация; реальный API бронирований ещё проектируется в #8.)

```bash
hurl --test --variable base=http://127.0.0.1:8080 --report-junit build/hurl.xml tests/api/*.hurl
```

**C. Vitest + сгенерированный SDK (`@hey-api/openapi-ts`).**
Тесты на TypeScript в `web/`, вызывают те же функции `sdk.gen.ts`, что и фронт, поэтому
расхождение контракта и SDK ловится типами (`vue-tsc`) и в рантайме. Плагин SDK умеет
**валидацию ответов**: `validator: "zod"` (или valibot) добавляет `responseValidator`
в каждую операцию — источник: [SDK plugin → Validators](https://github.com/hey-api/openapi-ts/blob/main/web/src/content/docs/docs/openapi/typescript/plugins/sdk.mdx).
Минусы: нужен отдельный vitest-проект с окружением `node` (сейчас `vitest.config.ts` — jsdom
для компонентов), клиенту нужен абсолютный `baseUrl` (в конфиге стоит `baseUrl: false`,
придётся задавать `client.setConfig({ baseUrl })` в тестах), и включение валидатора меняет
генерируемый код для фронта тоже (рантайм-стоимость в бандле). Тест живёт отдельно от Go-кода,
и мутационное тестирование Go его не запустит без обвязки.

```ts
// web/tests/api/booking.api.test.ts (vitest, environment: "node")
import { client } from "@/api/generated/client.gen";
import { getApiMeetingTypes } from "@/api/generated";
client.setConfig({ baseUrl: process.env.API_BASE ?? "http://127.0.0.1:8080" });
test("каталог не пуст", async () => {
  const { data, response } = await getApiMeetingTypes();
  expect(response.status).toBe(200);
  expect(data?.meetingTypes.length).toBeGreaterThan(0);
});
```

**D. Schemathesis — генеративные тесты по OpenAPI.**
Читает схему, генерирует запросы, проверяет 5xx, соответствие ответа схеме и статус-кодов,
умеет stateful-цепочки и пользовательские проверки; `schemathesis.toml`, отчёты JUnit/HTML —
источник: [README](https://github.com/schemathesis/schemathesis#readme). Ставится как Python-утилита
(`uv tool install schemathesis` / `uvx`), в mise — `pipx:` бэкенд. Это **не** замена сценарным
тестам («вторая запись в тот же слот → 409»), а дополнение: «сервер не отвечает вне контракта».
Минусы: тащит Python-тулчейн в проект без Python; генерация недетерминирована (нужен
`generation.max-examples`/seed), отправляет «мусорные» запросы, которые засоряют in-memory хранилище.

```bash
schemathesis run api/generated/openapi.yaml --url http://127.0.0.1:8080 --checks all
```

**E. Проверка ответа по OpenAPI внутри Go-тестов (kin-openapi `openapi3filter`).**
Загружается `api/generated/openapi.yaml`, по запросу находится маршрут, ответ валидируется
`openapi3filter.ValidateResponse` — пример в [README kin-openapi](https://github.com/getkin/kin-openapi#validating-http-requestsresponses).
Это закрывает разрыв, который README проекта прямо называет: «бэкенд реализуется по контракту
и проверяется тестами» (серверный код из TypeSpec не генерируется). Можно обернуть в
`http.RoundTripper` для тестового клиента, чтобы каждый ответ в `app_test.go` проверялся
схемой автоматически. Нюанс (не проверено на этом репо): роутер kin-openapi сопоставляет
`servers` из схемы (`http://localhost:8080`), а `httptest` даёт случайный порт — вероятно,
придётся обнулить `doc.Servers` перед `gorillamux.NewRouter(doc)`. Альтернатива —
[pb33f/libopenapi-validator](https://github.com/pb33f/libopenapi-validator) v0.17.0 (поддерживает и 3.1).

### Что подходит

Для сценарных тестов правил бронирования лучше всего Go (A) + проверка схемы (E): один язык с
сервером, быстрый, детерминированный, уже в `check:server`, и его видит Gremlins. Для «против
запущенного процесса» — Hurl (B) как развитие `smoke.sh`: несколько ключевых сценариев по
настоящему бинарнику/образу. Vitest+SDK (C) и Schemathesis (D) — опционально.

## 2. Браузерный сценарий с настоящим сервером

**Playwright Test** 1.66.1 — `@playwright/test` в `web/package.json`. Встроенный `webServer`
поднимает несколько процессов (массив), ждёт `url`, умеет `reuseExistingServer`, `cwd`, `env`,
`gracefulShutdown`, `wait` по stdout; готовность — когда `url` отвечает 2xx/3xx/400–403
— источник: [playwright.dev/docs/test-webserver](https://playwright.dev/docs/test-webserver).
Трейсы, видео, HTML-отчёт, авто-ожидания, Chromium/Firefox/WebKit. Официальный CI-пример —
`npx playwright install --with-deps` + `npx playwright test` + upload `playwright-report/`
([docs/src/ci-intro.md](https://github.com/microsoft/playwright/blob/main/docs/src/ci-intro.md)).

```ts
// web/playwright.config.ts
import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: { baseURL: "http://127.0.0.1:4173", trace: "on-first-retry" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    {
      name: "api",
      command: "go run ./cmd/api",
      cwd: "../server",
      url: "http://127.0.0.1:8080/api/health",
      reuseExistingServer: !process.env.CI,
      gracefulShutdown: { signal: "SIGTERM", timeout: 5000 },
    },
    {
      name: "web",
      // preview отдаёт собранный бандл; preview.proxy по умолчанию = server.proxy, т.е. /api → :8080
      command: "pnpm exec vite build && pnpm exec vite preview --port 4173 --strictPort",
      url: "http://127.0.0.1:4173",
      reuseExistingServer: !process.env.CI,
    },
  ],
});
```

`vite preview` наследует прокси из `server.proxy` (`preview.proxy` default =
`server.proxy` — [Vite preview options](https://github.com/vitejs/vite/blob/main/docs/config/preview-options.md)),
так что собранный фронт ходит в `/api` настоящего сервера без изменения кода.

```ts
// web/e2e/booking.spec.ts
import { test, expect } from "@playwright/test";
test("гость записывается на свободный слот", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: /знакомство/i }).click();
  await page.getByRole("button", { name: "10:00" }).click();
  await page.getByLabel("Имя").fill("Гость");
  await page.getByRole("button", { name: "Записаться" }).click();
  await expect(page.getByText("Вы записаны")).toBeVisible();
});
```

Состояние in-memory: каждый прогон `webServer` стартует чистый процесс, но тесты внутри прогона
делят одно хранилище — нужны разные слоты/Типы встреч в разных тестах или `workers: 1`.

**Альтернативы:**
- **Cypress** 16.6.0 — зрелый, но сам серверы не поднимает (нужен `start-server-and-test`
  3.0.13 / `wait-on` 9.5.1); для этой задачи ничем не выигрывает у Playwright
  (оценка исследователя, отдельно не проверялась по документации Cypress).
- **Vitest Browser Mode** (уже есть vitest 4) — для компонентных тестов в браузере, а не для
  сквозного сценария по настоящему приложению.
- **WebdriverIO** — WebDriver/BiDi, тяжелее в настройке, смысла нет.

## 3. Как поднимать сервер и фронт в CI

| Способ | Что даёт | Минусы |
|---|---|---|
| **Playwright `webServer`** | Сам стартует/ждёт/гасит API и фронт; одинаково локально и в CI | Только для Playwright; для Hurl нужен отдельный старт |
| **mise-задача со скриптом** (как `scripts/smoke.sh`) | Один шаблон «собрать → запустить → дождаться `/api/health` → прогнать → убить» для Hurl/vitest | Ручная обвязка ожидания и `trap` |
| **Docker-образ** | Проверяет ровно то, что поставляется | Dockerfile ещё нет; сборка образа в каждом PR медленнее; фронт в образе должен раздаваться сервером или nginx — решение ещё не принято |
| GitHub Actions `services:` | — | Работает только с готовыми образами из registry, не с только что собранным — неудобно |

Поскольку mise не управляет жизненным циклом фоновых процессов (задачи — это команды с
`depends`), удобнее всего: Playwright сам поднимает всё через `webServer`, а для внешних
API-тестов обобщить `scripts/smoke.sh` в «запусти бинарник и выполни команду».

```toml
# mise.toml (эскиз)
[tools]
hurl = "8.1.0"

[tasks."test:api"]
description = "API-тесты против запущенного бинарника"
run = "bash scripts/with-server.sh hurl --test --variable base=http://127.0.0.1:8080 tests/api/*.hurl"

[tasks."test:e2e"]
description = "Браузерный сценарий с настоящим сервером"
dir = "web"
run = "pnpm exec playwright test"

[tasks."e2e:install"]
dir = "web"
run = "pnpm exec playwright install --with-deps chromium"
```

```yaml
# .github/workflows/ci.yml (эскиз шага)
      - run: mise run check
      - run: mise run smoke
      - run: mise run e2e:install
      - run: mise run test:api
      - run: mise run test:e2e
      - uses: actions/upload-artifact@v5
        if: ${{ !cancelled() }}
        with: { name: playwright-report, path: web/playwright-report/ }
```

Браузер стоит ставить только `chromium` — это заметно быстрее полного `install --with-deps`.
Кэш `~/.cache/ms-playwright` по версии Playwright — опционально. Включать ли e2e в общий
`mise run check` или держать отдельным шагом CI — вопрос для #15 (AGENTS.md требует зелёный
`mise run check` локально, а установка браузеров тяжёлая).

Когда появится Dockerfile, тот же Hurl-набор можно гонять по контейнеру
(`docker run -d -p 8080:8080 <image>` вместо бинарника) — `scripts/with-server.sh` меняется,
тесты нет.

## 4. Показать, что тест падает при сломанном правиле «нет пересечений»

Правило пересечения полуинтервалов обычно записывается как
`a.Start < b.End && b.Start < a.End`. Типичные поломки: `<` → `<=` (соседние записи
считаются пересечением — ложный отказ), `<` → `>=`, `&&` → `||`, удаление проверки целиком.

### Ручной приём

Временно ломаем проверку (например, `return false` в функции пересечения или `<` → `<=`),
запускаем тесты, видим красный, откатываем; в PR прикладываем вывод. Плюсы: ноль
инструментов, работает для любых тестов (Go, Hurl, Playwright). Минус: не повторяемо и
не проверяется в CI. Можно сделать повторяемым: патч `scripts/mutants/overlap-off.patch` +
задача `git apply` → `! go test ./internal/booking/...` → `git apply -R`; минус —
патч «гниёт» при рефакторинге и ломает задачу.

### Мутационное тестирование Go

**Gremlins** v0.9.2 ([gremlins.dev](https://gremlins.dev), [repo](https://github.com/go-gremlins/gremlins)).
Мутирует только код, покрытый тестами; по умолчанию включены, в том числе,
`conditionals-boundary` (`<`↔`<=`, `>`↔`>=`), `conditionals-negation`, `invert-logical`
(`&&`↔`||`), `arithmetic-base` — ровно поломки правила пересечения. Полезные флаги:
`--diff origin/main` (только изменённый код), `--test-selection`, `--threshold-efficacy`
(exit 10, если KILLED/(KILLED+LIVED) ниже порога), `--mutant <id>` (перепроверить один мутант),
`--fail-on`, комментарий `//nomutant` для подавления — источник:
[unleash](https://gremlins.dev/latest/usage/commands/unleash/),
[configuration](https://github.com/go-gremlins/gremlins/blob/main/docs/docs/usage/configuration.md).
Есть GitHub Action `go-gremlins/gremlins-action@v2`.

```yaml
# server/.gremlins.yaml
unleash:
  integration: false     # true — запускать весь набор тестов, а не только пакета мутанта
  test-selection: true
```

```bash
cd server && gremlins unleash ./internal/booking --threshold-efficacy 100
```

Важно для нашей раскладки: HTTP-тесты лежат в `internal/app`, а правило будет в другом
пакете. По умолчанию Gremlins считает покрытие и гоняет тесты пакета мутанта; чтобы мутант
в `internal/booking` убивали тесты из `internal/app`, нужен `integration: true` (или
`cross-package`/`coverpkg` в конфиге). Проще всего держать прямые тесты правила в том же пакете.

Зрелость: 0.x, авторы прямо пишут, что флаги и конфиг могут меняться между минорными
версиями и поддерживается только текущий минор (README, раздел «Gremlins version»).
Релизы очень частые (0.8.0 → 0.9.2 за 11 дней в декабре 2026), 528 звёзд, OpenSSF Scorecard.
Активно развивается, но версию надо пинить и ждать поломок конфигурации при обновлении.

**avito-tech/go-mutesting** v2.3.1 (декабрь 2025, ~290 звёзд, последний push — октябрь 2026) —
форк заброшенного `zimmski/go-mutesting` (последний релиз 2021). Работает, но развивается
медленнее, нет `--diff`/порогов по exit-кодам в том же объёме; брать смысла нет.

Мутационное тестирование видит только Go-тесты (Gremlins запускает `go test`). Hurl- и
Playwright-тесты оно не запускает, поэтому для них остаётся ручной приём.

## Рекомендация

> **Рекомендация (мнение исследователя, не решение — решается в #15):**
>
> 1. **API-тесты — Go через gateway в процессе** (расширить `app_test.go`) + **проверка каждого
>    ответа по `api/generated/openapi.yaml` через kin-openapi `openapi3filter`** в тестовом
>    `RoundTripper`. Это главный набор: правила бронирования, коды ошибок, контракт.
> 2. **Против запущенного процесса — Hurl 8.1.0** (`hurl = "8.1.0"` в mise) на 3–5 ключевых
>    сценариев вместо/вместе с `smoke.sh`; позже тот же набор — по Docker-образу.
> 3. **Браузерный сценарий — Playwright 1.66.1**, только Chromium, `webServer` из двух записей:
>    `go run ./cmd/api` и `vite build && vite preview` (прокси `/api` наследуется).
> 4. **CI** — отдельные mise-задачи `test:api` и `test:e2e` и шаги в `ci.yml` после
>    `check`/`smoke`, с загрузкой `playwright-report`. Docker как способ запуска — когда
>    появится Dockerfile.
> 5. **«Тест падает при сломанном правиле»** — для спецификации достаточно ручного приёма
>    (сломать → красный → откатить, вывод в PR). Gremlins 0.9.2 — полезная, но 0.x-зависимость:
>    если брать, то пинить версию и запускать узко (`gremlins unleash ./internal/booking`,
>    `--diff origin/main`) как необязательную задачу, не в `mise run check`.
> 6. Schemathesis и Vitest+SDK — не брать сейчас: первое тянет Python, второе дублирует
>    Go-тесты и требует менять конфиг генерации SDK.

## Открытые вопросы для #15

- Входят ли e2e и Hurl в `mise run check` или это отдельные шаги CI?
- Нужен ли порог эффективности мутаций в CI или достаточно разовой демонстрации?
- Как изолировать данные между e2e-тестами при in-memory хранилище (уникальные слоты,
  `workers: 1`, тестовый эндпоинт сброса — последнее меняет API)?
- Нужен ли фиксированный «сейчас» на сервере для детерминированных Слотов в e2e
  (переменная окружения для часов)?

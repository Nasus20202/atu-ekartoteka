# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.13.1] - 2026-12-26

- fix(deps): update dependency mailparser to v3.15.14 (#1275)
- chore(deps): update dependency nodemailer to v11.4.0 (#1273)
- fix(deps): update dependency smtp-server to v3.23.4 (#1276)
- chore(deps): lock file maintenance (#1274)
- fix(ci): retry transient schema downloads and settle the dashboard steps
- fix(deps): update dependency @fontsource-variable/geist to v6
- fix(deps): update radix-ui-primitives monorepo (#1265)
- fix(deps): update tanstack-query monorepo to v5.108.10 (#1266)
- fix(deps): update module github.com/gin-gonic/gin to v1.13.0 (#1270)
- fix(deps): update module github.com/cenkalti/backoff/v7 to v7.1.3 (#1264)
- fix(deps): update dependency @tanstack/react-pacer to ^0.25.0 (#1269)
- chore(deps): update dependency nodemailer to v11.3.0 (#1267)
- chore(deps): update pnpm to v12.31.0 (#1268)
- fix(deps): update dependency mailparser to v3.15.13 (#1262)
- fix(deps): update dependency smtp-server to v3.23.3 (#1263)
- chore(deps): update dependency @tanstack/react-table to v9.3.8 (#1261)
- chore: modify comment for minimum release age in pnpm config
- chore: set minimumReleaseAge to 0 in pnpm-workspace.yaml
- fix(deps): update dependency mailparser to v3.15.12 (#1248)
- fix(deps): update dependency smtp-server to v3.23.2 (#1249)
- chore(deps): update dependency @tanstack/react-table to v9.3.7 (#1260)
- chore(deps): update dependency nodemailer to v11
- feat(chart): run pods with the runtime default seccomp profile (#1258)
- chore(deps): update dependency kubernetes/kubernetes to v1.38.0 (#1257)
- test(cron): assert the bounded stored-run invariant instead of equality (#1259)
- chore(deps): update dependency @tanstack/react-table to v9.3.6 (#1256)
- fix(deps): update module github.com/jackc/pgx/v5 to v5.14.0 (#1253)
- fix(deps): update dependency lucide-react to v1.96.0 (#1252)
- chore(deps): update dependency @vitejs/plugin-react to v6.4.0 (#1250)
- chore(deps): update dependency knip to v6.58.0 (#1251)
- fix(deps): update tanstack-router monorepo (#1254)
- fix(deps): update dependency mailparser to v3.15.8 (#1247)
- test(chart): add rendered-output snapshots and pin chart tool versions (#1246)
- chore(deps): update dependency vite to v8.4.6 (#1245)
- chore(deps): update dependency nodemailer to v10.6.11 (#1244)
- fix(ci): capture the datasource group in the Renovate regex manager
- test(db): provision PostgreSQL tests with a testcontainer
- docs(openspec): document the TOTP code validation window
- fix(web): wrap 2FA section buttons on narrow viewports
- chore(deps): update dependency @tanstack/react-table to v9.3.5 (#1239)
- fix(deps): update dependency lucide-react to v1.95.0 (#1240)
- fix(deps): update module github.com/cenkalti/backoff/v7 to v7.1.1 (#1238)

## [0.13.0] - 2026-12-25

- test(auth): cover 2FA error paths, HTTP flow and store behavior
- fix(ci): satisfy knip and the e2e lint rules
- test(e2e): cover 2FA setup and login, wire the test encryption key
- test(web): cover the 2FA settings and session flows
- feat(auth): enter recovery codes on the login second factor
- fix(web): keep the login card inside narrow viewports
- fix(auth): replace hand-rolled base32 with the stdlib codec
- chore(deps): mark pquerna/otp as direct dependency
- feat(auth): add optional TOTP 2FA
- chore: remove in-repo openspec skill copies, use global installation
- chore(deps): update dependency globals to v17.15.1 (#1235)
- chore(deps): update dependency @tanstack/react-table to v9.3.4 (#1234)
- chore(deps): update dependency typescript-eslint to v8.77.0 (#1233)
- fix(deps): update dependency mailparser to v3.15.7 (#1231)
- fix(deps): update dependency smtp-server to v3.23.0 (#1232)
- chore(deps): update dependency vite to v8.4.5 (#1230)
- chore(deps): update dependency nodemailer to v10.6.10 (#1229)
- chore(deps): update dependency nodemailer to v10.6.9 (#1228)
- fix(deps): update module github.com/lestrrat-go/jwx/v4 to v4.8.0 (#1227)
- chore(deps): update dependency @tanstack/react-table to v9.3.3 (#1226)
- chore(deps): update dependency lint-staged to v17.7.1 (#1225)
- fix(deps): update module github.com/cenkalti/backoff/v7 to v7.1.0 (#1224)
- fix(deps): update module github.com/cenkalti/backoff/v7 to v7.0.4 (#1223)
- chore(deps): update dependency knip to v6.57.0 (#1222)
- fix(deps): update dependency smtp-server to v3.22.1 (#1221)
- fix(deps): update dependency mailparser to v3.15.6 (#1220)
- chore(deps): update dependency nodemailer to v10.6.8 (#1219)
- fix(deps): update tanstack-query monorepo to v5.108.9 (#1218)
- chore(deps): update dependency @playwright/test to v1.66.1 (#1217)
- chore(deps): update dependency @typescript/native to v7.1.2 (#1213)
- fix(deps): update radix-ui-primitives monorepo (#1215)
- chore(deps): lock file maintenance (#1216)
- chore(deps): lock file maintenance (#1214)
- chore(deps): update golang:1.27.5 docker digest to 3e9fdd8 (#1212)
- fix(deps): update tanstack-query monorepo to v5.108.8 (#1211)
- fix(deps): update dependency lucide-react to v1.94.0 (#1208)
- feat(e2e): read and change the mock data through tanstack query
- test(e2e): allow one claim cut by the scheduler stop
- test(e2e): wait for the replica after seeding an assignable apartment
- fix(import): update the year buttons right after an instant scroll
- chore(deps): update pnpm to v12.30.1 (#1209)
- fix(deps): update module github.com/gin-contrib/gzip to v1.2.11 (#1207)
- refactor(e2e): group the test helpers by what they work on
- feat(e2e): add a UI for every mock service
- refactor(telemetry)!: rename the database replica metrics
- fix(email): send a well-formed Message-ID
- chore(deps): update pnpm to v12.30.0 (#1205)
- chore(deps): update node.js to v26.15.1
- fix(deps): update dependency smtp-server to v3.22.0 (#1204)
- fix(deps): update radix-ui-primitives monorepo (#1203)
- fix(deps): update opentelemetry-js monorepo (#1202)
- chore(deps): update dependency knip to v6.56.2 (#1200)
- chore(deps): update grafana/otel-lgtm docker tag to v0.44.0 (#1201)
- fix(deps): update dependency lucide-react to v1.93.0 (#1199)
- chore(deps): update semgrep/semgrep docker tag to v1.190.0 (#1197)
- chore(deps): update postgres:19.0-alpine docker digest to 6b82e2d (#1196)
- ci: run the pipeline in four sequential stages (#1195)
- chore(deps): update dependency vite to v8.4.4 (#1194)
- fix(deps): update dependency lucide-react to v1.92.0 (#1193)
- chore(deps): update module github.com/norwoodj/helm-docs to v1.16.1 (#1192)
- test(e2e): wait for blocker notice to unmount before settlement import click
- chore(deps): update node.js to v26.15.1 (#1191)
- chore(deps): update dependency eslint-plugin-playwright to v2.12.3 (#1189)
- chore(deps): update dependency typescript-eslint to v8.76.0 (#1187)
- chore(deps): update module github.com/regclient/regclient to v0.12.0 (#1188)
- chore(deps): update dependency @types/react to v19.3.4 (#1186)
- chore(deps): update module github.com/regclient/regclient to v0.11.5 [security] (#1185)
- ci(build): merge image architectures with regctl instead of a registry (#1183)
- chore(deps): update module github.com/norwoodj/helm-docs to v1.16.0 (#1184)
- chore(deps): pin docker images to patch versions (#1182)
- chore(deps): update dependency vite to v8.4.3 (#1181)
- chore(deps): update postgres:19-alpine docker digest to c11abae (#1179)
- chore(deps): update postgres:19.0-alpine docker digest to c11abae (#1180)
- chore(deps): update node.js to df75aad (#1177)
- chore(deps): update registry:3 docker digest to 41d26af (#1178)
- chore(deps): update dependency prettier to v3.10.3 (#1176)
- chore(deps): update dependency nodemailer to v10.6.7 (#1172)
- chore(deps): update dependency knip to v6.56.0 (#1171)
- fix(deps): update module golang.org/x/crypto to v0.62.0 (#1175)
- fix(deps): update dependency smtp-server to v3.21.12 (#1174)
- fix(deps): update dependency mailparser to v3.15.5 (#1173)
- chore(deps): update dependency jsdom to v31.3.0 (#1170)
- fix(deps): update dependency tsx to v4.23.16 (#1168)
- ci(e2e): retry transient infrastructure failures (#1169)
- docs: cleanup CHANGELOG.md

## [0.12.10] - 2026-12-15

- feat(dashboard): lock the shorter column while the taller one scrolls
- chore(deps): update github/codeql-action digest to 536ab0c (#1165)
- fix(e2e): scroll to the page bottom to reach the test HOA card
- fix(e2e): wait for the replica before checking the widened window
- feat(grafana): hide http access logs in application logs panel
- chore(deps): update dependency unpdf to v3.1.0 (#1163)

## [0.12.9] - 2026-12-15

- feat(payments)!: return monthly figures as twelve-item arrays (#1162)
- feat: derive API contracts, messages and robots from one source (#1161)
- refactor(web): use file-based TanStack routes (#1159)
- fix(deps): update dependency lucide-react to v1.91.0 (#1160)
- chore(deps): update dependency eslint to v10.17.0 (#1158)

## [0.12.8] - 2026-12-14

- fix(e2e): wait for the replica after direct database seeds
- feat: renew the read-your-writes cookie with the response headers

## [0.12.7] - 2026-12-14

- fix(chart): create the ServiceAccount before the migrations hook (#1156)
- chore(deps): update module golang.org/x/crypto to v0.59.0 [security] (#1155)

## [0.12.6] - 2026-12-14

- feat(deploy): add atu-ekartoteka Helm chart (#1154)

## [0.12.5] - 2026-12-14

- fix(httpx): keep idle connections longer than the gateway upstream idle timeout (#1153)
- chore(perf): set the admin HOA apartments p95 limit to 200ms
- test(e2e): wait for the search URL instead of one API response (#1151)
- chore(perf): raise the admin HOA apartments p95 limit to 350ms
- test(e2e): wait for the HOA page before searching its apartments
- fix(logging): apply LOG_LEVEL to the OpenTelemetry log export (#1149)
- chore(deps): update dependency jsdom to v31.2.0 (#1145)
- fix(deps): update dependency lucide-react to v1.90.0 (#1150)
- fix(grafana): read web vitals from OTLP attribute fields (#1148)
- feat(telemetry): export OTLP over gRPC when configured (#1147)

## [0.12.4] - 2026-12-14

- feat(telemetry): browser traces and web vitals; trace third-party calls
- chore(deps): lock file maintenance (#1144)
- ci: report failed steps, test counts and failed tests on the PR
- chore(renovate): label distroless digest updates
- chore(docker): pin distroless static:nonroot by digest only
- ci(perf): limits from the worst CI runs instead of a retry
- test(e2e): expect API spans from otelgin, none for pages
- refactor(telemetry): instrument requests with otelgin
- fix(telemetry): trace only the API
- test(telemetry): read the status attribute without the deprecated Emit
- fix(telemetry): record the status clients get; skip static files
- ci(perf): repeat a failed load test once before failing
- chore(renovate): follow Debian in the images and move every runner label
- chore(deps): update dependency @playwright/test to v1.66.0 (#1134)
- chore: drop the migration guards and references to the old app
- fix(web): load the next page when the sentinel moves into view unnoticed
- ci: report every job in one pull request comment
- perf: give millisecond endpoints room for runner stalls; retry dropped header clicks
- perf: set the latency limits from CI runs at the new load
- perf: triple the load now that the Go server handles it
- chore(grafana): pick the app's data sources on the dashboard
- fix(auth): keep only the account ID in the session token
- fix(web): keep long notice text inside dialogs on phones

## [0.12.3] - 2026-12-13

- test(auth): run the wall-clock expiration test serially
- fix(deps): port the session code to jwx v4
- fix(deps): update module github.com/lestrrat-go/jwx/v3 to v4
- fix(e2e): repeat the forced password change submit until the page reacts
- fix(e2e): measure the password field after the card has animated in
- fix(deps): update dependency protobufjs to v8
- fix(deps): update module github.com/swaggest/jsonschema-go to v0.3.79 (#1114)
- chore(deps): update dependency @testing-library/user-event to v14.6.15 (#1108)
- chore(deps): update dependency globals to v17
- chore(deps): update dependency unpdf to v3
- fix(e2e): one forced-password-change account per project and spec file
- fix(web): reword the chunk reload comment for oldrefs
- fix(web): reload after a failed chunk only when the release is gone
- chore(deps): update postgres docker tag to v19
- chore(deps): update dependency @types/node to v26.6.12 (#1113)
- fix(deps): update dependency smtp-server to v3.21.11 (#1105)

## [0.12.2] - 2026-12-13

- chore: mise reads the pinned toolchain; drop the deprecated @types/mailparser
- chore(deps): update dependency typescript-eslint to v8.75.0 (#1118)
- chore(deps): pin registry docker tag to 478f5cb (#1121)
- perf(web): split vendor and PDF libraries into their own chunks
- chore(deps): update dependency corepack to v0.37.0 (#1116)
- fix(deps): update dependency mailparser to v3.15.4 (#1104)

## [0.12.1] - 2026-12-13

- fix(e2e): settle the forced password change page after login too
- fix(e2e): wait for the post-login redirect to settle; run 3 CI workers
- chore(deps): update pnpm to v12.29.0 (#1106)
- chore(deps): update dependency globals to v16.5.0 (#1117)
- ci(build): keep stamping and checking the app version in the per-arch build
- fix(e2e): measure the Turnstile widget after the card animation ends
- fix(web): load the next page when the scroll sentinel stays in view
- test(go): run the tests that write package globals serially
- ci(build): build arm64 natively on the arm runner and merge the architectures
- chore(deps): pin dependencies (#1110)
- chore(deps): update dependency jsdom to v31.1.0 (#1109)

## [0.12.0] - 2026-12-13

- fix(e2e): one forced-password-change account per Playwright project
- style: keep the Use comment on Use, sort e2e imports, ignore nested Playwright output in ESLint
- fix(http): trust X-Forwarded-For only from proxies listed in TRUSTED_PROXIES
- ci: keep one PR comment each for Go and web coverage, E2E per browser and performance
- fix(e2e): make the settings screenshot independent of the privacy spec
- ci: Lint & Test / Run gate requires both the Go and the web job
- ci(e2e): upload the Playwright report and results from the e2e package
- fix(auth): registration burst matches the edge limit, so clients behind one address are not refused
- ci(semgrep): do not upload findings suppressed by a reviewed nosemgrep comment
- build(pnpm): refuse dependency versions with downgraded provenance
- fix(e2e): wait for the replica to show the neighbour apartment seed
- fix(web): keep auth forms disabled until the Turnstile config is known
- ci: set up pnpm in the Go job for the formatted OpenAPI check
- chore(oldrefs): allow the javascript: scheme in the privacy link filter
- style: plain ASCII punctuation in code, comments and docs
- test(dbtrace): run the tests that swap the global tracer provider serially
- feat(web): Query and Router devtools in development
- refactor(web): debounce with TanStack Pacer
- fix(voting): keep the usecase validation messages on the voting form
- fix(e2e): wait for the replica on the right database and match the OTLP user_id attribute
- fix(web): exact brand-link active state and keep the loaded vote link on refetch failure
- refactor(web): remaining forms on TanStack Form with zod
- refactor(web): tables on TanStack Table
- refactor(web): forms on TanStack Form with zod
- refactor(web): privacy policy rendered by react-markdown
- refactor(web): paging on useInfiniteQuery
- docs(openspec): sync specs and docs with the final stack
- refactor: drop the remaining JavaScript emulation and old-app references
- test(go): require testify, enforced by testifylint and forbidigo
- test(go): assertions on testify
- fix(lint): drop the stale gosec nolint on the redirect write
- feat(api): serve the Swagger UI to administrators in every environment
- style(email): format the email stylesheet with Prettier
- fix(web): mark the page busy while the router resolves a location
- refactor(web): TanStack Router with query-backed loaders; drop pino from the browser
- refactor(api): Gin renders JSON responses natively
- refactor(api): OpenAPI 3.1 spec generated by swaggest/openapi-go
- docs: OpenSpec specifications and human documentation
- ci: GitHub workflows, quality gates and the 95% coverage gates
- build: distroless static-Debian image and compose stacks
- test(e2e): Playwright and k6 harnesses with seeded datasets
- feat(version): git tags as the single version source
- feat(web): React SPA on Vite with TanStack Query
- feat(voting): votings, meeting ballots and emailed link confirmations
- feat(cron): scheduled jobs on gocron with the Postgres run locker
- feat(email): transactional email from Go templates with the shared premailer layout
- feat(settlements): settlement documents parsed by the pure-Go PDF reader
- feat(import): transactional import of the legacy HOA exports with strict parsing
- feat: HOAs, apartments, dashboard, charges, payments and admin statistics
- feat(api): typed Gin API with generated OpenAPI types and the Swagger UI
- feat(auth): password accounts, JWT sessions and Google sign-in
- feat(platform): Go server platform with gin edge, pgx/sqlc plumbing, sessions, logging and telemetry
- chore: remove the Next.js app superseded by the Go/React rewrite
- chore(deps): update dependency nodemailer to v10.6.6 (#1102)
- fix(deps): update dependency mailparser to v3.15.3 (#1103)
- chore(deps): update dependency unpdf to v3
- chore(deps): update grafana/otel-lgtm docker tag to v0.43.0 (#1101)
- chore(deps): update dependency @marsidev/react-turnstile to v1.7.0 (#1100)
- chore(deps): update dependency nodemailer to v10.6.5 (#1099)
- chore(deps): update semgrep/semgrep docker tag to v1.189.0 (#1097)
- chore(deps): update pnpm to v12.28.0 (#1096)
- chore(deps): update dependency lucide-react to v1.89.0 (#1094)
- chore(deps): update node.js to v26.15.0 (#1095)
- chore(deps): update radix-ui-primitives monorepo (#1092)
- chore(deps): update dependency eslint-config-prettier to v10.2.0 (#1093)
- chore(deps): update dependency vite to v8.4.2 (#1091)
- chore(deps): update dependency next to v16.5.1 (#1090)
- chore(deps): update dependency eslint-config-next to v16.5.1 (#1089)
- chore(deps): update github/codeql-action digest to 8195958 (#1087)
- chore(deps): update postgres:19.0-alpine docker digest to 5ff0267 (#1088)
- chore(deps): update radix-ui-primitives monorepo (#1085)
- chore(deps): update dependency @types/mailparser to v3.10.0 (#1086)
- chore(deps): update dependency nodemailer to v10.6.4 (#1083)
- chore(deps): update dependency lint-staged to v17.7.0 (#1084)
- fix: flaky clean settlement import confirm click in webkit
- chore(deps): update radix-ui-primitives monorepo (#1078)
- chore(deps): update dependency lucide-react to v1.88.0 (#1080)
- chore(deps): update pnpm to v12.27.0 (#1081)
- chore(deps): update postgres:19.0-alpine docker digest to 5486f5e (#1077)
- chore(deps): update dependency react-email to v6.11.19 (#1076)
- chore(deps): update postgres:19.0-alpine docker digest to 7e14308 (#1075)
- chore(deps): update opentelemetry-js-contrib monorepo (#1073)
- chore(deps): update semgrep/semgrep docker tag to v1.188.0 (#1074)
- chore(deps): update pnpm to v12.26.0 (#1072)
- chore(deps): update opentelemetry-js monorepo (#1071)
- chore(deps): update dependency next to v16.5.0 (#1067)
- chore(deps): update dependency prettier to v3.10.2 (#1069)
- chore(deps): update grafana/otel-lgtm docker tag to v0.42.0 (#1070)
- ci: pin workflow runners to ubuntu-26.04
- chore(deps): update dependency lucide-react to v1.87.0 (#1066)
- chore(deps): update dependency eslint-config-next to v16.5.0 (#1065)
- fix(deps): update dependency smtp-server to v3.21.9 (#1064)
- fix(deps): update dependency mailparser to v3.15.2 (#1063)
- chore(deps): update dependency vite to v8.4.1 (#1062)
- chore(deps): update dependency @vitejs/plugin-react to v6.3.1 (#1060)
- chore(deps): update dependency nodemailer to v10.6.3 (#1061)
- chore(deps): update dependency tailwind-merge to v3.7.3 (#1059)
- chore(deps): update dependency @testing-library/user-event to v14.6.14 (#1058)
- chore(deps): update dependency tailwind-merge to v3.7.2 (#1054)
- chore(deps): update node.js to 454d0b0 (#1055)
- chore(deps): update dependency @playwright/test to v1.65.2 (#1056)
- chore(deps): update dependency react-email to v6.11.18 (#1053)
- chore(deps): update dependency @marsidev/react-turnstile to v1.6.4 (#1051)
- chore(deps): update dependency nodemailer to v10.6.2 (#1052)

## [0.11.3] - 2026-12-03

- feat(import): prune stale charges and confirm large removals
- chore(deps): update dependency recharts to v3.11.3 (#1049)
- chore(deps): update actions/setup-node digest to 8fccf15 (#1048)
- chore(deps): update node.js to v26.14.0 (#1047)
- chore(deps): update dependency lint-staged to v17.6.3 (#1046)
- fix(layout): pin the header height only while it is stuck
- chore(deps): update dependency eslint to v10.16.0 (#1043)
- chore(deps): update dependency lucide-react to v1.83.0 (#1044)
- chore(deps): update dependency eslint-config-prettier to v10.1.9 (#1040)
- chore(deps): update dependency recharts to v3.11.2 (#1041)
- chore(deps): lock file maintenance (#1039)
- chore(deps): update dependency unpdf to v2.2.3 (#1038)
- test(e2e): fix flaky tests found by repeated full-suite runs (#1037)
- chore(deps): update dependency lucide-react to v1.81.0 (#1033)
- chore(deps): update dependency vite to v8.4.0 (#1034)
- chore(deps): update dependency react-email to v6.11.17 (#1036)
- chore(deps): update dependency @react-pdf/renderer to v4.9.2 (#1035)
- chore(deps): update dependency @types/node to v26.6.11 (#1032)
- fix(theme): cross-fade theme switch without stray outlines (#1031)
- chore(deps): update dependency @types/k6 to v2.4.1 (#1030)

## [0.11.2] - 2026-11-28

- feat(auth): open the requested page after login
- feat(voting): count votes by udział and require a declaration
- feat(voting): show the apartment owner next to the apartment
- chore(deps): update dependency @types/react to v19.3.3 (#1027)
- chore(deps): update vitest monorepo to v5.1.2 (#1028)
- fix(ui): stagger animation for every select option
- chore(deps): update dependency @types/react to v19.3.2 (#1024)
- chore(deps): update grafana/otel-lgtm docker tag to v0.41.2 (#1025)
- chore(deps): update dependency @napi-rs/canvas to v1.2.1 (#1022)
- chore(deps): update dependency @types/node to v26.6.10 (#1023)

## [0.11.1] - 2026-11-28

- feat(observability): add invite and admin action metrics, fix voting gauge
- chore(deps): update dependency lucide-react to v1.80.0 (#1020)
- chore(deps): update dependency @types/node to v26.6.9 (#1019)
- chore(deps): update dependency unpdf to v2.2.2 (#1018)
- chore(deps): update dependency @types/react to v19.3.1 (#1017)
- chore(deps): update dependency @types/node to v26.6.7 (#1016)
- docs(env): leave optional sign-in services off in the docker example
- chore(grafana): give the overview tiles one size

## [0.11.0] - 2026-11-27

- test(e2e): merge and drop redundant specs (#1013)
- test(e2e): cover foreign apartments, status, rename and resend (#1012)
- test(e2e): cover the settlement import and voting flows (#1011)
- feat(voting): add votings with email-confirmed ballots
- feat(dev): run mail, Google and Turnstile mocks in local development
- fix(import): show the file pickers in Polish
- feat(admin): show database statistics as tables with association totals
- feat(telemetry): count import runs, duration, records and findings
- feat(settlements): import and show utility and annual cost settlements
- fix(ui): separate table totals and stop wide controls resizing
- fix(users): load assignable apartments without SWR Suspense
- docs: allow combining grouped query results in code with approval
- chore(openspec): move the OpenSpec skills to the shared agents layout
- chore(deps): update dependency lucide-react to v1.79.0 (#1009)
- chore(deps): update dependency @react-pdf/renderer to v4.9.1 (#1006)
- chore(deps): update dependency @types/k6 to v2.4.0 (#1007)
- test(e2e): drop a dragged HOA only after it is over its target
- chore(deps): update dependency recharts to v3.11.1 (#1002)

## [0.10.7] - 2026-11-26

- fix(layout): keep scroll position on mount and stabilise e2e tests

## [0.10.6] - 2026-11-26

- feat(ui): animate every view change and require it in the guidelines
- feat(apartments): let admins reorder HOAs
- chore(e2e): lint inline SQL in e2e code
- feat(import): improve the database validation page
- chore(deps): update dependency lucide-react to v1.78.0 (#1000)
- chore(deps): update semgrep/semgrep docker tag to v1.187.0 (#998)
- chore(deps): update pnpm to v12.23.0 (#997)
- chore(deps): update github/codeql-action digest to 915412f (#996)
- chore(deps): update dependency lint-staged to v17.6.2 (#995)
- fix: recover the navigation Firefox aborts after login
- chore: update openspec
- chore(deps): update dependency @napi-rs/canvas to v1.2.0 (#991)
- fix(deps): update dependency mailparser to v3.15.0 (#992)
- test(e2e): stabilise the flaky suite and fail the run on flakes (#990)
- chore(deps): update pnpm to v12.22.0 (#989)
- chore(deps): update postgres:19.0-alpine docker digest to cac45fb (#988)

## [0.10.5] - 2026-11-23

- feat(seo): describe the public pages for crawlers and previews
- test: stop the suite from printing React and jsdom warnings
- feat: add robots.txt
- chore(deps): update dependency nodemailer to v10.6.1 (#984)
- fix(deps): update dependency smtp-server to v3.21.7 (#985)

## [0.10.4] - 2026-11-23

- test(visual): refresh snapshots for tailwind-merge 3.7.1
- chore(deps): update dependency tailwind-merge to v3.7.1
- test: move the personal-data log helper out of production code and stabilise a debounce test
- fix(auth,users): keep delivered codes on failed resend, clean up unsent registration code, send bulk emails in chunks
- docs(db): document every CHECK constraint next to its field in the schema
- feat(email): return a typed send result and send the reset email after the response
- refactor(users): share the name input check between create and profile update
- feat(db): enforce normalised user emails with a check constraint
- fix(auth): make the reset and verification flows consistent and atomic
- fix(users): check input types and normalise e-mail when grouping apartments
- refactor(lib): group slice files into layer folders and enforce the shape
- refactor(import): split import types into per-entity files
- refactor: move domain logic into vertical slices
- chore(deps): update dependency lucide-react to v1.77.0 (#982)
- chore(deps): lock file maintenance (#981)
- refactor(charges): group charge lines with maps
- perf(payments): drop in-memory filter before charge sums
- perf(payments): stop loading unused charges on payment year
- chore(deps): update dependency @testing-library/jest-dom to v8
- chore(deps): update postgres docker tag to v19

## [0.10.3] - 2026-11-22

- fix(users): show a spinner while assignable apartments load
- fix(charges): keep same-numbered apartments of different HOAs apart
- chore(deps): update dependency lucide-react to v1.76.0 (#977)
- chore(deps): update dependency @testing-library/user-event to v14.6.13 (#975)
- chore(deps): update dependency lucide-react to v1.75.0 (#974)
- chore(deps): update github/codeql-action digest to 1bd86f2 (#972)
- chore(deps): update postgres:18.7-alpine docker digest to 0115267 (#973)
- chore(deps): update vitest monorepo to v5.1.1 (#971)
- chore(deps): update grafana/otel-lgtm docker tag to v0.41.1 (#970)
- chore(deps): update dependency react-email to v6.11.15 (#968)
- chore(deps): update dependency recharts to v3.11.0 (#969)
- chore(deps): update dependency lucide-react to v1.74.0 (#967)
- chore(deps): update dependency react-email to v6.11.14 (#965)
- chore(deps): update dependency nodemailer to v10.6.0 (#963)
- chore(deps): update semgrep/semgrep docker tag to v1.186.0 (#964)
- fix(deps): update dependency smtp-server to v3.21.6 (#962)
- fix(deps): update dependency mailparser to v3.14.5 (#961)
- chore(deps): update dependency @testing-library/user-event to v14.6.12 (#960)
- chore(deps): update postgres:18.7-alpine docker digest to ff64c9e (#959)
- fix(deps): update dependency mailparser to v3.14.4 (#958)
- chore(deps): update dependency lint-staged to v17.6.1 (#957)
- chore(docker): remove unused /app/data volume and /data gitignore entry
- fix(renovate): stop pinning digest of own latest image
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to 6a537d1 (#954)

## [0.10.2] - 2026-11-17

- fix(layout): wrap pinned header actions, reset scroll on navigation and fix admin navbar overflow (#953)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to b68d58e (#952)

## [0.10.1] - 2026-11-17

- feat(layout): keep page header pinned with morphing glass bar on scroll (#951)
- feat(logging): route console output through pino (#950)
- chore(deps): update dependency lucide-react to v1.73.0 (#948)
- chore(deps): update pnpm to v12.21.0 (#949)
- chore(deps): update dependency eslint to v10.15.0 (#947)
- chore(deps): update dependency @playwright/test to v1.65.1 (#946)
- chore(deps): update dependency react-email to v6.11.13 (#945)
- chore(deps): update dependency jsdom to v31.0.1 (#944)
- chore(deps): lock file maintenance (#943)
- chore(deps): update opentelemetry-js monorepo to v0.301.2 (#942)
- chore(deps): update dependency react-email to v6.11.12 (#941)
- chore(deps): update dependency @testing-library/user-event to v14.6.10 (#939)
- chore(deps): update dependency prettier to v3.10.1 (#940)
- chore(deps): update postgres:18.7-alpine docker digest to b6972e1 (#937)
- chore(deps): update dependency @napi-rs/canvas to v1.1.1 (#938)
- chore(deps): update pnpm to v12.20.0 (#936)
- chore(deps): update dependency prettier to v3.10.0 (#934)
- chore(deps): update grafana/otel-lgtm docker tag to v0.41.0 (#935)
- chore(deps): update dependency lucide-react to v1.72.0 (#933)
- chore(deps): update dependency vite to v8.3.8 (#932)
- chore(deps): update dependency nodemailer to v10.5.0 (#930)
- chore(deps): update postgres docker tag to v18.7 (#931)
- chore(deps): update dependency react-email to v6.11.11 (#928)
- chore(deps): update dependency grafana/k6 to v2.4.0 (#929)
- fix(deps): update dependency mailparser to v3.14.3 (#926)
- fix(deps): update dependency smtp-server to v3.21.4 (#927)
- chore(deps): update dependency @testing-library/user-event to v14.6.9 (#924)
- chore(deps): update dependency lucide-react to v1.71.0 (#925)
- chore(deps): update nextjs monorepo to v16.4.6 (#923)
- chore(deps): update dependency react-email to v6.11.10 (#922)
- chore(deps): update opentelemetry-js monorepo (#921)
- chore(deps): update dependency vite to v8.3.7 (#920)
- chore(deps): update dependency @vitejs/plugin-react to v6.3.0 (#919)
- chore(deps): update node.js to v26.13.1 (#918)
- chore(deps): update dependency dotenv to v18.0.10 (#917)
- chore(deps): update node.js to v26.13.1 (#916)
- chore(deps): update postgres:18.6-alpine docker digest to 9ba53c7 (#915)
- chore(deps): update semgrep/semgrep docker tag to v1.185.0 (#914)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to ccc5442 (#913)
- chore(deps): update grafana/setup-k6-action action to v1.3.0 (#912)

## [0.10.0] - 2026-11-10

- feat(privacy): add a privacy policy page and keep personal data out of logs (#911)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to b7b8aff (#910)

## [0.9.7] - 2026-11-09

- refactor(auth): keep the auth backdrop mounted across auth pages
- test(e2e): stabilise flaky admin, profile and orphaned-session tests
- test(e2e): lower test and expect timeouts
- fix(users): ignore repeated apartment selection
- feat(auth): add skyline background to auth pages that lowers on sign-in
- fix(auth): fix password toggle tap area and Turnstile width on mobile
- chore(deps): update dependency lucide-react to v1.70.0 (#909)
- chore(deps): update dependency @opentelemetry/semantic-conventions to v1.45.0 (#908)
- chore(deps): lock file maintenance (#906)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to 18795d2 (#905)

## [0.9.6] - 2026-11-09

- feat(auth): improve auth page UX (#900)
- chore(deps): update dependency jsdom to v31 (#897)
- chore(deps): update dependency nodemailer to v10.4.0 (#903)
- chore(deps): update tailwindcss monorepo to v4.3.5 (#902)
- chore(deps): update opentelemetry-js-contrib monorepo (#904)
- chore(deps): update dependency react-email to v6.11.8 (#901)
- chore(deps): update opentelemetry-js monorepo (#899)
- chore(deps): update dependency @playwright/test to v1.65.0 (#898)
- chore(deps): update dependency lucide-react to v1.69.0 (#896)
- chore(deps): update dependency vite to v8.3.6 (#895)
- chore(deps): update pnpm to v12.18.0 (#894)
- fix(deps): update dependency mailparser to v3.14.2 (#892)
- chore(deps): update grafana/otel-lgtm docker tag to v0.40.0 (#893)
- fix(deploy): run compose migrations with the Prisma CLI (#891)
- chore(deps): update dependency lucide-react to v1.68.0 (#890)
- test(e2e): cover user rejection and user dialog snapshots (#889)
- chore(deps): update semgrep/semgrep docker tag to v1.184.0 (#888)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to b3ac4d6 (#887)

## [0.9.5] - 2026-11-06

- test(e2e): cover OpenTelemetry metrics, logs and traces
- chore(deps): update docker/login-action digest to 8aa5831 (#885)
- chore(perf): give the k6 scripts their own package
- chore(deps): remove unused dependencies
- build(docker): ship only mock runtime dependencies in mocks image
- chore(deps): update nextjs monorepo to v16.4.5 (#882)
- chore(deps): update pnpm to v12.17.0 (#881)
- ci(e2e): run four Playwright workers
- build(deps): replace @react-email/components with react-email
- ci(e2e): speed up E2E jobs and render WebKit at scale factor 1
- test(e2e): run functional suites on WebKit and phone-width Firefox (#877)
- chore(deps): update dependency lucide-react to v1.67.0 (#879)
- chore(deps): update postgres:18.6-alpine docker digest to 123b179 (#878)
- chore(deps): update node.js to 8996bb5 (#876)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to dc7df37 (#875)

## [0.9.4] - 2026-11-05

- build(deps): move @react-email/components to devDependencies
- test(e2e): log mock server activity with pino
- docs: split README into topic pages under docs/ and explain what, how and why
- test(e2e): run functional suites on Firefox and default to Chromium locally
- feat(pdf): set PDFs in Geist and check rendered pages with snapshots
- chore(deps): update github/codeql-action digest to 33d7b85 (#873)
- chore(deps): update nextjs monorepo to v16.4.4 (#872)
- chore(deps): update dependency eslint-plugin-playwright to v2.12.2 (#871)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to a369d2f (#870)

## [0.9.3] - 2026-11-05

- refactor(email): move the email components to components/email
- fix(email): restore the viewport meta tag
- docs(openspec): archive generated plain-text change and refresh the templates table
- refactor(email): generate the plain-text part from the rendered html
- test(email): read design tokens without a dynamic regular expression
- style(email): match the application's button, card and typography
- fix(email): substitute plain-text placeholders in a single pass
- docs(openspec): archive shared email layout change
- refactor(email): build html emails with react email
- docs(openspec): propose shared email layout, stylesheet and partials
- chore(deps): update dependency @vitejs/plugin-react to v6.2.1 (#868)
- chore(deps): pin dependencies (#867)
- fix(ci): address scan findings, performance stack and CI-rendered login baselines
- test(email): pin the plain-text bodies with exact snapshots
- test(e2e): assert delivered emails in full and show Google sign-in in login snapshots
- docs(openspec): archive email restyle and e2e mocks change
- test(e2e): pin fonts in the email screenshots so baselines match across machines
- style(email): use one smaller monospace font for the login email and password
- feat(email): show the login email in the account activation email
- fix(email): shrink the temporary password label and reword the approval email
- build(docker): add a separate Dockerfile for the e2e mocks
- refactor(e2e): split mock server into route modules and build it from the app Dockerfile
- test(e2e): add integrations app and specs for emails, Google and Turnstile
- test(e2e): add local SMTP, Google OIDC and Turnstile mock server
- feat(auth): add optional Turnstile verify and Google issuer overrides
- feat(email): restyle templates to match the site and add template tests
- docs(openspec): propose email restyle and e2e mocks change
- test(cron): verify against the database that expired claims are pruned
- refactor(settings): omit non-setting columns instead of selecting each one
- docs(openspec): split long requirements so strict validation passes
- feat(cron): claim scheduled runs so each executes once across replicas
- refactor(settings): store app settings in one validated row
- docs(openspec): propose cron-job-claiming change
- docs(openspec): propose settings-singleton-table change
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to 8b3fdd4 (#864)

## [0.9.2] - 2026-11-04

- refactor(routes): remove route loading states and fix admin access skeleton (#863)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to 959a14d (#862)

## [0.9.1] - 2026-11-04

- chore(deps): update pnpm/action-setup digest to 73e4699 (#856)
- chore(deps): update node.js to v26.13.0 (#859)
- chore(deps): pin postgres docker tag to 10a5c69 (#853)
- test(perf): raise k6 latency limits to about 1.5x measured p95
- chore(deps): update vitest monorepo to v5.1.0 (#860)
- chore(deps): update tailwindcss monorepo to v4.3.4 (#858)
- chore(deps): update github/codeql-action digest to 1fc58d0 (#855)
- chore(deps): update ghcr.io/nasus20202/atu-ekartoteka:latest docker digest to e186c6c (#854)
- chore(deps): update davelosert/vitest-coverage-report-action digest to 74c2d92 (#852)
- test(perf): recalibrate latency limits to the shared runner
- test(perf): tighten latency limits to about twice the measured p95
- test: cover non-text auth input, denial logging and the import hook
- feat(observability): log error digest with trace id on failed requests
- feat(errors): add styled not-found pages and a global error page
- feat(tracking): serve the analytics snippet from a runtime route
- refactor: move client data access to SWR and server actions
- chore(deps): pin dependency swr to 2.5.1 (#850)

## [0.9.0] - 2026-11-04

- test: raise unit coverage of server sections and admin lists
- docs(openspec): record that allowedOrigins was checked on staging
- docs(openspec): archive streamed-dashboard-shell and sync specs
- refactor(client): read client data with SWR
- fix(admin): render the chosen list view on the server
- refactor: move every mutation to module-level server actions
- perf(admin): stream admin pages with server-loaded first data and skeletons
- feat(auth): add server action guards and lint rule for use-server modules
- perf(titles): use static titles on dynamic-segment pages so navigation is not blocked
- perf: read runtime config at request time
- perf(admin): stream the admin access check and root redirect
- perf(dashboard): stream the dashboard and tenant pages in sections
- perf(settings): cache global app settings in memory
- docs(openspec): propose streamed-dashboard-shell
- fix(charts): render empty chart placeholder and fade the chart in
- chore(grafana): update ekartoteka dashboard

## [0.8.12] - 2026-11-03

- feat(db): make connection pool size and timeout configurable
- refactor(apartments): drop redundant email filter for unassigned lookups
- perf(dashboard): aggregate charge totals and load charts on demand
- fix(deps): update dependency forwarded-parse to v2.2.0 (#846)
- style(openspec): format embedded SQL in archived design doc
- style(sql): format SQL with prettier-plugin-sql
- build(e2e): separate visual database and cover every admin page
- chore(deps): update dependency lucide-react to v1.66.0 (#845)

## [0.8.11] - 2026-11-03

- fix(auth): send a payload when refreshing the session after a password change
- chore: update openspec
- test(auth): cover the orphaned-session sign-out end to end
- fix(users): remove responsive padding from user dialogs
- ci: name the composite action file action.yaml
- docs(openspec): archive harden-session-lifecycle and sync the specs
- ci: split Test & Build into reusable workflows
- build(lint): drop the unarchived OpenSpec changes ESLint rule
- feat(next): set deploymentId from the DEPLOYMENT_ID build arg
- fix(auth): end orphaned sessions and navigate on the client
- fix(ui): keep admin user controls usable on mobile
- chore(next): remove obsolete useTypeScriptCli flag
- chore(deps): update dependency eslint to v10.14.0 (#841)

## [0.8.10] - 2026-11-02

- test(hoa): assert the logged load failure instead of leaking it to stderr
- test(nav): stop jsdom navigation noise from navbar links
- test: clear the remaining lint and React script-tag noise
- test(apartments): await the initial load before asserting URL updates
- test(logging): cover the enabled test-log destination
- docs(agents): document components, hooks, security and OpenSpec rules
- test(e2e): give the profile spec its own seeded user
- fix(test): keep pino exit hooks out of Vitest VM contexts
- feat(ui): animate alerts out before unmounting
- build(test): switch to the vmForks pool and share the ESLint instance
- refactor(components): rename the admin apartment card to avoid a name clash
- refactor(auth): lift reset-password and verify-email logic into hooks
- test: cover the untested query boundaries and import UI paths
- build(lint): require API routes to call the auth guard, not just import it
- fix(auth): store and match user emails in one canonical form
- feat: harden authentication follow-ups
- refactor(components): colocate route components and hooks by domain
- chore(deps): update dependency lucide-react to v1.65.0 (#839)
- chore(deps): lock file maintenance (#838)

## [0.8.9] - 2026-11-01

- build(lint): forbid unarchived openspec changes
- test(lint): split local rule tests into one file per rule
- refactor(app): split the import and register pages
- docs(openspec): archive the session and lint changes
- build(lint): enforce access helpers and forbid raw SQL
- refactor(auth): route access checks through shared predicates
- fix(auth): consume reset and verification tokens atomically
- fix(auth): force a password change for admin-created users
- fix(payments): replace history entry when switching payment year
- refactor(auth): centralise the approved-account check
- refactor(auth): use the sub claim for the user id
- refactor(types): type Session.user.role as UserRole
- fix(auth): resolve admin rights from the database
- refactor(users): fetch role, status and password flag in one query
- fix(api): read mustChangePassword from the database
- fix(auth): sign out when the session user no longer exists
- test(e2e): retry the HOA card check without waiting on a missing sentinel

## [0.8.8] - 2026-11-01

- docs(openspec): specify the lok date columns and reimport behaviour
- test(e2e): stabilise the auth and PDF specs
- refactor(admin): name the notices log and the shared dialog animation
- fix(admin): keep the HOA list cards inside the mobile viewport
- fix(dates): show stored UTC dates as calendar dates
- fix(import): split apartment, charge and payment files on any line ending
- refactor(import): report the year on errors and load payments once
- test(e2e): import one shared TEST06 fixture in both import specs
- feat(admin): show the owner period on the apartment page
- test(e2e): update stale admin visual baselines
- test(e2e): fix stale approve selectors, notice race and register screenshot
- test(e2e): select the test HOA by id and compare owner dates in UTC
- feat(import): list candidate credits and yearly totals for charge gaps
- test(fixtures): default apartment validFrom to a date
- style(admin): spread the HOA name and badge across the year grid row
- feat(import): state the difference when a charge gap matches settlements
- style(apartments): drop hover shadow from apartment and HOA cards
- feat(users): confirm bulk invitations in two steps
- docs(openspec): archive owner validity change and sync specs
- feat(import): group import errors and warnings by kind
- feat(import): track owner validity periods from lok.txt
- feat(admin): show year balances in the import validation results
- docs(openspec): specify year balance validation
- feat(import): validate year balances across imported years
- feat(admin): show HOA headers and footers in a dialog
- refactor(ui): replace alert dialog with dialog and popover primitives
- docs(openspec): specify page title rules
- feat(metadata): set a browser title on every page
- chore(deps): update dependency nodemailer to v10.3.1 (#834)
- chore(deps): update dependency nodemailer to v10.3.0 (#832)
- chore(deps): update dependency lucide-react to v1.64.0 (#831)

## [0.8.7] - 2026-11-01

- feat(payments): calculate monthly charges and balances from charge records (#830)
- chore(deps): update dependency @types/node to v26.6.6 (#828)
- chore(deps): update dependency @opentelemetry/semantic-conventions to v1.44.0 (#829)
- perf(users): use DB counts for apartment checks and unify data formatting (#827)
- chore(deps): update grafana/otel-lgtm docker tag to v0.39.0 (#826)

## [0.8.6] - 2026-10-31

- feat(dashboard): align tenant data cutoff with last charged month (#825)
- test: cover hooks, queries and import paths
- test(ui): cover sortable headers, users list and chart interactions
- fix(charts): keep tooltip inside chart on narrow screens
- chore(deps): update dependency lucide-react to v1.63.0 (#822)

## [0.8.5] - 2026-10-31

- fix(charges): show quantities with a Polish decimal comma
- test(e2e): expect Polish share format and re-record dashboard baselines
- docs(openspec): record review fixes in specs
- test(e2e): load scroll and name-sort test SQL from seed files
- test(dashboard): cover a previous month outside the history window
- fix(api): reject malformed settings JSON and parallelise the HOA financial summary
- fix(admin): avoid stale assignment options and refresh races in infinite lists
- fix(pdf): use the local date and keep same-label apartments of different HOAs apart
- fix(apartments): sort and display shares from a database ratio
- feat(import): accept suffixed and multiple txt files per kind
- feat(admin): add sortable table view and move list filtering to the database
- feat(admin): replace manual pagination with infinite scrolling
- feat: notice PDF and admin year grouping
- feat(dashboard): limit tenant history to an admin-configured window
- fix(import): ignore rounding-only decimal changes
- chore(deps): update semgrep/semgrep docker tag to v1.183.0 (#821)
- chore(deps): update pnpm to v12.16.1 (#818)

## [0.8.4] - 2026-10-30

- fix(admin): require double confirmation for inactive apartments
- refactor: share period, chart and balance helpers
- feat(dashboard): per-apartment balance and charge charts
- feat(import): warn about skipped records
- fix(import): skip cross-year check against a partial previous year
- fix(import): match cross-file charges by owner and apartment
- fix(payments): include opening balance in Razem totals
- chore: update openspec
- chore(deps): update pnpm to v12.16.0 (#816)

## [0.8.3] - 2026-10-30

- docs(readme): drop the performance and visual test sections (#814)
- perf: faster seeding, more payments and TypeScript k6 scripts (#813)
- test(perf): cover HOA drill-down, search and payment details (#812)
- perf(admin): paginate admin apartment lists
- feat(perf): seed production-sized dataset and vary k6 targets

## [0.8.2] - 2026-10-29

- test: raise coverage thresholds to 95%
- test(perf): ramp every scenario through load steps
- refactor: split long pages, modules and e2e specs
- fix: label icon buttons, check turnstile first and use the server year
- test: replace mock-only tests and share payment fixtures
- refactor: share UI helpers and DTO types across the app
- fix: correct polish plurals, admin credential checks and apartment sort
- refactor: share error message, admin check and app constants
- refactor: remove dead code and rename management components to kebab-case
- chore(deps): update dependency grafana/k6 to v2
- test(ui): cover remaining component branches
- refactor(charts): extract tooltip and axis formatters
- test(admin): cover users, management and import components
- test(api): cover validation, sorting and failure branches of routes
- test(lib): cover parser, importer, auth and utility edge cases
- test: measure coverage of all source files
- test(ui): cover verification banner, payments summary, layout and providers
- test: cover proxy, auth wiring, cron jobs, prisma client and fonts
- test(api): cover stats, turnstile config, verification and auth routes
- test(db): cover email verification, apartment and user queries
- test(otel): cover metrics, instrumentation and tracing helpers
- refactor: move page data shaping into tested modules
- test(perf): add k6 performance tests and CI job (#806)
- test: cover charges lists, payment year row and PDF buttons
- test(e2e): render visual snapshots with grayscale text antialiasing
- feat(ui): simplify charges lists and notifications card
- test(e2e): add visual regression tests and run E2E on mobile
- fix(dashboard): prevent horizontal overflow of long addresses on mobile

## [0.8.1] - 2026-10-28

- ci: bump version to v0.8.0
- fix(docker): run prisma generate with --liftoff-only
- chore(deps): update node.js to v26
- chore(deps): update node.js to v24.22.2 (#801)
- chore(deps): update node.js to v26 (#799)

## [0.8.0] - 2026-10-28

- fix(docker): run prisma generate with --liftoff-only
- chore(deps): update node.js to v26
- chore(deps): update node.js to v24.22.2 (#801)
- chore(deps): update node.js to v26 (#799)

## [0.7.10] - 2026-10-28

- chore(deps): pin dependencies (#793)
- chore(deps): update dependency @types/node to v26
- chore(deps): lock file maintenance (#798)
- chore(deps): pin dependencies (#796)
- refactor(renovate): extend shared preset
- chore(renovate): add minimumReleaseAge of 1 day (#792)
- chore(deps): update dependency lucide-react to v1.62.0 (#791)
- chore(deps): update dependency import-in-the-middle to v3.5.3 (#789)
- chore(deps): update grafana/otel-lgtm docker tag to v0.38.1 (#790)
- chore(deps): update nextjs monorepo to v16.4.3 (#788)
- chore(deps): update grafana/otel-lgtm docker tag to v0.38.0 (#787)
- chore(deps): update dependency dotenv to v18.0.9 (#786)
- chore(deps): update dependency nodemailer to v10.2.1 (#785)
- refactor: use next router instead of window.location for internal navigation
- ci: build docker image in parallel and cache lint results
- chore(deps): update pnpm to v12.15.0 (#784)
- chore(deps): update semgrep/semgrep docker tag to v1.182.1 (#782)

## [0.7.9] - 2026-10-21

- fix(docker): add forwarded-parse and run e2e against the Docker image (#781)
- chore(deps): update node.js to v24.22.1 (#777)
- chore(deps): update dependency nodemailer to v10.2.0 (#780)
- chore(deps): update dependency @marsidev/react-turnstile to v1.6.3 (#779)

## [0.7.8] - 2026-10-21

- chore(deps): update opentelemetry-js monorepo to v3
- chore(deps): update dependency vite to v8.3.5 (#775)
- chore(deps): update opentelemetry-js-contrib monorepo (#770)
- chore(deps): update dependency lucide-react to v1.61.0 (#776)
- chore(deps): update opentelemetry-js monorepo (#768)
- chore(deps): update semgrep/semgrep docker tag to v1.182.0 (#771)
- chore(deps): update dependency lucide-react to v1.60.0 (#767)
- chore(deps): update dependency nodemailer to v10.1.7 (#766)
- chore(deps): update dependency nodemailer to v10.1.6 (#765)
- chore(deps): update dependency lucide-react to v1.59.0 (#764)
- chore(deps): update pnpm to v12.14.0 (#763)
- chore(deps): update dependency nodemailer to v10.1.2 (#761)
- chore(deps): update dependency eslint to v10.13.0 (#762)
- chore(deps): update grafana/otel-lgtm docker tag to v0.37.0 (#760)
- chore(deps): update dependency lucide-react to v1.58.0 (#759)
- chore(deps): update opentelemetry-js-contrib monorepo (#758)
- chore(deps): update nextjs monorepo to v16.4.2 (#757)
- chore(deps): update dependency prisma to v7.10.1 (#756)
- chore(deps): update dependency @prisma/adapter-pg to v7.10.1 (#754)
- chore(deps): update dependency @prisma/client to v7.10.1 (#755)
- chore(deps): update vitest monorepo to v5.0.5 (#753)
- chore(deps): update dependency jsdom to v30.1.3 (#752)
- chore(deps): update node.js to v24.22.0 (#750)
- chore(deps): update semgrep/semgrep docker tag to v1.181.0 (#751)
- chore(deps): update nextjs monorepo to v16.4.1 (#748)
- chore(deps): update react monorepo to v19.3.1 (#749)
- chore(deps): update dependency dotenv to v18.0.8 (#747)
- chore(deps): update dependency @playwright/test to v1.64.1 (#746)
- chore(deps): update dependency lucide-react to v1.57.0 (#745)
- chore(deps): update dependency nodemailer to v10.1.1 (#744)
- chore(deps): update dependency eslint-plugin-prettier to v5.5.7 (#743)
- chore(deps): update dependency @testing-library/user-event to v14.6.8 (#741)
- chore(deps): update dependency lucide-react to v1.56.0 (#742)
- chore(deps): update radix-ui-primitives monorepo (#740)
- chore(deps): update vitest monorepo to v5.0.4 (#739)
- chore(deps): update radix-ui-primitives monorepo (#737)
- chore(deps): update dependency @marsidev/react-turnstile to v1.6.2 (#736)
- chore(deps): update pnpm to v12.11.2 (#735)
- chore(deps): update dependency nodemailer to v10.1.0 (#734)
- chore(deps): update dependency prettier to v3.9.10 (#732)
- chore(deps): update dependency lucide-react to v1.55.0 (#733)
- chore(deps): update dependency dotenv to v18.0.7 (#731)
- chore(deps): update dependency lucide-react to v1.54.0 (#729)
- chore(deps): update grafana/otel-lgtm docker tag to v0.36.0 (#730)
- chore(deps): update dependency vite to v8.3.4 (#728)
- chore(deps): update dependency lucide-react to v1.53.0 (#727)
- chore(deps): update semgrep/semgrep docker tag to v1.180.0 (#726)
- chore(deps): update dependency @playwright/test to v1.64.0 (#725)
- chore(deps): update dependency nodemailer to v10.0.16 (#723)
- chore(deps): update pnpm to v12.10.1 (#724)
- chore(deps): update opentelemetry-js-contrib monorepo (#722)
- chore(deps): update dependency dotenv to v18.0.6 (#721)
- chore(deps): update opentelemetry-js monorepo (#720)
- chore(deps): update nextjs monorepo to v16.4.0 (#719)
- chore(deps): update dependency vite to v8.3.3 (#718)
- chore(deps): update dependency nodemailer to v10.0.15 (#716)
- chore(deps): update radix-ui-primitives monorepo (#717)
- chore(deps): update dependency eslint-plugin-playwright to v2.12.1 (#715)
- chore(deps): update dependency @vitejs/plugin-react to v6.1.2 (#714)
- chore(deps): update dependency pino-pretty to v13.2.0 (#713)
- chore(deps): update dependency lucide-react to v1.52.0 (#712)
- chore(deps): update dependency jsdom to v30.1.2 (#711)
- chore(deps): update pnpm to v12.9.1 (#710)
- chore(deps): update dependency nodemailer to v10.0.14 (#709)
- chore(deps): update dependency lucide-react to v1.51.0 (#708)
- chore(deps): update dependency eslint to v10.12.0 (#707)
- chore(deps): update dependency pino to v10.4.0 (#706)
- chore(deps): update dependency lucide-react to v1.50.0 (#704)
- chore(deps): update grafana/otel-lgtm docker tag to v0.35.0 (#705)
- chore(deps): update dependency @types/node to v25.9.9 (#702)
- chore(deps): update semgrep/semgrep docker tag to v1.179.0 (#703)
- chore(deps): update dependency vite to v8.3.2 (#701)
- chore(deps): update nextjs monorepo to v16.3.8 (#700)
- chore(deps): update dependency dotenv to v18.0.5 (#698)
- chore(deps): update dependency import-in-the-middle to v3.5.2 (#699)
- chore(deps): update dependency pg to v8.23.1 (#696)
- chore(deps): update vitest monorepo to v5.0.3 (#697)
- chore(deps): update dependency nodemailer to v10.0.13 (#695)
- chore(deps): update dependency lucide-react to v1.49.0 (#694)
- chore(deps): update pnpm to v12.8.1 (#693)
- chore(deps): update nextjs monorepo to v16.3.7 (#692)
- chore(deps): update dependency nodemailer to v10.0.12 (#691)
- chore(deps): update dependency nodemailer to v10.0.11 (#690)
- chore(deps): update pnpm to v12.6.0 (#682)
- chore(deps): update dependency lint-staged to v17.6.0 (#689)
- chore(deps): update dependency dotenv to v18.0.4 (#688)
- chore(deps): update vitest monorepo to v5.0.2 (#686)
- chore(deps): update grafana/otel-lgtm docker tag to v0.34.0 (#687)
- chore(deps): update dependency vite to v8.3.1 (#685)
- chore(deps): update dependency lucide-react to v1.48.0 (#684)
- chore(deps): update semgrep/semgrep docker tag to v1.178.0 (#683)
- chore(deps): update dependency prettier to v3.9.9 (#681)
- chore(deps): update nextjs monorepo to v16.3.6 (#680)
- chore(deps): update dependency dotenv to v18.0.3 (#679)
- chore(deps): update dependency jsdom to v30.1.1 (#678)
- chore(deps): update dependency dotenv to v18.0.2 (#677)
- chore(deps): update dependency tsx to v4.23.15 (#676)
- chore(deps): update dependency tsx to v4.23.14 (#675)
- chore(deps): update pnpm to v12.5.1 (#674)
- chore(deps): update dependency jsdom to v30.1.0 (#665)
- chore(deps): update dependency dotenv to v18.0.1 (#672)
- chore(deps): update dependency @types/node to v25.9.8 (#671)
- chore(deps): update dependency eslint to v10.11.0 (#670)
- chore(deps): update grafana/otel-lgtm docker tag to v0.33.1 (#669)
- chore(deps): update dependency dotenv to v18
- chore(deps): update dependency prettier to v3.9.8 (#667)
- chore(deps): update dependency lucide-react to v1.47.0 (#666)
- chore(deps): update dependency prettier to v3.9.7 (#664)
- chore(deps): update dependency @types/nodemailer to v8.0.2 (#663)
- chore(deps): update dependency @types/node to v25.9.7 (#662)
- chore(deps): update pnpm to v12.4.2 (#660)
- chore(deps): update vitest monorepo to v5.0.1 (#661)
- chore(deps): update dependency nodemailer to v10.0.10 (#659)
- chore(deps): update dependency eslint-plugin-playwright to v2.12.0 (#657)
- chore(deps): update dependency lucide-react to v1.46.0 (#658)
- chore(deps): update dependency tailwind-merge to v3.7.0 (#656)
- chore(deps): update dependency nodemailer to v10.0.9 (#655)
- chore(deps): update pnpm to v12.4.1 (#654)
- chore(deps): update nextjs monorepo to v16.3.5 (#650)
- chore(deps): update grafana/otel-lgtm docker tag to v0.33.0 (#653)
- chore(deps): update dependency lucide-react to v1.45.0 (#652)
- chore(deps): update dependency nodemailer to v10.0.8 (#651)
- chore(deps): update dependency nodemailer to v10.0.7 (#649)
- chore(deps): update dependency import-in-the-middle to v3.5.1 (#647)
- chore(deps): update dependency nodemailer to v10.0.6 (#648)
- chore(deps): update node.js to v24.21.0
- chore(deps): update semgrep/semgrep docker tag to v1.177.0 (#646)
- chore(deps): update dependency lint-staged to v17.5.1 (#644)
- chore(deps): update dependency vite to v8.3.0 (#645)
- chore(deps): update dependency lucide-react to v1.44.0 (#643)
- chore(deps): update dependency nodemailer to v10.0.3 (#642)
- chore(deps): update dependency nodemailer to v10.0.2 (#640)
- chore(deps): update dependency @types/node to v25.9.6 (#639)
- chore(deps): update react monorepo to v19.3.0 (#638)
- chore(deps): update node.js to v24.21.0 (#637)
- chore(deps): update dependency import-in-the-middle to v3.5.0 (#636)
- chore(deps): update dependency lucide-react to v1.43.0 (#635)
- chore(deps): update dependency lucide-react to v1.42.0 (#634)
- chore(deps): update dependency nodemailer to v10.0.1 (#633)
- chore(deps): update pnpm to v12
- chore(deps): update dependency lint-staged to v17.5.0 (#631)
- chore(deps): update dependency @playwright/test to v1.63.0 (#630)
- chore(deps): update dependency nodemailer to v10
- chore(deps): update semgrep/semgrep docker tag to v1.176.1 (#629)
- chore(deps): update dependency eslint to v10.10.0 (#627)
- chore(deps): update dependency lucide-react to v1.41.0 (#626)
- chore(deps): update grafana/otel-lgtm docker tag to v0.32.1 (#625)
- chore(deps): update dependency @eslint/compat to v2.1.1 (#624)
- chore(deps): update vitest monorepo to v5
- chore(deps): update dependency @types/react-dom to v19.2.7 (#621)
- chore(deps): update dependency lucide-react to v1.40.0 (#622)
- chore(deps): update dependency @testing-library/user-event to v14.6.7 (#620)
- chore(deps): update dependency nodemailer to v9.1.1 (#618)
- chore(deps): update semgrep/semgrep docker tag to v1.176.0 (#619)
- chore(deps): update dependency lucide-react to v1.39.0 (#617)
- chore(deps): update pnpm to v11.25.0 (#616)
- chore(deps): update opentelemetry-js-contrib monorepo (#615)
- chore(deps): update nextjs monorepo to v16.3.4 (#614)
- chore(deps): update opentelemetry-js monorepo (#613)
- chore(deps): update dependency nodemailer to v9.1.0 (#612)
- chore(deps): update dependency lucide-react to v1.38.0 (#611)
- chore(deps): update dependency import-in-the-middle to v3.4.0 (#610)
- chore(deps): update dependency tsx to v4.23.13 (#609)
- chore(deps): update dependency lucide-react to v1.37.0 (#608)

## [0.7.7] - 2026-08-29

- chore(deps): update node.js to v24.20.0
- chore(deps): update grafana/otel-lgtm docker tag to v0.32.0 (#607)
- chore(deps): update dependency lucide-react to v1.35.0 (#606)
- chore(deps): update dependency @vitejs/plugin-react to v6.1.1 (#605)
- chore(deps): update dependency @react-pdf/renderer to v4.9.0 (#603)
- chore(deps): update dependency nodemailer to v9.0.6 (#602)
- chore(deps): update dependency @testing-library/react to v16.3.3 (#601)
- chore(deps): update dependency lint-staged to v17.4.1 (#600)
- chore(deps): update dependency @marsidev/react-turnstile to v1.6.1 (#599)
- chore(deps): update semgrep/semgrep docker tag to v1.175.0 (#598)
- chore(deps): update node.js to v24.20.0 (#597)
- chore(deps): update nextjs monorepo to v16.3.3 (#596)
- chore(deps): update pnpm to v11.24.0 (#595)
- chore(deps): update dependency prisma to v7.10.0 (#594)
- chore(deps): update dependency @prisma/client to v7.10.0 (#593)
- chore(deps): update dependency @prisma/adapter-pg to v7.10.0 (#592)
- chore(deps): update dependency eslint to v10.9.1 (#591)
- chore(deps): update dependency lucide-react to v1.34.0 (#590)
- chore(deps): update dependency @react-pdf/renderer to v4.8.1 (#589)
- chore(deps): update dependency @react-pdf/renderer to v4.8.0 (#588)
- chore(deps): update dependency @types/react-dom to v19.2.5 (#587)
- chore(deps): update pnpm to v11.23.0 (#586)
- chore(deps): update dependency @react-pdf/renderer to v4.7.0 (#585)
- chore(deps): update dependency @testing-library/user-event to v14.6.6 (#584)
- chore(deps): update dependency eslint to v10.9.0 (#583)
- chore(deps): update grafana/otel-lgtm docker tag to v0.31.0 (#582)
- chore(deps): update nextjs monorepo to v16.3.2 (#581)
- chore(deps): update semgrep/semgrep docker tag to v1.174.0 (#580)
- chore(deps): update dependency vite to v8.2.2 (#579)
- chore(deps): update dependency @vitejs/plugin-react to v6.1.0 (#578)
- chore(deps): update dependency lucide-react to v1.33.0 (#577)
- chore(deps): update vitest monorepo to v4.1.11 (#576)
- chore(deps): update dependency lucide-react to v1.32.0 (#575)
- chore(deps): update dependency @testing-library/user-event to v14.6.5 (#574)
- chore(deps): update dependency @types/pg to v8.23.1 (#573)
- chore(deps): update dependency @types/pg to v8.23.0 (#572)
- chore(deps): update pnpm to v11.22.0 (#571)
- chore(deps): update dependency @react-pdf/renderer to v4.6.1 (#569)
- chore(deps): update grafana/otel-lgtm docker tag to v0.30.2 (#570)
- chore(deps): update nextjs monorepo to v16.3.1 (#568)
- chore(deps): update postgres docker tag to v18.6 (#567)
- chore(deps): update semgrep/semgrep docker tag to v1.173.0 (#566)
- chore(deps): update dependency @testing-library/user-event to v14.6.4 (#565)
- chore(deps): update dependency @marsidev/react-turnstile to v1.6.0 (#564)
- chore(deps): update dependency tsx to v4.23.12 (#563)
- chore(deps): update dependency @testing-library/jest-dom to v7.0.1 (#562)
- chore(deps): update pnpm to v11.21.0 (#561)
- chore(deps): update dependency lucide-react to v1.31.0 (#560)
- chore(deps): update dependency @react-pdf/renderer to v4.6.0 (#559)
- chore(deps): update dependency pg to v8.23.0 (#558)
- chore(deps): update dependency eslint to v10.8.1 (#557)
- chore(deps): update dependency @types/pg to v8.21.0 (#556)
- chore(deps): update dependency tsx to v4.23.11 (#555)
- chore(deps): update dependency lucide-react to v1.30.0 (#554)
- chore(deps): update dependency nodemailer to v9.0.5 (#552)
- chore(deps): update grafana/otel-lgtm docker tag to v0.30.1 (#553)
- chore(deps): update dependency tsx to v4.23.10 (#551)
- chore(deps): update dependency vite to v8.2.1 (#550)
- chore(deps): update dependency lucide-react to v1.29.0 (#549)
- chore(deps): update dependency tsx to v4.23.9 (#548)
- chore(deps): update dependency tsx to v4.23.8 (#547)
- chore(deps): update dependency tsx to v4.23.7 (#546)
- chore(deps): update dependency @marsidev/react-turnstile to v1.5.5 (#545)
- chore(deps): update dependency tsx to v4.23.6 (#544)
- chore(deps): update dependency @types/pg to v8.20.4 (#543)
- chore(deps): update nextjs monorepo to v16.3.0 (#539)
- chore(deps): update node.js to v24.19.0
- chore(deps): update dependency nodemailer to v9.0.4 (#542)
- chore(deps): update dependency @testing-library/user-event to v14.6.3 (#541)
- chore(deps): update pnpm to v11.20.0 (#538)
- chore(deps): update node.js to v24.19.0 (#537)
- chore(deps): update dependency tsx to v4.23.5 (#536)
- chore(deps): update node.js to v24.18.1
- chore(deps): update dependency tsx to v4.23.4 (#535)
- chore(deps): update dependency @types/pg to v8.20.3 (#534)
- chore(deps): update dependency import-in-the-middle to v3.3.3 (#533)
- chore(deps): update dependency @types/pg to v8.20.2 (#532)
- chore(deps): update dependency @types/pg to v8.20.1 (#531)
- chore(deps): update grafana/otel-lgtm docker tag to v0.30.0 (#530)
- chore(deps): update dependency lint-staged to v17.3.0 (#529)
- chore(deps): update react monorepo (#528)
- chore(deps): update dependency @playwright/test to v1.62.1 (#526)
- chore(deps): update dependency vite to v8.2.0 (#525)
- chore(deps): update dependency @vitejs/plugin-react to v6.0.5 (#524)
- chore(deps): update dependency lucide-react to v1.28.0 (#523)
- chore(deps): update node.js to v24.18.1 (#522)
- chore(deps): update pnpm to v11.18.0 (#521)
- chore(deps): update dependency jsdom to v30.0.1 (#520)
- fix: add @typescript/typescript6
- chore(deps): update dependency typescript to v7
- chore(deps): update semgrep/semgrep docker tag to v1.172.0 (#519)
- chore(deps): update prisma monorepo to v7.9.1 (#518)
- chore(deps): update dependency @marsidev/react-turnstile to v1.5.4 (#517)
- chore(deps): update dependency jsdom to v30
- chore(deps): update dependency eslint-plugin-playwright to v2.11.0 (#515)
- chore(deps): update dependency lucide-react to v1.27.0 (#514)
- chore(deps): update nextjs monorepo to v16.2.12 (#513)
- chore(deps): update dependency recharts to v3.10.1 (#512)
- chore(deps): update radix-ui-primitives monorepo (#511)
- chore(deps): update dependency @playwright/test to v1.62.0 (#510)
- chore(deps): update dependency eslint to v10.8.0 (#509)
- chore(deps): update radix-ui-primitives monorepo (#508)
- chore(deps): update grafana/otel-lgtm docker tag to v0.29.2 (#507)
- chore(deps): update opentelemetry-js-contrib monorepo (#506)
- chore(deps): update pnpm to v11.17.0 (#505)
- chore(deps): update dependency lint-staged to v17.2.0 (#504)
- chore(deps): update dependency lucide-react to v1.26.0 (#503)

## [0.7.6] - 2026-07-23

- chore: pin patch pnpm version in release workflow
- chore(deps): update radix-ui-primitives monorepo and remove forwardRef from UI components
- chore(deps): update semgrep/semgrep docker tag to v1.171.0 (#502)
- chore(deps): update pnpm to v11.16.0 (#500)
- chore(deps): update react monorepo to v19.2.8 (#499)
- chore(deps): update dependency lint-staged to v17.1.1 (#496)
- chore(deps): update dependency @vitejs/plugin-react to v6.0.4 (#495)
- chore(deps): update semgrep/semgrep docker tag to v1.170.1 (#494)
- chore(deps): update opentelemetry-js monorepo (#493)
- chore(deps): update nextjs monorepo to v16.2.11 (#492)
- chore(deps): update dependency prettier to v3.9.6 (#489)
- chore(deps): update dependency next-auth to v5.0.0-beta.32 (#487)
- chore(deps): update dependency recharts to v3.10.0 (#488)
- chore(deps): update dependency @testing-library/jest-dom to v7
- chore(deps): update dependency import-in-the-middle to v3.3.2 (#486)
- chore(deps): update dependency @auth/prisma-adapter to v2.11.3 (#485)
- chore(deps): update prisma monorepo to v7.9.0 (#483)
- chore(deps): update radix-ui-primitives monorepo (#482)
- chore(deps): update pnpm to v11.15.1 (#481)
- chore(deps): update pnpm to v11.15.0 (#480)
- chore(deps): update dependency lint-staged to v17.1.0 (#479)
- chore(deps): update pnpm to v11.14.0 (#478)
- chore(deps): update grafana/otel-lgtm docker tag to v0.29.1 (#477)
- chore(deps): update dependency eslint-plugin-simple-import-sort to v14
- chore(deps): update dependency lucide-react to v1.25.0 (#476)
- chore(deps): update tailwindcss monorepo to v4.3.3 (#474)
- chore(deps): update dependency vite to v8.1.5 (#473)
- chore(deps): update pnpm to v11.13.1 (#472)
- chore(deps): update semgrep/semgrep docker tag to v1.170.0 (#471)
- chore(deps): update actions/setup-node action to v7
- chore(deps): update pnpm to v11.12.0 (#468)
- chore(deps): update grafana/otel-lgtm docker tag to v0.29.0 (#469)
- chore(deps): update dependency tsx to v4.23.1 (#467)
- chore: update dockerfile
- chore: add .node-version
- chore: pin versions
- chore(deps): update dependency eslint to v10.7.0 (#466)
- chore(deps): update dependency @opentelemetry/semantic-conventions to v1.43.0 (#465)
- chore(deps): update dependency prettier to v3.9.5 (#464)
- chore(deps): update dependency lucide-react to v1.24.0 (#463)
- chore(deps): update dependency vite to v8.1.4 (#462)
- chore(deps): update semgrep/semgrep docker tag to v1.169.0 (#461)
- chore(deps): update dependency @types/node to v25.9.5 (#459)
- chore(deps): update dependency import-in-the-middle to v3.3.1 (#458)
- chore(deps): update radix-ui-primitives monorepo (#457)
- chore(deps): update dependency @opentelemetry/semantic-conventions to v1.42.0 (#456)
- chore(deps): update vitest monorepo to v4.1.10 (#455)
- chore(deps): update dependency eslint-plugin-playwright to v2.10.5 (#454)
- chore(deps): update dependency node-cron to v4.6.0 (#453)

## [0.7.5] - 2026-07-05

- refactor: small cleanup
- feat: improve data import and display
- chore: add more opencode skills
- chore: update openspec
- chore(deps): update dependency prettier to v3.9.4 (#450)
- chore(deps): update dependency tsx to v4.23.0 (#451)
- chore(deps): update dependency lucide-react to v1.23.0 (#449)
- chore(deps): update dependency eslint to v10.6.0 (#447)
- chore(deps): update dependency import-in-the-middle to v3.3.0 (#448)
- chore(deps): update opentelemetry-js monorepo (#437)
- chore(deps): update tailwindcss monorepo to v4.3.2 (#446)
- chore(deps): update radix-ui-primitives monorepo (#445)
- chore(deps): update nextjs monorepo to v16.2.10 (#436)
- chore(deps): update dependency vite to v8.1.3 (#444)
- chore(deps): update dependency recharts to v3.9.2 (#443)
- chore(deps): update opentelemetry-js-contrib monorepo (#438)
- chore(deps): update dependency recharts to v3.9.1 (#442)
- chore(deps): update dependency nodemailer to v9.0.3 (#441)
- chore(deps): update dependency iconv-lite to v0.7.3 (#440)
- chore(deps): update dependency @playwright/test to v1.61.1 (#439)
- chore(deps): update node.js to v24.18.0 (#434)
- chore(deps): update semgrep/semgrep docker tag to v1.168.0 (#435)
- chore(deps): update dependency vite to v8.1.0 (#433)
- chore(deps): update dependency recharts to v3.9.0 (#432)
- chore(deps): update dependency @vitejs/plugin-react to v6.0.3 (#431)
- chore(deps): update dependency import-in-the-middle to v3.2.0 (#430)
- chore(deps): update dependency node-cron to v4.5.0 (#429)
- chore(deps): update dependency lint-staged to v17.0.8 (#428)

## [0.7.4] - 2026-06-19

- chore(deps): update react monorepo (#427)
- chore(deps): update eslint to v10
- chore(deps): update dependency @types/node to v25.9.4 (#423)
- chore(deps): update dependency pg to v8.22.0 (#422)
- chore(deps): update actions/checkout action to v7
- chore(deps): update node.js to v24.17.0 (#420)
- chore(deps): update lucide monorepo to v1.21.0 (#419)
- chore(deps): update dependency node-cron to v4.4.1 (#418)
- chore(deps): update dependency node-cron to v4.4.0 (#417)
- chore(deps): update dependency node-cron to v4.3.0 (#416)
- chore(deps): update dependency import-in-the-middle to v3.1.0 (#415)
- chore(deps): update dependency nodemailer to v9.0.1 (#414)
- chore: set minimumReleaseAge to 0
- chore: disable minimumReleaseAgeStrict option
- chore(deps): update semgrep/semgrep docker tag to v1.167.0 (#413)
- chore(deps): update lucide monorepo to v1.20.0 (#412)
- chore(deps): update dependency nodemailer to v9
- chore(deps): update playwright monorepo to v1.61.0 (#409)
- chore(deps): update vitest monorepo to v4.1.9 (#408)
- chore(deps): update radix-ui-primitives monorepo (#407)
- chore(deps): update opentelemetry-js-contrib monorepo (#402)
- chore(deps): update opentelemetry-js monorepo (#401)
- chore(deps): update lucide monorepo to v1.18.0 (#405)
- chore(deps): update tailwindcss monorepo to v4.3.1 (#404)
- chore(deps): update semgrep/semgrep docker tag to v1.166.0 (#403)
- chore(deps): update dependency nodemailer to v8.0.11 (#400)
- chore(deps): update dependency @types/node to v25.9.3 (#399)
- chore(deps): update nextjs monorepo to v16.2.9 (#398)
- chore(deps): update dependency prettier to v3.8.4 (#397)
- chore(deps): update dependency import-in-the-middle to v3.0.2 (#396)
- chore(deps): update dependency @marsidev/react-turnstile to v1.5.3 (#395)
- chore(deps): update radix-ui-primitives monorepo (#394)
- chore(deps): update react monorepo to v19.2.17 (#393)
- chore(deps): update dependency @types/node to v25.9.2 (#392)
- chore(deps): update semgrep/semgrep docker tag to v1.165.0 (#391)
- chore(deps): update vitest monorepo to v4.1.8 (#390)
- chore(deps): update react monorepo (#389)
- chore(deps): update nextjs monorepo to v16.2.7 (#388)
- chore(deps): update dependency vite to v8.0.15 (#387)
- chore(deps): update dependency lint-staged to v17.0.6 (#385)
- chore(deps): update dependency tsx to v4.22.4 (#386)
- chore(deps): update dependency nodemailer to v8.0.10 (#384)
- chore(deps): update dependency lucide-react to v1.17.0 (#382)
- chore(deps): update dependency eslint-plugin-prettier to v5.5.6 (#383)
- chore: set explicit pnpm minimumReleaseAge
- chore(deps): update dependency nodemailer to v8.0.9 (#380)
- chore(deps): update semgrep/semgrep docker tag to v1.164.0 (#381)
- fix: docker entrypoint prisma migration
- chore: move recharts to dev dependencies

## [0.7.3] - 2026-05-26

- fix: release version workflow
- chore(deps): update vitest monorepo to v4.1.7 (#378)
- chore(deps): update dependency tsx to v4.22.2 (#368)
- chore(deps): update node.js to v24.16.0 (#379)
- chore(deps): update dependency pg to v8.21.0 (#367)
- chore(deps): update dependency nodemailer to v8.0.8 (#376)
- chore(deps): update dependency vite to v8.0.14 (#377)
- chore(deps): update dependency @types/node to v25.9.0 (#365)
- chore(deps): update dependency eslint-plugin-playwright to v2.10.4 (#375)
- chore(deps): update dependency @types/react to v19.2.15 (#374)
- chore(deps): update opentelemetry-js-contrib monorepo (#371)
- chore(deps): update opentelemetry-js monorepo (#370)
- chore(deps): update postgres docker tag to v18.4 (#372)
- chore(deps): update semgrep/semgrep docker tag to v1.163.0 (#373)
- chore(deps): update dependency lucide-react to v1.16.0 (#366)
- chore(deps): update grafana/otel-lgtm docker tag to v0.28.0 (#369)
- chore(deps): update vitest monorepo to v4.1.6 (#363)
- chore(deps): update dependency @playwright/test to v1.60.0 (#364)
- chore(deps): update dependency lint-staged to v17.0.5 (#361)
- chore(deps): update dependency eslint-plugin-playwright to v2.10.3 (#360)
- chore(deps): update dependency vite to v8.0.13 (#362)
- chore(deps): update dependency @vitejs/plugin-react to v6.0.2 (#359)
- fix: docker volume path
- chore(deps): update dependency tailwind-merge to v3.6.0
- chore(deps): update dependency vite to v8.0.12 (#358)
- chore(deps): update tailwindcss monorepo to v4.3.0 (#357)
- chore(deps): update dependency lint-staged to v17.0.4 (#354)
- chore(deps): update semgrep/semgrep docker tag to v1.162.0 (#355)
- chore(deps): update dependency lint-staged to v17
- chore(deps): update nextjs monorepo to v16.2.6 (#352)
- chore(deps): update dependency tailwind-merge to v3.6.0 (#353)
- chore(deps): update dependency @types/node to v25.6.2 (#350)
- chore(deps): update grafana/otel-lgtm docker tag to v0.27.1 (#351)
- chore(deps): update dependency vite to v8.0.11 (#349)
- chore(deps): update opentelemetry-js monorepo to ^0.217.0 (#347)
- chore(deps): update nextjs monorepo to v16.2.5 (#345)
- chore(deps): update opentelemetry-js-contrib monorepo (#348)
- chore(deps): update react monorepo to v19.2.6 (#346)
- chore(deps): update dependency @marsidev/react-turnstile to v1.5.2 (#343)
- chore(deps): update grafana/otel-lgtm docker tag to v0.27.0 (#342)

## [0.7.2] - 2026-05-01

- fix: import process db operations performance

## [0.7.1] - 2026-04-30

- fix: test coverage
- feat: add charts
- feat: add support for non-calculated sums
- chore: update openspec
- chore(deps): update dependency jsdom to v29.1.1 (#339)
- chore(deps): update opentelemetry-js-contrib monorepo (#338)
- chore(deps): update opentelemetry-js monorepo (#337)
- chore(deps): update dependency lucide-react to v1.14.0 (#336)
- chore(deps): update dependency lucide-react to v1.12.0 (#335)
- chore(deps): update dependency nodemailer to v8.0.7 (#334)
- chore(deps): update dependency jsdom to v29.1.0 (#333)
- chore(deps): update dependency @marsidev/react-turnstile to v1.5.1 (#332)
- chore(deps): update dependency lucide-react to v1.11.0 (#331)
- chore(deps): update dependency nodemailer to v8.0.6 (#330)
- chore(deps): update grafana/otel-lgtm docker tag to v0.26.0 (#329)
- chore(deps): update dependency lucide-react to v1.9.0 (#328)
- chore(deps): update dependency vite to v8.0.10 (#327)
- chore(deps): update semgrep/semgrep docker tag to v1.161.0 (#326)
- chore(deps): update prisma monorepo to v7.8.0 (#325)
- chore(deps): update aquasecurity/trivy-action action to v0.36.0 (#324)
- chore(deps): update tailwindcss monorepo to v4.2.4 (#322)
- chore(deps): update vitest monorepo to v4.1.5 (#323)
- chore(deps): update tailwindcss monorepo to v4.2.3 (#321)
- chore(deps): update dependency eslint-plugin-playwright to v2.10.2 (#319)
- chore(deps): update dependency vite to v8.0.9 (#320)
- chore(deps): update opentelemetry-js-contrib monorepo (#318)
- chore(deps): update opentelemetry-js monorepo (#317)
- chore(deps): update grafana/otel-lgtm docker tag to v0.25.0 (#316)
- chore(deps): update dependency typescript to v6.0.3 (#315)
- chore(deps): update node.js to v24.15.0 (#313)
- chore(deps): update semgrep/semgrep docker tag to v1.160.0 (#314)
- chore(deps): update dependency @react-pdf/renderer to v4.5.1 (#312)
- chore(deps): update nextjs monorepo to v16.2.4 (#311)
- chore(deps): update grafana/otel-lgtm docker tag to v0.24.1 (#310)
- chore(deps): update dependency prettier to v3.8.3 (#309)
- chore(deps): update dependency @auth/prisma-adapter to v2.11.2 (#307)
- chore(deps): update dependency next-auth to v5.0.0-beta.31 (#308)
- chore(deps): update dependency dotenv to v17.4.2 (#306)
- chore(deps): update pnpm/action-setup action to v6
- chore(deps): update dependency @react-pdf/renderer to v4.4.1 (#303)
- chore(deps): update semgrep/semgrep docker tag to v1.159.0 (#304)
- chore(deps): update grafana/otel-lgtm docker tag to v0.24.0 (#302)
- chore(deps): update semgrep/semgrep docker tag to v1.158.0 (#301)
- chore(deps): update dependency @types/node to v25.6.0 (#300)
- chore(deps): update dependency prettier to v3.8.2 (#299)
- chore(deps): update vitest monorepo to v4.1.4 (#297)
- chore(deps): update dependency lucide-react to v1.8.0 (#298)
- chore(deps): update dependency vite to v8.0.8 (#296)
- chore(deps): update nextjs monorepo to v16.2.3 (#294)
- chore(deps): update react monorepo to v19.2.5 (#295)
- chore(deps): update dependency import-in-the-middle to v3.0.1 (#293)
- chore(deps): update prisma monorepo to v7.7.0 (#292)
- chore(deps): update dependency vite to v8.0.7 (#291)
- chore(deps): update dependency nodemailer to v8.0.5 (#290)
- chore(deps): update dependency vite to v8.0.6 (#289)
- chore(deps): update vitest monorepo to v4.1.3 (#288)
- chore(deps): update dependency jsdom to v29.0.2 (#287)

## [0.7.0] - 2026-04-07

- test: improve unit test coverage across key business logic files
- docs: update openspec
- feat: general improvements
- chore(deps): update dependency @react-pdf/renderer to v4.4.0 (#286)
- chore(deps): update dependency eslint-plugin-simple-import-sort to v13

## [0.6.4] - 2026-04-06

- fix: stale email confirmation

## [0.6.3] - 2026-04-06

- fix(auth,csp): include turnstile origins in CSP and propagate emailVerified in session
- chore(deps): update dependency vite to v8.0.5 (#281)

## [0.6.2] - 2026-04-06

- refactor: jwt token structure
- refactor: use shared month names from utils
- chore(deps): update dependency vite to v8.0.4 (#278)
- chore(deps): update dependency dotenv to v17.4.1 (#277)

## [0.6.1] - 2026-04-05

- feat: add assign existing apartments view
- fix: mobile support
- fix: csp headers

## [0.6.0] - 2026-04-05

- fix: minor security issues
- feat: add basic pdf export
- feat: add automated user creation
- chore(deps): update dependency @types/nodemailer to v8
- docs: add testing spec
- chore(deps): update node.js to v24.14.1 (#273)
- chore: change node docker image tag to 24.14.0-alpine
- chore: update license information and program description
- docs: add existing specs

## [0.5.23] - 2026-04-03

- chore: onboard openspec
- chore(deps): update dependency @types/node to v25.5.2 (#272)
- chore(deps): update dependency @types/node to v25.5.1 (#270)
- chore(deps): update grafana/otel-lgtm docker tag to v0.23.0 (#271)
- chore(deps): update dependency dotenv to v17.4.0 (#269)
- chore(deps): update dependency @playwright/test to v1.59.1 (#268)
- chore(deps): update dependency @playwright/test to v1.59.0 (#266)
- chore(deps): update semgrep/semgrep docker tag to v1.157.0 (#267)
- chore(deps): update nextjs monorepo to v16.2.2 (#265)
- chore(deps): update dependency @marsidev/react-turnstile to v1.5.0 (#264)
- chore(deps): update prisma monorepo to v7.6.0 (#263)
- chore(deps): update grafana/otel-lgtm docker tag to v0.22.1 (#262)
- chore(deps): update vitest monorepo to v4.1.2 (#261)
- chore(deps): update dependency vite to v8.0.3 (#260)
- chore(deps): update opentelemetry-js-contrib monorepo (#259)
- chore(deps): update dependency lucide-react to v1.7.0 (#258)
- chore(deps): update opentelemetry-js monorepo (#257)
- chore(deps): update dependency nodemailer to v8.0.4 (#256)
- chore(deps): update dependency lucide-react to v1.6.0 (#255)
- chore(deps): update dependency typescript to v6
- chore(deps): update dependency lucide-react to v1
- chore(deps): update vitest monorepo to v4.1.1 (#252)
- chore(deps): update dependency vite to v8.0.2 (#251)
- chore(deps): update dependency @types/pg to v8.20.0 (#250)
- chore(deps): update nextjs monorepo to v16.2.1 (#249)
- chore(deps): update grafana/otel-lgtm docker tag to v0.22.0 (#248)
- chore(deps): update dependency jsdom to v29.0.1 (#247)
- chore(deps): update dependency vite to v8.0.1 (#246)
- chore(deps): update nextjs monorepo to v16.2.0 (#245)
- chore: add AGENTS.md
- chore(deps): update tailwindcss monorepo to v4.2.2 (#244)
- chore(deps): update dependency eslint-plugin-playwright to v2.10.1 (#243)
- chore(deps): update dependency nodemailer to v8.0.3 (#242)
- chore(deps): update semgrep/semgrep docker tag to v1.156.0 (#241)
- chore(deps): update pnpm/action-setup action to v5
- chore(deps): update nextjs monorepo to v16.1.7 (#239)
- chore(deps): update dependency jsdom to v29
- chore(deps): update dependency eslint-plugin-playwright to v2.10.0 (#237)
- chore(deps): update dependency lint-staged to v16.4.0 (#236)
- chore(deps): update dependency @vitejs/plugin-react to v6.0.1 (#234)
- chore(deps): update grafana/otel-lgtm docker tag to v0.21.0 (#235)

## [0.5.22] - 2026-03-12

- chore(deps): update dependency vite to v8 and @vitejs/plugin-react to v6
- chore(deps): update vitest monorepo to v4.1.0 (#229)
- chore(deps): update dependency @vitejs/plugin-react to v5.2.0 (#231)
- chore(deps): update dependency @types/node to v25.5.0 (#230)
- chore(deps): update semgrep/semgrep docker tag to v1.155.0 (#228)
- chore(deps): update prisma monorepo to v7.5.0 (#227)
- chore(deps): update dependency lint-staged to v16.3.3 (#226)
- chore(deps): update dependency @types/node to v25.4.0 (#225)
- chore(deps): update dependency nodemailer to v8.0.2 (#224)
- chore(deps): update aquasecurity/trivy-action action to v0.35.0 (#223)
- chore(deps): update dependency eslint to v9.39.4 (#222)
- chore(deps): update grafana/otel-lgtm docker tag to v0.20.0 (#221)
- chore(deps): update docker/build-push-action action to v7
- chore(deps): update dependency @types/node to v25.3.5 (#220)
- chore(deps): update dependency @types/node to v25.3.4 (#218)
- chore(deps): update docker/metadata-action action to v6
- chore(deps): update docker/login-action action to v4
- chore(deps): update docker/setup-buildx-action action to v4
- chore(deps): update dependency pg to v8.20.0 (#215)
- chore(deps): update opentelemetry-js-contrib monorepo (#213)
- chore(deps): update semgrep/semgrep docker tag to v1.154.0 (#214)
- chore(deps): update dependency lucide-react to ^0.577.0 (#211)
- chore(deps): update opentelemetry-js monorepo (#210)
- chore(deps): update dependency lint-staged to v16.3.2 (#209)
- chore(deps): update actions/upload-artifact action to v7
- chore(deps): update aquasecurity/trivy-action action to v0.34.2 (#208)
- chore(deps): update dependency lucide-react to ^0.576.0 (#207)
- chore(deps): update dependency eslint-plugin-playwright to v2.9.0 (#206)
- chore(deps): update dependency lint-staged to v16.3.1 (#205)
- chore(deps): update dependency @types/node to v25.3.3 (#204)
- chore(deps): update dependency @types/pg to v8.18.0 (#203)
- chore(deps): update dependency lint-staged to v16.3.0 (#202)
- chore(deps): update semgrep/semgrep docker tag to v1.153.1 (#201)
- chore(deps): update prisma monorepo to v7.4.2 (#200)
- chore(deps): update dependency eslint-plugin-playwright to v2.8.0 (#199)
- chore(deps): update grafana/otel-lgtm docker tag to v0.19.1 (#198)
- chore(deps): update postgres docker tag to v18.3 (#196)
- chore(deps): update dependency @types/node to v25.3.2 (#195)
- chore(deps): update dependency @opentelemetry/semantic-conventions to v1.40.0 (#194)
- chore(deps): update dependency @types/node to v25.3.1 (#192)
- chore(deps): update node.js to v24.14.0 (#190)
- chore(deps): update semgrep/semgrep docker tag to v1.153.0 (#193)
- chore(deps): update dependency pg to v8.19.0 (#191)
- chore: change postgres docker tag to 18.2-alpine
- chore(deps): update tailwindcss monorepo to v4.2.1 (#189)
- chore(deps): update dependency eslint-plugin-playwright to v2.7.1 (#188)
- chore(deps): update aquasecurity/trivy-action action to v0.34.1 (#187)
- chore(deps): update dependency @types/nodemailer to v7.0.11 (#186)
- chore(deps): update dependency eslint to v9.39.3 (#185)
- chore(deps): update grafana/otel-lgtm docker tag to v0.19.0 (#184)

## [0.5.21] - 2026-02-19

- chore(deps): update prisma monorepo to v7.4.1 (#183)
- chore(deps): update dependency lucide-react to ^0.575.0 (#182)
- chore(deps): update dependency tailwind-merge to v3.5.0 (#181)
- chore(deps): update dependency @types/node to v25.3.0 (#180)
- chore(deps): update tailwindcss monorepo to v4.2.0 (#179)
- chore(deps): update dependency eslint-plugin-playwright to v2.7.0 (#178)
- chore(deps): update semgrep/semgrep docker tag to v1.152.0 (#177)
- chore(deps): update dependency eslint-plugin-playwright to v2.6.0 (#176)
- chore(deps): update dependency lucide-react to ^0.574.0 (#175)
- chore(deps): update dependency lucide-react to ^0.571.0 (#173)
- chore(deps): update opentelemetry-js-contrib monorepo (#174)
- chore(deps): update dependency @types/nodemailer to v7.0.10 (#172)
- chore(deps): update dependency tailwind-merge to v3.4.1 (#171)
- chore(deps): update dependency jsdom to v28.1.0 (#170)
- chore(deps): update grafana/otel-lgtm docker tag to v0.18.1 (#169)
- chore(deps): update dependency lucide-react to ^0.564.0 (#168)
- chore(deps): update opentelemetry-js monorepo (#167)
- chore(deps): update dependency dotenv to v17.3.1 (#166)
- chore(deps): update aquasecurity/trivy-action action to v0.34.0 (#165)
- chore(deps): update prisma monorepo to v7.4.0 (#164)
- chore(deps): update dependency @types/react to v19.2.14 (#163)
- docs: add changelog

## [0.5.20] - 2026-02-10

- chore(deps): update dependency @types/node to v25.2.3 (#160)
- chore(deps): update dependency @vitejs/plugin-react to v5.1.4 (#159)
- chore(deps): update dependency pino to v10.3.1 (#158)
- chore(deps): update dependency eslint-plugin-unused-imports to v4.4.1 (#157)
- chore(deps): update dependency @types/node to v25.2.2 (#156)
- chore(deps): update dependency nodemailer to v8.0.1 (#155)
- chore(deps): update dependency @playwright/test to v1.58.2 (#153)
- chore(deps): update grafana/otel-lgtm docker tag to v0.17.1 (#152)
- chore(deps): update dependency dotenv to v17.2.4 (#151)
- chore(deps): update dependency nodemailer to v8
- chore(deps): update dependency @types/node to v25.2.1 (#150)
- chore(deps): update dependency @types/react to v19.2.13 (#149)
- chore(deps): update semgrep/semgrep docker tag to v1.151.0 (#148)
- chore(deps): update dependency @marsidev/react-turnstile to v1.4.2 (#147)
- chore(deps): update dependency @types/react to v19.2.11 (#145)
- chore(deps): update dependency jsdom to v28
- chore(deps): update dependency import-in-the-middle to v3
- chore(deps): update dependency @vitejs/plugin-react to v5.1.3 (#142)
- chore(deps): update dependency @types/node to v25.2.0 (#141)
- chore(deps): update dependency @playwright/test to v1.58.1 (#139)
- chore(deps): update dependency pg to v8.18.0 (#140)
- chore(deps): update grafana/otel-lgtm docker tag to v0.17.0 (#138)

## [0.5.19] - 2026-01-28

- chore(deps): update dependency @types/node to v25.1.0 (#137)
- chore(deps): update nextjs monorepo to v16.1.6 (#136)
- chore(deps): update dependency import-in-the-middle to v2.0.6 (#135)
- chore(deps): update dependency nodemailer to v7.0.13 (#134)
- chore(deps): update dependency @types/react to v19.2.10 (#133)
- chore(deps): update react monorepo to v19.2.4 (#131)
- chore(deps): update dependency @types/nodemailer to v7.0.9 (#132)
- chore(deps): update nextjs monorepo to v16.1.5 (#130)
- chore(deps): update dependency eslint-plugin-playwright to v2.5.1 (#129)
- chore(deps): update dependency @playwright/test to v1.58.0 (#127)
- chore(deps): update dependency lucide-react to ^0.563.0 (#128)
- chore(deps): update dependency pino to v10.3.0 (#125)
- chore(deps): update grafana/otel-lgtm docker tag to v0.16.0 (#126)
- chore(deps): update vitest monorepo to v4.0.18 (#124)
- chore(deps): update opentelemetry-js-contrib monorepo (#123)
- chore(deps): update semgrep/semgrep docker tag to v1.150.0 (#122)
- chore(deps): update dependency @types/node to v25.0.10 (#121)
- chore(deps): update opentelemetry-js monorepo (#120)
- chore(deps): update dependency prettier to v3.8.1 (#119)

## [0.5.18] - 2026-01-21

- chore(deps): update prisma monorepo to v7.3.0 (#118)
- chore(deps): update dependency pg to v8.17.2 (#117)
- chore(deps): update dependency import-in-the-middle to v2.0.5 (#116)
- chore(deps): update dependency @types/react to v19.2.9 (#115)
- chore(deps): update nextjs monorepo to v16.1.4 (#114)

## [0.5.17] - 2026-01-19

- chore(deps): update dependency pino to v10.2.1 (#113)
- chore(deps): update dependency @testing-library/react to v16.3.2 (#112)
- chore(deps): update nextjs monorepo to v16.1.3 (#110)
- chore(deps): update dependency @opentelemetry/semantic-conventions to v1.39.0 (#111)
- chore(deps): update grafana/otel-lgtm docker tag to v0.15.0 (#109)
- chore(deps): update dependency @types/node to v25.0.9 (#108)
- chore(deps): update opentelemetry-js-contrib monorepo (#107)
- chore(deps): update opentelemetry-js monorepo (#105)
- chore(deps): update semgrep/semgrep docker tag to v1.148.0 (#106)
- chore(deps): update dependency pg to v8.17.1 (#103)
- chore(deps): update node.js to v24.13.0 (#104)
- chore(deps): update dependency prettier to v3.8.0 (#102)
- chore(deps): update nextjs monorepo to v16.1.2 (#101)
- chore(deps): update dependency pino to v10.2.0 (#100)
- chore(deps): update dependency pg to v8.17.0 (#99)
- chore(deps): update dependency import-in-the-middle to v2.0.4 (#98)
- chore(deps): update dependency eslint-plugin-prettier to v5.5.5 (#97)
- chore(deps): update dependency import-in-the-middle to v2.0.3 (#96)

## [0.5.16] - 2026-01-13

- chore(deps): update dependency @types/node to v25.0.8 (#95)
- chore(deps): update dependency @types/node to v25.0.7 (#94)
- chore(deps): update dependency import-in-the-middle to v2.0.2 (#93)
- chore(deps): update vitest monorepo to v4.0.17 (#92)
- chore(deps): update dependency eslint-plugin-playwright to v2.5.0 (#91)
- chore(deps): update dependency @types/node to v25.0.6 (#90)
- chore(deps): update dependency @types/nodemailer to v7.0.5 (#88)
- chore(deps): update dependency @types/react to v19.2.8 (#89)
- chore(deps): update dependency @types/node to v25.0.5 (#87)
- chore(deps): update dependency @types/node to v25.0.4 (#86)
- chore(deps): update dependency pino to v10.1.1 (#85)
- chore(deps): update dependency eslint-plugin-playwright to v2.4.1 (#84)
- chore(deps): update grafana/otel-lgtm docker tag to v0.14.0 (#83)
- chore(deps): update opentelemetry-js monorepo (#82)
- chore(deps): update dependency iconv-lite to v0.7.2 (#81)
- chore(deps): update semgrep/semgrep docker tag to v1.147.0 (#79)
- fix: apartment-card test hardcoded year
- chore(deps): update dependency @marsidev/react-turnstile to v1.4.1 (#78)
- chore(deps): update dependency jsdom to v27.4.0 (#77)

## [0.5.15] - 2025-12-23

- chore(deps): update nextjs monorepo to v16.1.1 (#76)
- chore(deps): update dependency nodemailer to v7.0.12 (#75)
- chore(deps): update dependency import-in-the-middle to v2.0.1 (#74)
- chore(deps): update dependency next to v16.1.0 (#73)
- chore(deps): update dependency eslint-config-next to v16.1.0 (#72)
- chore(deps): update dependency lucide-react to ^0.562.0 (#71)
- chore(deps): update opentelemetry-js-contrib monorepo (#69)
- chore(deps): update semgrep/semgrep docker tag to v1.146.0 (#70)
- chore(deps): update prisma monorepo to v7.2.0 (#68)
- chore(deps): update dependency @types/node to v25.0.3 (#67)
- chore(deps): update vitest monorepo to v4.0.16 (#66)
- chore(deps): update dependency @testing-library/react to v16.3.1 (#65)
- chore(deps): update dependency @types/node to v25.0.2 (#64)

## [0.5.14] - 2025-12-13

- feat: adjust dockerfile
- feat: enable test coverage
- chore(deps): update dependency iconv-lite to v0.7.1 (#51)
- chore(deps): update actions/upload-artifact action to v6
- chore(deps): update dependency eslint to v9.39.2 (#61)
- chore(deps): update semgrep/semgrep docker tag to v1.145.2 (#62)
- fix(deps): update dependency lucide-react to ^0.561.0 (#59)
- chore(deps): update grafana/otel-lgtm docker tag to v0.13.0 (#58)
- chore(deps): update node.js to v24.12.0 (#57)
- fix(deps): update react monorepo to v19.2.3 (#54)
- fix(deps): update nextjs monorepo to v16.0.10 (#56)
- chore(deps): update semgrep/semgrep docker tag to v1.145.1 (#55)
- fix(deps): update nextjs monorepo to v16.0.9 (#53)
- chore(deps): update tailwindcss monorepo to v4.1.18 (#52)
- fix(deps): update dependency lucide-react to ^0.560.0 (#50)

## [0.5.13] - 2025-12-10

- fix: pnpm lockfile
- feat: hash one time tokens
- chore(deps): update dependency @types/pg to v8.16.0 (#49)
- chore(deps): update dependency @types/node to v24.10.3 (#48)
- chore: adjust husky configuration
- fix(deps): update dependency lucide-react to ^0.559.0 (#47)

## [0.5.12] - 2025-12-09

- chore(deps): update dependency @marsidev/react-turnstile to v1.4.0
- chore: add license
- chore(deps): update dependency @types/node to v24.10.2
- fix(deps): update nextjs monorepo to v16.0.8
- chore(deps): update dependency jsdom to v27.3.0
- chore(deps): update dependency @vitejs/plugin-react to v5.1.2

## [0.5.11] - 2025-12-07

- test: add missing test for email template loader
- fix: security issues

## [0.5.10] - 2025-12-06

- feat: add security scan workflow
- fix: emails should not be sent on all user updates
- fix: hide dashboard buttons if no data is available
- fix(deps): update dependency lucide-react to ^0.556.0
- chore(deps): update grafana/otel-lgtm docker tag to v0.12.0
- chore: adjust grafana dashboard

## [0.5.9] - 2025-12-05

- fix: otel resource for metrics

## [0.5.8] - 2025-12-04

- feat: add grafana dashboard
- feat: improve otel integration

## [0.5.7] - 2025-12-04

- feat: add trace id to logger

## [0.5.6] - 2025-12-04

- fix: skip healtchecks when tracing

## [0.5.5] - 2025-12-04

- feat: add opentelemetry tracing
- chore(deps): update actions/upload-artifact action to v5
- feat: add e2e tests

## [0.5.4] - 2025-12-03

- chore: update prisma read replicas extension to v0.5.0
- fix(deps): update react monorepo to v19.2.1
- fix(deps): update nextjs monorepo to v16.0.7
- chore(deps): update prisma monorepo to v7.1.0
- chore(deps): update dependency prettier to v3.7.4
- chore(deps): update vitest monorepo to v4.0.15
- chore(deps): update dependency pino-pretty to v13.1.3

## [0.5.3] - 2025-11-30

- feat: improve apartment sorting logic
- feat: update admin apartments list sorting and URL state
- feat: update payments tables
- feat: parse charges from payment files
- fix(deps): update nextjs monorepo to v16.0.6
- chore(deps): update dependency tsx to v4.21.0
- chore(deps): update dependency prettier to v3.7.3

## [0.5.2] - 2025-11-29

- chore(deps): update dependency prettier to v3.7.2
- fix: inactive apartments should be visible

## [0.5.1] - 2025-11-28

- fix: migration script
- feat: owners should be respected during import

## [0.5.0] - 2025-11-27

- chore: bump up prettier
- feat: add stats to import page
- feat: make import process more reliable and fast
- fix: apartment share
- fix: allow hashtags in owner name
- fix(deps): update nextjs monorepo to v16.0.5
- fix(deps): update dependency lucide-react to ^0.555.0
- chore(deps): update dependency nodemailer to v7.0.11

## [0.4.4] - 2025-11-25

- chore: skip emails when not configured
- chore(deps): update dependency @types/react to v19.2.7
- fix(deps): update nextjs monorepo to v16.0.4
- chore(deps): update vitest monorepo to v4.0.14
- chore(deps): update prisma monorepo to v7.0.1
- chore: adjust nextauth logging
- feat: adjust admin ui
- chore: enable renovate automerge

## [0.4.3] - 2025-11-23

- fix: email verification on idp login

## [0.4.2] - 2025-11-23

- refactor: replace AuthMethod string literals with enum
- feat: make navbar collapsible on mobile with optimized DB calls

## [0.4.1] - 2025-11-23

- fix: readonly replicas
- chore: remove unused workflow parameters

## [0.4.0] - 2025-11-23

- fix: resolve all TypeScript implicit any type errors
- feat: add database read replicas support
- fix: tests
- feat: make Cloudflare Turnstile optional
- refactor: clean up dashboard animations
- feat: integrate Google OAuth with authMethod tracking and admin notifications
- chore: move turnscale widget

## [0.3.4] - 2025-11-22

- fix: turnstile on second attempt

## [0.3.3] - 2025-11-22

- chore: add cf turnstile site key to build env
- chore: remove unused script

## [0.3.2] - 2025-11-21

- format: run prettier
- chore(deps): update vitest monorepo to v4.0.13
- feat: add cloudflare turnstile
- chore: renove unused public files
- chore: rename reset password

## [0.3.1] - 2025-11-21

- chore: adjust placeholders
- feat: add tracking script

## [0.3.0] - 2025-11-21

- refactor: layout
- feat: add email notifications

## [0.2.0] - 2025-11-20

- Initial commit
- feat: initialize project
- feat: add Prisma database schema with User and Apartment models
- feat: add authentication system with NextAuth.js
- feat: fix ISO-8859-2 encoding, add home redirects, update dashboard, and add unit tests
- Add user login tests and refactor import to use buffers
- Add UI component tests and configure ESLint with Husky
- refactor: migrate from magic strings to type-safe enums
- fix: configure Docker image with Prisma support and authentication
- feat: add automated migrations
- feat: implement Homeowners Association (HOA) management system
- Add custom confirm dialogs, animations, and ESLint improvements
- refactor: extract duplicate test data into reusable fixtures
- test: add comprehensive tests for AlertDialog and ConfirmDialog components
- Fix apartment assignment to allow removal and show context-aware list
- Refactor dashboard: add collapsible user status and separate components
- feat(dashboard): improve apartment display and payments UI
- feat: add user management and profile features
- feat: add comprehensive logging across the application
- Add renovate.json

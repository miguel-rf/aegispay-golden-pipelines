# aegispay-golden-pipelines (Repo 2 del Ecosistema DevSecOps AegisPay)

Workflows reutilizables de **GitHub Actions** endurecidos (`v0.1.3`) para los servicios de AegisPay, auto-auditados en su propio CI con **`actionlint v1.7.12`**, **`zizmor v1.34.0`** (binario verificado por SHA-256 en modo `--offline --persona=auditor`), **Betterleaks v2.0.3** (`--no-allow-signatures`), **`semgrep --test`** (`--network=none`) y auto-tests del validador de esquema y alertas de ZAP.

## Controles de hardening del propio pipeline (`v0.1.3`)

* **Actions fijadas por SHA de 40 caracteres** (con validación de formato SHA en `sec_engine_ref` y `rules_ref`) + **imágenes ejecutadas en CI fijadas por digest `@sha256:...`** (`semgrep/semgrep:1.190.0`, `ghcr.io/zaproxy/zaproxy:2.17.1`) + **checksum SHA-256 verificado** para `zizmor` + `check-latest: true` en `setup-go`.
* **Anti-PPE y anti-evasión en escáneres (*OWASP CICD-SEC-4*):**
  * En `pull_request`, `.aegispay/sec-policy.json`, `.betterleaks.toml`, `.semgrepignore` y *baseline* se cargan siempre desde **`PR_BASE_SHA`** (eliminando cualquier `.semgrepignore` anidado).
  * Las PRs **estrictamente de gobernanza** (solo `.aegispay/exceptions.json`, `.aegispay/vex.openvex.json` o `.aegispay/betterleaks.ignore`) se evalúan con sus propias dispensas y emiten un `::warning::` explícito (evitando bloqueos muertos cuando un nuevo CVE afecta a `main`).
  * **Supresiones desactivadas en el propio escáner:** `betterleaks --no-allow-signatures` (solo huellas de valor en `.aegispay/betterleaks.ignore` aprobadas), `GOWORK=off govulncheck`, `semgrep --disable-nosem --max-target-bytes=0` + verificación de cobertura `comm -23` sobre todos los `.go` no-test, y bloqueo de anotaciones `trivy:`/`tfsec:` vía `git diff --text` sin imprimir líneas de código en logs.
* **`permissions: {}`** por defecto, `contents: read` por job, `persist-credentials: false`, cero `template-injection`, directorios aislados por escáner, `semgrep` con `--network=none` y **`step-security/harden-runner v2.24.1`** en modo `audit`.

## Workflows reutilizables incluidos

| Workflow | Función |
| :--- | :--- |
| [`.github/workflows/go-service-pr-gate.yml`](.github/workflows/go-service-pr-gate.yml) | **ASPM Golden Gate:** ejecuta **Betterleaks v2.0.3** (`--no-allow-signatures`, árbol + rango Git), **`govulncheck v1.11.0`** (`GOWORK=off`, SARIF), **Trivy** (JSON `ignore-unfixed: false`) y **Semgrep OSS offline** (`--network=none`, `--disable-nosem`, `--max-target-bytes=0`, cobertura `comm -23`, [reglas fintech con *taint mode* SQLi](rules/semgrep/go-fintech-security.yaml)) → [**`aegispay-sec-engine@v0.1.2`**](https://github.com/miguel-rf/aegispay-sec-engine) con procedencia, manifiesto estricto y *fail-closed*. |
| [`.github/workflows/api-dast-zap.yml`](.github/workflows/api-dast-zap.yml) | **OWASP ZAP Authenticated OpenAPI DAST:** levanta `aegispay-api --memory`, emite JWT efímero con `cmd/devtoken`, valida pre-vuelo autenticado `200`/`201` en las **4 rutas `/v1/*`**, inyecta los UUIDs reales de cuentas en su copia de `openapi.yaml`, ejecuta **ZAP 2.17.1** (`@sha256`, `-silent`, `ZAP_AUTH_HEADER_SITE=127.0.0.1` sin puerto), verifica supervivencia de la API (`/readyz` y cero `panic`), valida esquema JSON con `jq -es`, exige **≥ 1 pago creado por ZAP tras el pre-vuelo**, `0` rechazos `401` y `0` alertas `High`, y sube únicamente artefactos del directorio saneado `/tmp/zap-sanitized/`. |

> **Hub central:** [`miguel-rf/aegispay-devsecops-hub`](https://github.com/miguel-rf/aegispay-devsecops-hub).

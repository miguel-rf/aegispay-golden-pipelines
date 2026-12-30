# aegispay-golden-pipelines (Repo 2 del Ecosistema DevSecOps AegisPay)

Workflows reutilizables de **GitHub Actions** endurecidos (`v0.1.1`) para los servicios de AegisPay, auto-auditados en su propio CI con **`actionlint v1.7.12`**, **`zizmor v1.34.0`** (binario verificado por SHA-256 en modo `--offline --persona=auditor`), **Betterleaks v2.0.3**, **`semgrep --test`** (`--network=none`) y pruebas negativas del evaluador ZAP.

## Controles de hardening del propio pipeline (`v0.1.1`)

* **Actions fijadas por SHA de 40 caracteres** + **contenedores fijados por digest `@sha256:...`** (`semgrep/semgrep:1.190.0`, `ghcr.io/zaproxy/zaproxy:2.17.1`) + **checksum SHA-256 verificado** para `zizmor`.
* **Anti-PPE (*Poisoned Pipeline Execution*, OWASP CICD-SEC-4):** en `pull_request`, todos los *guardrails* (`.aegispay/*`, `.betterleaks.toml`, `.semgrepignore`) se cargan desde **`PR_BASE_SHA`** (la rama `main` protegida), se bloquea cualquier supresión en línea nueva (`betterleaks:allow`, `gitleaks:allow`, `nosemgrep`, `trivy:ignore`) y `rules_ref` es obligatorio sin default mutable.
* **`permissions: {}`** por defecto, `contents: read` por job, `persist-credentials: false`, cero `template-injection`, directorios de salida aislados por escáner, `semgrep` con `--network=none` y **`step-security/harden-runner v2.24.1`** en modo `audit`.

## Workflows reutilizables incluidos

| Workflow | Función |
| :--- | :--- |
| [`.github/workflows/go-service-pr-gate.yml`](.github/workflows/go-service-pr-gate.yml) | **ASPM Golden Gate:** ejecuta **Betterleaks v2.0.3** (árbol + rango Git enviados ambos al motor), **`govulncheck v1.11.0`** (SARIF), **Trivy** (JSON `ignore-unfixed: false`) y **Semgrep OSS offline** (`--network=none`, [reglas fintech con *taint mode* SQLi](rules/semgrep/go-fintech-security.yaml)) → [**`aegispay-sec-engine@v0.1.1`**](https://github.com/miguel-rf/aegispay-sec-engine) con procedencia (`--repo`, `--commit`, `--product`), manifiesto estricto y *fail-closed*. |
| [`.github/workflows/api-dast-zap.yml`](.github/workflows/api-dast-zap.yml) | **OWASP ZAP Authenticated OpenAPI DAST:** levanta `aegispay-api --memory`, emite JWT efímero con `cmd/devtoken`, valida pre-vuelo autenticado `200` en las **4 rutas `/v1/*`**, ejecuta **ZAP 2.17.1** (`@sha256`, `-silent`, `ZAP_AUTH_HEADER` acotado a `127.0.0.1:8080`), **bloquea (`exit 1`) ante cualquier alerta `High` (`riskcode >= 3`)** y sanea el token antes de subir el reporte. |

> **Hub central:** [`miguel-rf/aegispay-devsecops-hub`](https://github.com/miguel-rf/aegispay-devsecops-hub).

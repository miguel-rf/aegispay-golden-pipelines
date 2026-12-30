# aegispay-golden-pipelines (Repo 2 del Ecosistema DevSecOps AegisPay)

Workflows reutilizables de **GitHub Actions** endurecidos para los servicios de AegisPay, auto-auditados en su propio CI con **`actionlint v1.7.12`**, **`zizmor v1.34.0`** (`--persona=auditor`), **Betterleaks v2.0.3** y **`semgrep --test`**.

## Controles de hardening del propio pipeline

* **Todas las Actions fijadas por commit SHA de 40 caracteres** (verificados en la API de GitHub).
* **`permissions: {}`** por defecto a nivel de workflow y permisos estrictamente mínimos (`contents: read`) por job.
* **`persist-credentials: false`** en todos los `actions/checkout` (evita fuga de tokens en artefactos, mitigando el hallazgo `artipacked` de `zizmor`).
* **Sin inyección de plantillas (`template-injection`):** todas las entradas `${{ inputs.* }}` y contextos `${{ github.event.* }}` se pasan a través de variables `env:` entrecomilladas en `bash`.
* **`step-security/harden-runner`** (`v2.24.1`) auditando el tráfico saliente (*egress*) de cada job.
* **Sin `secrets: inherit`** y con `cache: false` en `setup-go` dentro de PRs para evitar envenenamiento de caché.

## Workflows reutilizables incluidos (Semanas 3–4)

| Workflow | Función |
| :--- | :--- |
| [`.github/workflows/go-service-pr-gate.yml`](.github/workflows/go-service-pr-gate.yml) | **ASPM Golden Gate:** ejecuta **Betterleaks v2.0.3** (árbol + rango de commits), **`govulncheck v1.11.0`** (SARIF de alcanzabilidad), **Trivy** (JSON con `FixedVersion` e `ignore-unfixed: false`), **Semgrep OSS offline** con [reglas fintech personalizadas](rules/semgrep/go-fintech-security.yaml) (cero telemetría, cero token) y evalúa todo en modo *fail-closed* con [**`aegispay-sec-engine gate`**](https://github.com/miguel-rf/aegispay-sec-engine) fijado por SHA. Publica resumen en `$GITHUB_STEP_SUMMARY` y sube evidencias JSON/Markdown/SARIF. |
| [`.github/workflows/api-dast-zap.yml`](.github/workflows/api-dast-zap.yml) | **OWASP ZAP OpenAPI DAST:** compila y arranca la API en loopback (`--memory`), ejecuta **`ghcr.io/zaproxy/zaproxy:2.17.1`** contra la especificación OpenAPI 3 y sube los reportes HTML/JSON. |

> **Próxima fase (Semanas 5–6):** workflow de cadena de suministro para `main`/releases (Syft CycloneDX SBOM, Cosign OIDC keyless, `actions/attest` SLSA y entrega GitOps vía GitHub App con token de 1 h hacia Repo 4).
> **Hub central:** [`miguel-rf/aegispay-devsecops-hub`](https://github.com/miguel-rf/aegispay-devsecops-hub).

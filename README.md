<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
  <img src=".github/assets/banner-light.svg" width="100%" alt="TauNewlety — Turn Plex activity into subscriber newsletters">
</picture>

**Send Plex activity newsletters powered by your local Ollama model.**

<a href="#quick-start">Quick start</a> · <a href="guide/README.md">Reference</a> · <a href="https://github.com/arumes31/taunewlety/issues">Support</a>

</div>

[![CI][badge-ci]][ci-link] [![GHCR][badge-pkg]][pkg-link] [![GitHub stars][badge-stars]][stars-link] [![Issues][badge-issues]][issues-link] [![MIT license][badge-license]][license-link]

<details>
<summary>Contents</summary>

- [Features](#features)
- [How it works](#how-it-works)
- [Quick start](#quick-start)
- [Installation](#installation)
- [Configuration](#configuration)
- [Documentation](#documentation)
- [Contributing and support](#contributing-and-support)
- [License](#license)

</details>

## Features

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/features-dark.svg">
  <img src=".github/assets/features-light.svg" width="100%" alt="TauNewlety feature overview: Plex activity, Local AI, Automation, Subscriber list, Email testing, TLS setup">
</picture>

- Use Tautulli/Plex activity and a local Ollama model to prepare newsletters.
- Manage subscribers, schedules and settings in the web dashboard.
- Deliver newsletters over SMTP; the bundled Docker setup uses PostgreSQL.

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/how-it-works-dark.svg">
  <img src=".github/assets/how-it-works-light.svg" width="100%" alt="TauNewlety illustrated workflow: Read Tautulli stats, Draft via Ollama, Send via SMTP">
</picture>

TauNewlety reads watch activity from Tautulli. Ollama helps turn that activity into newsletter content. The app sends it to your subscriber list over SMTP.

## Quick start

Use a host with Docker and Compose v2, and access to Tautulli, Plex and SMTP.

```sh
git clone https://github.com/arumes31/taunewlety.git && cd taunewlety
cp .env.example .env
```

Edit `.env` and set `APP_PASS`, `SESSION_SECRET` and `DB_PASSWORD`. Then run:

```sh
docker compose --env-file .env -f deployments/docker/docker-compose.yml up -d --build
```

The [checked-in Compose file](deployments/docker/docker-compose.yml) **builds the application locally**; the explicit env-file flag points to the repository-root configuration. It binds the dashboard to `127.0.0.1:8080`. Use a TLS reverse proxy for normal use; for a loopback-only plaintext test, explicitly set `COOKIE_SECURE=false`, then restore secure cookies before production use.

## Installation

<details open>
<summary>Docker Compose: build-first</summary>

The stack contains the app, PostgreSQL and Ollama. On first start, allow time for Ollama to obtain its configured model. Configure Tautulli and SMTP in the dashboard, then send a test newsletter to one recipient before enabling a schedule.

To check the Compose configuration without displaying credentials:

```sh
docker compose --env-file .env -f deployments/docker/docker-compose.yml config --quiet
```

For TLS and PostgreSQL requirements, see [production deployment](guide/README.md#ref-production-deployment-tls).

</details>

<details>
<summary>Published app-only image (GHCR)</summary>

[GHCR](https://github.com/arumes31/taunewlety/pkgs/container/taunewlety) offers an app image for **linux/amd64 and linux/arm64**; it does not include PostgreSQL or Ollama. The workflow publishes a version tag and `:latest`. A `:main` tag was not available at verification time. An immutable public image checked in the registry:

```sh
docker pull ghcr.io/arumes31/taunewlety@sha256:4f48d0d626388340d7ca198dff18c844a8ba6ab313ef07caf0c6b9f627e9aae9
```

To use it with Compose, retain the database, Ollama, networking, environment and TLS configuration, and replace the app's `build:` block with an `image:` setting. Verify that the chosen digest is compatible with your checkout and database before changing an existing installation. Back up the database first.

</details>

## Configuration

| Variable | Default | Required | Description |
| --- | --- | --- | --- |
| `APP_USER` | `admin` in the example | Yes | Dashboard login name. |
| `APP_PASS` | Placeholder | Yes | Replace with a strong password. |
| `SESSION_SECRET` | Placeholder | Yes | Random session signing key. |
| `DB_PASSWORD` | Placeholder | Bundled PostgreSQL | Database password in app and PostgreSQL. |
| `COOKIE_SECURE` | `true` | Production | Keep enabled behind HTTPS. |
| `TRUSTED_PROXIES` | Empty | Proxy setups | Trust only your actual proxy addresses. |
| `CONFIG_ENCRYPTION_KEY` | Unset | Recommended | Encrypt stored API and SMTP credentials; preserve the key. |

See [.env.example](.env.example) and [runtime settings](guide/README.md#ref-2-prepare-environment) for the complete list.


### Troubleshooting

- If Compose cannot find a required variable, confirm you are in the checkout root and supplied `--env-file .env`.
- If a login cookie is not retained, use the HTTPS proxy URL and check the forwarded protocol.
- If your first newsletter looks incomplete, verify Tautulli access, the model's availability, and SMTP settings separately.
- Use one controlled recipient for the first send to avoid e-mailing an entire subscriber list by mistake.

## Documentation

- [Full setup with Tautulli, SMTP and subscribers](guide/README.md#ref-detailed-setup-guide)
- [TLS, direct HTTPS and reverse-proxy examples](guide/README.md#ref-production-deployment-tls)
- [Architecture and project structure](guide/README.md#ref-architecture)

## Contributing and support

Open an [issue](https://github.com/arumes31/taunewlety/issues) with the app version, platform, and reproducible steps. Remove credentials, tokens, private hosts, and personal data from logs. Report vulnerabilities through [GitHub security advisories](https://github.com/arumes31/taunewlety/security/advisories/new), not a public issue.

For implementation changes, use the test and development instructions in the [reference](guide/README.md).

## Star history

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=arumes31/taunewlety&amp;type=Date&amp;theme=dark">
  <img src="https://api.star-history.com/svg?repos=arumes31/taunewlety&amp;type=Date" alt="Star history for TauNewlety">
</picture>

## License

[MIT](LICENSE).

[badge-ci]: https://img.shields.io/github/actions/workflow/status/arumes31/taunewlety/main.yml?branch=main&style=flat-square&labelColor=black&logo=githubactions
[ci-link]: https://github.com/arumes31/taunewlety/actions/workflows/main.yml
[badge-pkg]: https://img.shields.io/badge/GHCR-taunewlety-2486ed?style=flat-square&labelColor=black&logo=docker
[pkg-link]: https://github.com/arumes31/taunewlety/pkgs/container/taunewlety
[badge-stars]: https://img.shields.io/github/stars/arumes31/taunewlety?style=flat-square&labelColor=black&logo=github
[stars-link]: https://github.com/arumes31/taunewlety/stargazers
[badge-issues]: https://img.shields.io/github/issues/arumes31/taunewlety?style=flat-square&labelColor=black&logo=github
[issues-link]: https://github.com/arumes31/taunewlety/issues
[badge-license]: https://img.shields.io/github/license/arumes31/taunewlety?style=flat-square&labelColor=black
[license-link]: LICENSE

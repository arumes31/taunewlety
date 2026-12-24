[← Back to the README](../README.md)

<a id="ref-taunewlety"></a>
# 🎬 TauNewlety
> **The Ultimate AI-Powered Plex Media Server Companion**

[![Go Version](https://img.shields.io/github/go-mod/go-version/arumes31/taunewlety?color=00ADD8&logo=go)](https://go.dev/)
[![Docker Build](https://img.shields.io/github/actions/workflow/status/arumes31/taunewlety/main.yml?logo=docker&label=docker%20build)](https://github.com/arumes31/taunewlety/actions)
[![Security Scan](https://img.shields.io/badge/security-Trivy%20%2B%20Gosec-brightgreen?logo=securego)](https://github.com/arumes31/taunewlety/actions)
[![License](https://img.shields.io/github/license/arumes31/taunewlety)](../LICENSE)
[![Platform](https://img.shields.io/badge/platform-linux%2Famd64%20%7C%20linux%2Farm64-blue?logo=linux)](https://github.com/arumes31/taunewlety/pkgs/container/taunewlety)

**About:** TauNewlety is a high-performance Go application that transforms your Plex Media Server into an engaging, interactive experience. By combining **Tautulli** watch data with local **AI (Ollama)**, it generates beautiful, personalized daily newsletters for your users.

**Tags:** `plex`, `tautulli`, `ollama`, `llm`, `newsletter`, `golang`, `docker`, `self-hosted`, `media-server`, `ai-recommendations`

---

<a id="ref-architecture"></a>
## 🏗 Architecture
```mermaid
graph TD
    subgraph Local Server
        App[TauNewlety Go Backend]
        DB[(PostgreSQL Database)]
        Ollama[Ollama LLM Container]
    end

    subgraph External Services
        Plex[Plex Media Server]
        Tautulli[Tautulli Stats]
        SMTP[SMTP Server]
    end

    subgraph Clients
        Admin[WebGUI Admin]
        Users[Email Subscribers]
    end

    Admin <--> App
    App <--> DB
    App <--> Ollama
    App -- Fetch Stats --> Tautulli
    Tautulli -- Watch Data --> Plex
    App -- Send Newsletter --> SMTP
    SMTP -- HTML Mail --> Users
```

---

<a id="ref-features"></a>
## ✨ Features

<a id="ref-intelligent-recommendations"></a>
### 🧠 Intelligent Recommendations
- **AI-Generated Content**: Uses **Llama 3.2 (3B)** locally to write catchy, engaging movie/series descriptions.
- **Smart Mixing**: Balances "Critically Acclaimed", "Trending", "Based on Library Taste", and "Fresh Discoveries".
- **Stage-Based Fallback**: Always finds something to recommend by relaxing filters if new content is scarce.
- **Surprise Me!**: Includes a random "Wildcard" recommendation to keep things exciting.
- **Blacklist logic**: Automatically blocks recommended items for 7 days to prevent repetition.

<a id="ref-modern-web-management"></a>
### 🖥️ Modern Web Management
- **Full Settings Dashboard**: Configure Plex, Tautulli, SMTP, and AI settings directly in the browser.
- **Subscriber Management**: Add, remove, import/export subscriber lists (CSV/JSON), and monitor subscribers.
- **Multi-Channel Alerts**: Receive newsletter delivery status and errors via Email, Discord webhooks, or Telegram bots.
- **Blacklist & Filtering Controls**: Blacklist specific titles, series, or users to customize recommendations.
- **System Stats**: Real-time tracking of AI token usage and delivery history.
- **Live Logs**: Transparent view of internal system events and LLM generation.
- **Newsletter Preview**: See exactly what your users will receive before sending.

<a id="ref-security-privacy"></a>
### 🛡️ Security & Privacy
- **Secure Unsubscribe**: Every newsletter carries a per-subscriber, HMAC-signed unsubscribe link; unsigned or forged links are rejected and responses never reveal whether an address is subscribed.
- **Sanitized AI Output**: LLM-generated HTML passes an allowlist sanitizer before it is mailed, and the unsubscribe footer is added by the application, not the model.
- **Local AI & Data Privacy**: No data leaves your server; subscriber emails are strictly sanitized and omitted from system logs.
- **Cryptographically Secure Randomization**: Uses `crypto/rand` for unguessable "Surprise Me" recommendations.
- **Hardened Server**: Built-in Slowloris protection, secure session management, and audited against Gosec & Govulncheck.
- **Containerized**: Runs securely in isolated Docker containers with a dedicated PostgreSQL backend.

---

<a id="ref-detailed-setup-guide"></a>
## 🚀 Detailed Setup Guide

<a id="ref-1-prerequisites"></a>
### 1. Prerequisites
- **Docker & Docker Compose**: Installed and running on your host.
- **Tautulli**: Installed and linked to your Plex server.
- **SMTP Server**: An account with a provider (Gmail, Mailgun, etc.) or a self-hosted instance to send emails.

<a id="ref-2-prepare-environment"></a>
### 2. Prepare Environment
Create a `.env` file in the project root:
```bash
cp .env.example .env
```
Set the following core variables:
- `APP_USER`: Your dashboard username.
- `APP_PASS`: Your dashboard password.
- `SESSION_SECRET`: A long random string for session authentication.
- `PORT`: Server listen port (default `8080`).
- `NOTIFY_EMAIL`: Admin destination email address for delivery reports and error alerts.

Database settings (PostgreSQL or SQLite):
- `DB_TYPE`: `postgres` (default under Docker Compose) or `sqlite`.
- `DB_PATH`: SQLite database file path when using SQLite (e.g., `taunewlety.db` or `/data/taunewlety.db`).
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`: Connection parameters for PostgreSQL (defaults to port `5432`).
- `DB_SSLMODE`: SSL mode for PostgreSQL (`verify-full`, `require`, or `disable`).
- `DB_SSLROOTCERT`: Optional path to custom root CA certificate bundle for PostgreSQL.

Optional security settings:
- `TRUSTED_PROXIES`: Comma-separated IPs/CIDRs of your reverse proxy. Without it every client appears to come from the proxy's IP, so the per-IP login rate limit is shared by everyone.
- `COOKIE_SECURE`: The session cookie is `Secure` by default. Set `false` only for local testing over plain HTTP.
- `SESSION_MAX_AGE`: Admin session lifetime as a Go duration (default `12h`). Sessions are also tracked server-side, so logout revokes them; restarting the app logs everyone out.
- `UNSUBSCRIBE_SECRET`: Key for signing unsubscribe links (defaults to `SESSION_SECRET`). Set it if you want to rotate `SESSION_SECRET` without invalidating links in newsletters already sent.
- `CONFIG_ENCRYPTION_KEY`: When set, the Tautulli API key, Plex token, SMTP password, Discord webhook URL and Telegram bot token are encrypted (AES-256-GCM) in the database. Existing plaintext values are encrypted the next time settings are saved. If the key is lost, re-enter those secrets. Without the key these secrets are stored in plaintext and a warning is logged at startup.

<a id="ref-3-deploy-with-docker-compose"></a>
### 3. Deploy with Docker Compose
Run the stack in the background:
```bash
docker-compose --env-file .env -f deployments/docker/docker-compose.yml up -d
```
`--env-file` is required: with `-f` pointing at another directory, Compose looks for `.env` next to the Compose file rather than in the project root, and startup fails on the required `APP_PASS`/`DB_PASSWORD` variables.
This will start:
1.  **TauNewlety**: The main application logic.
2.  **PostgreSQL**: Persistent relational data store.
3.  **Ollama**: The local AI engine (will automatically pull `llama3.2:3b` on first start).

<a id="ref-4-application-configuration"></a>
### 4. Application Configuration
1.  Access the dashboard at `http://127.0.0.1:8080`. The Compose file binds the
    app to loopback on purpose — see [Production Deployment & TLS](#-production-deployment--tls)
    for exposing it safely over HTTPS.
2.  Log in using the credentials set in `.env`.
3.  Go to **Settings** and configure:
    -   **Tautulli**: URL and API Key (found in Tautulli Settings > Web Interface).
    -   **Plex**: URL and Token (used for resolving media metadata if needed).
    -   **SMTP**: Server address, port, username, and password.
    -   **AI**: Ensure the Ollama URL matches the service name in docker-compose (`http://ollama:11434`).

<a id="ref-5-managing-subscribers"></a>
### 5. Managing Subscribers
Navigate to the **Subscribers** tab to add email addresses manually. Users can unsubscribe at any time via the link at the bottom of each newsletter.

<a id="ref-6-automated-schedule"></a>
### 6. Automated Schedule
The application includes a built-in scheduler. You can define the delivery time in the **Settings** dashboard (Newsletter Time field, HH:MM 24h format). The cron schedule is automatically derived from this setting.

---

<a id="ref-production-deployment-tls"></a>
## 🔒 Production Deployment & TLS

<a id="ref-option-a-reverse-proxy-recommended"></a>
### Option A: Reverse Proxy (Recommended)

For production, it is **strongly recommended** to use a reverse proxy for TLS termination rather than exposing the Go server directly. This provides better security, certificate management, and HTTP/2 support.

The upstream address depends on where the proxy runs:

- **Proxy installed on the host** → `127.0.0.1:8080`, the address the Compose file publishes.
- **Proxy running as a Compose service** → `app:8080`, resolved over the shared Docker network. In this case also remove the `ports` mapping from the `app` service, so the container is reachable only from inside the network.

The examples below use the host form; swap the upstream for `app:8080` when the proxy is a Compose service.

<a id="ref-nginx-example"></a>
#### Nginx Example

```nginx
server {
    listen 443 ssl http2;
    server_name taunewlety.example.com;

    ssl_certificate     /etc/letsencrypt/live/taunewlety.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/taunewlety.example.com/privkey.pem;

    # Modern TLS configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    location / {
        # Compose service instead of host install: http://app:8080
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

<a id="ref-caddy-example"></a>
#### Caddy Example

Caddy provides automatic HTTPS via Let's Encrypt:

```
taunewlety.example.com {
    # Compose service instead of host install: reverse_proxy app:8080
    reverse_proxy 127.0.0.1:8080
}
```

The Compose file publishes the app on `127.0.0.1:8080` rather than `0.0.0.0:8080`, so the only route in from the network is through your proxy.

Set `TRUSTED_PROXIES` to the proxy's address so the app reads the real client IP from `X-Forwarded-For` — `127.0.0.1` for a host-installed proxy reaching the published port is not enough on its own, because Docker forwards the connection from the bridge gateway; use the Compose network range (for example `172.16.0.0/12`) or the proxy container's IP.

<a id="ref-option-b-direct-tls"></a>
### Option B: Direct TLS

If you prefer to skip the reverse proxy, TauNewlety can serve TLS directly. Set both environment variables:

```bash
TLS_CERT=/path/to/cert.pem
TLS_KEY=/path/to/key.pem
```

When both `TLS_CERT` and `TLS_KEY` are set, the server starts with `ListenAndServeTLS` instead of plain HTTP. This is suitable for simple deployments but lacks features like automatic certificate renewal that a reverse proxy provides.

Under Docker Compose, the paths must point *inside* the container. Put the certificate and key in `deployments/docker/certs/`, uncomment the read-only mounts in the `app` service of `docker-compose.yml`, and set the container paths in `.env`:

```bash
TLS_CERT=/certs/cert.pem
TLS_KEY=/certs/key.pem
```

The container healthcheck follows the same switch, probing `https://localhost:$PORT/health` whenever both variables are set.

The container runs as the unprivileged user UID `10001`, so mounted certificate files must be readable by that UID. If you use SQLite with a `/data` volume created by an older image, run `chown -R 10001:10001` on it once.

> **Important**: Never expose the application over plain HTTP in production. Always use HTTPS/TLS to protect session cookies and credentials.

---

<a id="ref-tech-stack"></a>
## 🛠 Tech Stack
- **Backend**: Go 1.26 (Standard Layout)
- **Frontend**: Vanilla CSS & HTML Templates (No external CDNs)
- **Database**: PostgreSQL (GORM)
- **AI**: Ollama (Llama 3.2:3b)
- **CI/CD**: GitHub Actions (Multi-arch, Security Scanned)

---

<a id="ref-project-structure"></a>
## 📂 Project Structure
Following Go best practices:
- `/cmd`: Entry points
- `/internal/api`: Web handlers
- `/internal/domain`: Business models
- `/internal/platform`: Database & Clients
- `/internal/service`: Core business logic
- `/deployments`: Docker configurations
- `/web`: Static assets & Templates

---

<a id="ref-contributing"></a>
## 🤝 Contributing
Contributions are welcome! Please create a feature branch off `main` and open a Pull Request. Ensure all new code includes unit tests.

---

<a id="ref-license"></a>
## 📄 License
This project is licensed under the MIT License - see the [LICENSE](../LICENSE) file for details.

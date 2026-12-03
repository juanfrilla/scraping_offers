# 🕵️‍♂️ Job Scraping Aggregator

A specialized web scraping tool designed to aggregate job postings from **LinkedIn**, **InfoJobs**, **Tecnoempleo**, **SimplyHired**, **RemoteRocketShip**, **RemoteOK** and **Ashby**.

The project automates job discovery by collecting offers from multiple sources and centralizing them in a single, searchable dashboard.

🚀 **Live Demo:** [scrapingoffersspain.streamlit.app](https://scrapingoffersspain.streamlit.app/)

---

## ⚠️ Residential Proxy Requirements

- **SimplyHired:** Currently limited in the cloud demo. Due to strict anti-bot measures, it works best in local environments or production environments with residential proxies.
- **RemoteRocketShip:** The scraper has been adapted to extract and display key job information directly in the production app, reducing the need for residential proxies. However, some information, particularly job offer URLs, may remain inaccessible without them.

---

## ✨ Features

- **Multi-Source Aggregation:** Collects job postings from major job boards, with a focus on the Spanish market.
- **Interactive Dashboard:** Streamlit interface for browsing, filtering and exploring job offers.
- **Go Scraping Engine:** Scrapers implemented in Go for improved performance and efficiency.
- **Automated Daily Scraping:** GitHub Actions runs the scrapers daily.
- **CI/CD Pipeline:** Automatically builds the Go scraper, runs tests and validates the Python application.
- **Centralized Database:** PostgreSQL database managed by Supabase, shared between local development and production.
- **Database Migrations:** SQL migrations version-controlled with Supabase CLI.
- **Integration Testing:** Testcontainers launches temporary PostgreSQL instances for isolated database tests.
- **Logging and Error Handling:** Captures execution logs and handles scraping failures.

---

## 🏗️ Architecture

The project separates scraping, data storage, presentation and automation responsibilities.

| Component | Technology | Responsibility |
|---|---|---|
| Scraping engine | Go | Extracts job postings from multiple job boards |
| Dashboard | Python + Streamlit | Displays and filters collected offers |
| Database | PostgreSQL + Supabase | Stores and manages scraped job postings |
| Database drivers | pgx / Psycopg | Provides direct PostgreSQL connectivity |
| Database migrations | Supabase CLI | Versions and deploys database schema changes |
| Local infrastructure | Docker + Supabase CLI | Runs the local development environment |
| Integration testing | Testcontainers | Creates temporary PostgreSQL databases for tests |
| CI/CD | GitHub Actions | Builds, validates and automates scraping |

### Development and production environments

Both environments use PostgreSQL through Supabase.

**Local development:**

```text
Go Scraper ───────────┐
                     │
Streamlit ───────────┤
                     ▼
               Local Supabase
                 PostgreSQL
```

**Production:**

```text
GitHub Actions
     │
     ▼
 Go Scraper
     │
     │ DATABASE_URL
     ▼
 Supabase Cloud
  PostgreSQL
     ▲
     │
     │ PostgreSQL connection (Psycopg)
     │
Streamlit Cloud
```

**Testing:**

```text
go test ./go/db
       │
       ▼
  Testcontainers
       │
       ▼
 Temporary PostgreSQL
       │
       ▼
  Integration tests
       │
       ▼
 Container destroyed
```

The local Supabase environment runs through Docker and Supabase CLI. The production database is hosted by Supabase Cloud.

Both Go and Streamlit connect directly to PostgreSQL using their respective database drivers.

Go integration tests use independent, temporary PostgreSQL containers. They do not connect to either the local Supabase database or the production database.

### Execution modes

| Mode | Command | Description |
|---|---|---|
| Dashboard | `streamlit run main.py` | Launches the Streamlit application |
| Scraper only | `go run ./go/main.go` | Runs the Go scrapers independently |
| Compiled scraper | `./go/bin/scraper_go` | Executes the compiled Go binary |
| Local database | `npx supabase start` | Starts the local Supabase environment |
| Go tests | `go test -v ./go/db` | Runs database integration tests using Testcontainers |

### Automated workflow

GitHub Actions handles three different scenarios:

1. **Push to `main`:** Builds the Go binary, runs Go tests and validates the Python application. Scraping is not executed.
2. **Scheduled execution:** Runs the Go scraper daily at 00:00 UTC and stores updated job postings in Supabase Cloud.
3. **Manual execution:** Allows triggering the scraping workflow from the GitHub Actions interface.

Database updates are stored remotely in PostgreSQL rather than committed to the Git repository.

---

## 🛠️ Installation & Local Setup

### Prerequisites

- [Python](https://www.python.org/downloads/)
- [Go](https://go.dev/dl/) 1.22+
- [`uv`](https://github.com/astral-sh/uv) (Python package manager)
- [Node.js](https://nodejs.org/) and npm (Supabase CLI)
- [Docker](https://www.docker.com/) (local Supabase environment and Testcontainers)

### 1. Clone the repository

```bash
git clone https://github.com/juanfrilla/scraping_offers.git
cd scraping_offers
```

### 2. Install Supabase CLI

Install the Supabase CLI as a development dependency:

```bash
npm install --save-dev supabase
```

The CLI can then be executed using `npx`:

```bash
npx supabase --version
```

### 3. Start the local Supabase environment

Start Docker and use the existing Supabase configuration.

Start the local services:

```bash
npx supabase start
```

Check the local connection details:

```bash
npx supabase status
```

The local environment includes PostgreSQL and the Supabase services required for development.

### 4. Apply database migrations

Database migrations are stored in:

```text
supabase/migrations/
```

To create a new migration:

```bash
npx supabase migration new create_jobs_table
```

After editing the generated SQL file, apply the migrations locally:

```bash
npx supabase db reset
```

This recreates the local database using the version-controlled migrations.

### 5. Configure environment variables

Create a `.env` file in the repository root if required by the Go application.

Example:

```env
ENV=local

# PostgreSQL connection
DATABASE_URL=your_local_postgresql_connection_string
```

Use the actual local credentials and connection details provided by:

```bash
npx supabase status
```

For local Streamlit development, create `.streamlit/secrets.toml`:

```toml
[database]
url = "your_local_postgresql_connection_string"
```

For production, configure the corresponding Supabase Cloud connection strings through GitHub Actions Secrets and Streamlit Cloud Secrets.

**Never commit `.env` files, database passwords, access tokens or secret keys.**

### 6. Create and activate a Python virtual environment

```bash
uv venv .venv
```

**macOS/Linux:**

```bash
source .venv/bin/activate
```

**Windows (PowerShell):**

```powershell
.venv\Scripts\Activate.ps1
```

### 7. Install Python dependencies

```bash
uv pip install -r requirements.txt
```

### 8. Download Go dependencies

```bash
go mod download
```

Go Modules manages the project's Go dependencies. Missing dependencies can also be downloaded automatically during compilation.

---

## 🚀 Running the Application

### Option A — Start the local database

Start the local Supabase environment:

```bash
npx supabase start
```

If you have made changes to the database migrations:

```bash
npx supabase db reset
```

### Option B — Streamlit Dashboard

```bash
streamlit run main.py
```

The dashboard retrieves job postings directly from the configured Supabase PostgreSQL database.

### Option C — Standalone Go Scraper

Run the scraper independently, without launching Streamlit:

```bash
go run ./go/main.go
```

Alternatively, compile and execute the binary.

**Build:**

```bash
go build -o ./go/bin/scraper_go ./go/main.go
```

**Run (macOS/Linux):**

```bash
./go/bin/scraper_go
```

**Run (Windows):**

```powershell
go build -o ./go/bin/scraper_go.exe ./go/main.go
.\go\bin\scraper_go.exe
```

Scraped job postings are stored in the configured PostgreSQL database.

---

## 🧪 Testing

The Go database package uses **Testcontainers** to run integration tests against a real PostgreSQL instance.

Instead of relying on a separate test database or a manually configured `TEST_DATABASE_URL`, Testcontainers automatically creates a temporary PostgreSQL container for the tests.

### Requirements

- Docker must be installed and running.
- The first execution may take longer because Docker needs to download the PostgreSQL image.

### Run tests

From the repository root:

```bash
go test -v ./go/db
```

The `-v` flag displays individual test execution details.

### How it works

1. Testcontainers starts a temporary PostgreSQL container.
2. The test database is initialized.
3. Database integration tests are executed.
4. The container is stopped and removed after testing.

This approach provides an isolated and reproducible testing environment.

**No local Supabase instance, production database credentials or `TEST_DATABASE_URL` are required for these tests.**

The same command can be executed locally and in GitHub Actions, provided Docker is available.

---

## 🗄️ Database Management

Supabase provides PostgreSQL for both local development and production.

### Local database

The local PostgreSQL instance runs inside Docker through Supabase CLI.

```bash
npx supabase start
npx supabase status
npx supabase stop
```

### Production database

The production database is hosted on Supabase Cloud.

To link the local repository to an existing Supabase project:

```bash
npx supabase login
npx supabase link --project-ref YOUR_PROJECT_REF
```

To deploy local database migrations to the linked remote project:

```bash
npx supabase db push --remote
```

Database schema changes should be introduced through SQL migrations and committed to Git.

This keeps the local and production database schemas synchronized and reproducible.

### Deploying database migrations to production

Database migrations are managed locally using Supabase CLI and deployed to the production Supabase project.

#### 1. Authenticate with Supabase

```bash
npx supabase login
```

#### 2. Link the production project

```bash
npx supabase link --project-ref YOUR_PROJECT_REF
```

This links the local repository to the remote Supabase project.

#### 3. Create a migration

Generate a new migration:

```bash
npx supabase migration new migration_name
```

Edit the generated SQL file inside `supabase/migrations/`.

#### 4. Apply migrations locally

Start the local Supabase environment and apply all migrations:

```bash
npx supabase start
npx supabase db reset
```

#### 5. Deploy migrations to production

Apply all pending migrations to the linked remote project:

```bash
npx supabase db push --remote
```

The CLI compares the local migration history with the remote migration history and applies pending migrations.

#### 6. Verify migration status

```bash
npx supabase migration list
```

This displays the migration history for both local and remote databases.

**Important:**
- Always commit migration files to Git.
- Apply and test migrations locally before deploying them to production.
- Use `npx supabase db push --remote` for production deployments.
- Never use `npx supabase db reset` against production.
- Avoid modifying or deleting migrations that have already been applied to production. Create a new migration for subsequent changes.

---

## ⚙️ GitHub Actions

The project uses GitHub Actions to automate builds, validation and scraping.

### Daily scraping

The workflow runs automatically every day at **00:00 UTC**.

After a successful scraping run, the Go scraper writes updated job postings directly to Supabase PostgreSQL.

Database contents are no longer committed to the repository.

### Manual workflow execution

You can also trigger the workflow whenever you want:

1. Open the repository on GitHub.
2. Navigate to **Actions**.
3. Select **Build Go Scraper & Validate Python**.
4. Click **Run workflow**.
5. Select the `main` branch and confirm.

### Continuous Integration

Every push to `main` triggers the build and validation steps without executing the scrapers.

The pipeline includes:

- Go compilation.
- Go database integration tests using Testcontainers.
- Python dependency and application validation.

Docker is used by Testcontainers to provide the PostgreSQL environment required by the integration tests.

### Required GitHub Secrets

Production scraping requires the following repository secret:

```text
DATABASE_URL
```

This variable contains the PostgreSQL connection string for Supabase Cloud.

GitHub Actions injects this secret into the Go scraper environment:

```yaml
env:
  DATABASE_URL: ${{ secrets.DATABASE_URL }}
```

The Go application retrieves it using:

```go
os.Getenv("DATABASE_URL")
```

Tests do not require this secret because Testcontainers creates their own temporary PostgreSQL instance.

Never expose database credentials or secret keys in workflow files.

### Streamlit Cloud Secrets

The production dashboard uses Streamlit Cloud Secrets to configure its PostgreSQL connection.

Example:

```toml
[database]
url = "your_production_postgresql_connection_string"
```

The Python application retrieves the connection string using:

```python
st.secrets["database"]["url"]
```

---

## 📁 Project Structure

```text
scraping_offers/
│
├── go/
│   ├── main.go
│   ├── db/
│   ├── models/
│   ├── scrapers/
│   └── bin/
│
├── py/
│   ├── constants.py
│   ├── logger.py
│   ├── utils.py
│   └── db/
│
├── supabase/
│   ├── config.jsonc
│   └── migrations/
│
├── logs/
├── main.py
├── requirements.txt
├── go.mod
├── go.sum
├── package.json
├── package-lock.json
├── .env
├── .gitignore
│
└── .github/
    └── workflows/
        └── ...
```

`node_modules/`, `.venv/`, `.env` and `.streamlit/secrets.toml` are local development files and should not be committed to Git.

The `supabase/` directory, including its migrations, should be version-controlled.

---

## 🛣️ Roadmap

- [x] Implement multi-source job scraping.
- [x] Develop Go scraping engine.
- [x] Migrate JSON storage to SQLite.
- [x] Migrate database to PostgreSQL using Supabase.
- [x] Configure local and production Supabase environments.
- [x] Integrate PostgreSQL with the Streamlit dashboard.
- [x] Automate production scraping through GitHub Actions.
- [x] Implement PostgreSQL integration tests using Testcontainers.
- [ ] Add Grafana monitoring and scraping metrics.
- [ ] Develop a dedicated frontend using a modern JavaScript framework.
- [ ] Replace the Streamlit dashboard.

---

## 📌 Notes

- The dashboard and scraping engine can be executed independently.
- Supabase PostgreSQL is the single source of truth for local development and production.
- Database schema changes should be managed through version-controlled SQL migrations.
- Testcontainers provides isolated PostgreSQL instances for integration testing.
- GitHub Actions handles automated scraping without committing database files to Git.
- Production credentials are managed through GitHub Actions Secrets and Streamlit Cloud Secrets.
- Scraping availability depends on each job board's anti-bot protections and access restrictions.
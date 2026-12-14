# go-schema-cli

An interactive CLI tool (similar to `nest new` / `create-t3-app`) for scaffolding production-ready backend project templates with pre-wired infrastructure modules across **NestJS**, **Express**, **Go (Gin)**, and **Spring Boot**.

## Features

- **Frameworks**: `nestjs`, `express`, `go`, `spring-boot`
- **Database**: `postgres`, `mysql`, `mongodb`, `none`
- **Caching**: `redis`, `memory`, `none`
- **Authentication**: `jwt`, `jwt-rbac`, `oauth2`, `none`
- **Object Storage**: `s3` (AWS S3), `minio` (S3-compatible local), `none`
- **Cross-cutting & DevOps**:
  - Rate limiter middleware (`--rate-limit`)
  - Structured JSON logger (`--logger`)
  - `Dockerfile` & `docker-compose.yml` tailored to your selected services (`--docker`)
  - OpenAPI / Swagger docs (`--swagger`)
  - GitHub Actions CI workflow (`--ci`)
  - Database migrations boilerplate (`--migrations`)
- **Existing Project Generators**:
  - `go-schema g res <name>` (CRUD controller/handler, service, DTO/model, test, + auto-wiring)
  - `go-schema g ctrl|svc|mw <name>` (individual controllers, services, middlewares)
  - `go-schema add <feature>` (add `s3`, `minio`, `redis`, `jwt`, `jwt-rbac`, `oauth2`, `rate-limit`, `logger`, `swagger`, `ci`, `migrations`, `docker` to existing projects)

## Build & Run

```bash
go build -o go-schema ./cmd/go-schema
./go-schema new
```

### Non-interactive usage

```bash
./go-schema new my-api \
  --framework nestjs \
  --db postgres \
  --cache redis \
  --auth jwt-rbac \
  --storage minio \
  --rate-limit \
  --logger \
  --docker \
  --yes
```

### Other commands

```bash
./go-schema list
./go-schema version
```

## Install

The install scripts download the latest published release from GitHub and install the `go-schema` command. Run the command for your platform:

**macOS / Linux**

```sh
curl -sSL https://raw.githubusercontent.com/mastaliyevmm/go-schema-cli/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/mastaliyevmm/go-schema-cli/main/install.ps1 | iex
```

On macOS/Linux, the installer may ask for your password if it needs `sudo` to write to `/usr/local/bin`. On Windows, it installs under your user profile and adds that folder to your User `PATH`; open a new terminal after installation. Verify the installation with:

```sh
go-schema version
```

### Update

To update to the latest published release, run the same install command again for your platform. The installer replaces the existing binary; no separate uninstall is needed.

## Publish a release

After committing and pushing the release workflow and GoReleaser configuration, create and push a version tag to publish a GitHub Release:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow builds Linux, macOS, and Windows binaries for amd64 and arm64 and attaches their archives to the release.

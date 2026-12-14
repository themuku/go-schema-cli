---
name: go-schema-cli
description: >-
  Use go-schema to scaffold backend projects (NestJS, Express, Go, Spring Boot),
  inject infrastructure modules (DB, Redis, S3/MinIO, Auth, GraphQL, gRPC, Zod,
  RabbitMQ, Kafka, Swagger, CI, Docker), and generate resources, resolvers,
  protos, consumers, mappers, and filters in existing projects.
---

# go-schema CLI Skill (AI Agent Guide)

Always run `go-schema` in **non-interactive mode** with `--yes` (for `new`) and `--json` (for all commands) so outputs and errors are structured JSON.

## 1. Discover Capabilities & Inspect Existing Projects

```bash
go-schema list --json
go-schema inspect --dir . --json
```

- `inspect --json` returns `{ "ok": true, "fromManifest": bool, "config": { ... } }` by reading `.go-schema.json` or auto-detecting `package.json`, `go.mod`, or `pom.xml`.

## 2. Scaffold a New Backend Project (`new`)

Never omit `--yes` when calling `new` from a non-TTY agent shell.

```bash
go-schema new <project-name> \
  --framework nestjs|express|go|spring-boot \
  --db postgres|mysql|mongodb|none \
  --cache redis|memory|none \
  --auth jwt|jwt-rbac|oauth2|none \
  --storage s3|minio|none \
  --mq rabbitmq|kafka|none \
  --graphql --grpc --zod --swagger --rate-limit --logger --docker --ci --migrations \
  --yes --json
```

Output:
```json
{
  "ok": true,
  "projectName": "...",
  "framework": "nestjs",
  "outputDir": "/abs/path/...",
  "filesCreated": ["..."]
}
```

## 3. Generate Code Inside an Existing Project (`g` / `generate`)

```bash
go-schema g <type> <name> --dir . --json
```

Supported `<type>` values:
- `res` (`resource`): CRUD controller/handler, service, DTO/model, test (`--no-spec` to skip test, `--no-wire` to skip auto-wiring)
- `ctrl` (`controller`), `svc` (`service`), `mw` (`middleware`)
- `dec` (`decorator`), `filter` (`exc`), `int` (`interceptor`), `map` (`mapper`), `pipe` (`val`), `page` (`pagination`), `ent` (`entity`)
- `rsv` (`resolver` - GraphQL), `proto` (`grpc` - `.proto` + gRPC handler), `consumer` (`sub` - Kafka/RabbitMQ consumer), `schema` (`zod` - validation schema)

## 4. Add Infrastructure to an Existing Project (`add`)

```bash
go-schema add <feature> --dir . --json
```

Supported `<feature>` values: `s3`, `minio`, `redis`, `memory`, `jwt`, `jwt-rbac`, `oauth2`, `rate-limit`, `logger`, `swagger`, `ci`, `migrations`, `docker`, `graphql`, `grpc`, `zod`, `rabbitmq`, `kafka`.

Check `installHint` in the JSON response and run the suggested package manager command (`npm install ...`, `go get ...`, or update `pom.xml`) if needed.

## 5. Customize Project Style & Templates

```bash
go-schema config --dir . --naming kebab|camel|snake --mapper mapstruct|manual --json
go-schema eject --dir . --filter nestjs --json
```

Custom templates placed in `.go-schema/templates/` automatically override built-in templates.

# cmms-api

Go API for maintenance issues, line swaps, and related records. It listens on `localhost:8082`.

## Configuration

Startup loads `.env` with `godotenv` and panics if that file is missing. `JWT_SECRET` must be at least 32 bytes or the process exits.

```bash
cp .env.example .env
```

Set `dsn`, `JWT_SECRET`, and `profile` in the local `.env`. Keep that file uncommitted. Saving a profile writes the `profile` value back into `.env`.

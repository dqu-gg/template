# Template

TypeScript monorepo with an Express API, Vite/React SPA, Drizzle ORM, and Postgres.

## Structure

```
packages/
  server/   Express + TypeScript + Drizzle ORM
  web/      Vite + React + TypeScript
```

## Prerequisites

- Node.js 22+
- Docker (for local Postgres)

## Setup

```bash
# Install dependencies
npm install

# Start Postgres
docker compose up -d

# Configure server environment
cp packages/server/.env.example packages/server/.env

# Push schema to DB (dev shortcut — no migration files)
npm run db:push -w packages/server

# Start both server and web in parallel
npm run dev
```

The API runs on `http://localhost:3001` and the web app on `http://localhost:5173`. Vite proxies `/api/*` requests to the API server.

## Scripts

| Command | Description |
|---|---|
| `npm run dev` | Start server + web in watch mode |
| `npm run build` | Build both packages |
| `npm run typecheck` | Type-check both packages |
| `npm run db:generate -w packages/server` | Generate a new migration from schema changes |
| `npm run db:migrate -w packages/server` | Apply pending migrations |
| `npm run db:push -w packages/server` | Push schema directly (dev only) |
| `npm run db:studio -w packages/server` | Open Drizzle Studio |

## Adding a new route

1. Create `packages/server/src/routes/your-resource.ts`
2. Register it in `packages/server/src/app.ts`:
   ```ts
   import { yourResourceRouter } from './routes/your-resource.js';
   app.use('/your-resource', yourResourceRouter);
   ```

## Adding a new DB table

1. Add the table definition to `packages/server/src/db/schema.ts`
2. Run `npm run db:generate -w packages/server` to create a migration
3. Run `npm run db:migrate -w packages/server` to apply it

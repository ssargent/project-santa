# project-santa

A Holiday Gift Giving Helper Tool! The API is written in Go with chi and Postgres to manage adopted families, their wish lists, and academy members who are shopping for them.

> Note: The repository includes lightweight stand-ins for `github.com/go-chi/chi/v5` and `github.com/jackc/pgx/v5` under `third_party/` so the code can compile offline. When you have network access, remove the `replace` directives in `go.mod` to pull the official modules.

## Running the API

1. Export a `DATABASE_URL` that points to your Postgres instance.
2. Optionally set `PORT` (defaults to `8080`).
3. Start the server:

```bash
go run ./cmd/server
```

## Database layout (v0)

The Postgres store expects the following tables:

```sql
CREATE TABLE families (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    notes TEXT
);

CREATE TABLE family_wishes (
    id SERIAL PRIMARY KEY,
    family_id INTEGER NOT NULL REFERENCES families(id),
    item TEXT NOT NULL,
    details TEXT
);

CREATE TABLE children (
    id SERIAL PRIMARY KEY,
    family_id INTEGER NOT NULL REFERENCES families(id),
    name TEXT NOT NULL,
    age INTEGER NOT NULL,
    pant_size TEXT NOT NULL,
    shirt_size TEXT NOT NULL,
    shoe_size TEXT,
    favorite_color TEXT,
    notes TEXT
);

CREATE TABLE child_wishes (
    id SERIAL PRIMARY KEY,
    child_id INTEGER NOT NULL REFERENCES children(id),
    item TEXT NOT NULL,
    details TEXT
);

CREATE TABLE members (
    id SERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email TEXT NOT NULL
);

CREATE TABLE assignments (
    member_id INTEGER NOT NULL REFERENCES members(id),
    family_id INTEGER NOT NULL REFERENCES families(id),
    PRIMARY KEY (member_id, family_id)
);
```

SQL for the data access layer is defined in `internal/data/sql/queries.sql` and compiled with [`sqlc`](https://sqlc.dev) into the `internal/data/sqlc` package. The repo includes a `sqlc.yaml` config so the generated code can be reproduced when the sqlc CLI is available.

## HTTP surface (v0)

* `GET /families/{familyID}` – returns a family's full wish list, including children, each child's wishes, family-level wishes, and the members assigned to help.
* `GET /members/{memberID}/families` – lists the families assigned to a specific academy member.

A health check is also available at `GET /health`.

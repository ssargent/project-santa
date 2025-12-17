module project-santa

go 1.22.4

require (
	github.com/go-chi/chi/v5 v5.0.11
	github.com/jackc/pgx/v5 v5.6.0
)

replace github.com/go-chi/chi/v5 => ./third_party/github.com/go-chi/chi/v5

replace github.com/jackc/pgx/v5 => ./third_party/github.com/jackc/pgx/v5

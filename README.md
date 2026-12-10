# Nagi Connectors

Official optional connectors for [Nagi](https://github.com/YufeiSun5/Nagi). In Nagi Settings → Connectors, select an ID and version, or import a signed `.nagi-connector` release asset. Connections pin a version. No connector is bundled with Nagi.

| ID | Data source | Connection string example | Parameters |
| --- | --- | --- | --- |
| mysql | MySQL 8.4 | user:password@tcp(db.example:3306)/database?tls=true | ? |
| postgresql | PostgreSQL | postgresql://user:password@db.example/database?sslmode=verify-full | $1 |
| odbc | Installed system ODBC driver | DSN=Example;UID=user;PWD=password | ? |

ODBC requires the matching system driver on the Nagi host. On Linux install unixODBC and the vendor driver. Use a DSN configured for the OS account running Nagi.

Each binary accepts one JSON request on stdin with `dsn`, `operation` (ping, query or execute), `statement` and scalar `params`. It emits a JSON result or error on stdout. Each request owns its connection. Query responses contain column names, positional rows and a truncation flag (1,000 rows or 2 MiB). No implicit write retry or transaction across requests.

Build with Go 1.25 or later using `go build -tags mysql -o mysql-worker .` (or postgresql, odbc). CI checks all three against real services and builds Windows/Linux x64 workers. The release maintainer signs packages with the Ed25519 key trusted by Nagi.

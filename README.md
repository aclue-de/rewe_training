# deposit-service

The exercise project for the AI Enablement Base AI Training.

It is deliberately small: a product catalogue that works, and one endpoint that
does not. Building that endpoint is the exercise.

**Doing the training?** Start with [docs/playbook.md](docs/playbook.md) — every
block with its steps and prompts.

## What you need

| Tool            | Version                       | Needed for                                    |
|-----------------|-------------------------------|-----------------------------------------------|
| Go              | 1.26 or newer                 | everything — building, tests, running          |
| Claude Code CLI | current                       | every exercise in the training                 |
| Git             | any                           | cloning and branching                          |
| An editor       | optional                      | VS Code with the Go extension, or GoLand       |
| Docker          | 24 or newer — optional        | running the service; does not replace Go       |

No build tool and no third-party modules: the Go toolchain is all it takes.

Install steps and a check per tool: [docs/setup.md](docs/setup.md).

## Run

Three ways, same result. Pick one.

### Terminal

```bash
go run .
```

### Editor

Open this folder in VS Code (with the Go extension) or GoLand. Run `main.go`
with the run action above `func main`.

Tests: the run action above each `func Test…`, or `go test ./...` in the
terminal.

### Docker

The image brings its own Go, so this runs the service without one:

```bash
docker compose up --build          # first start, builds the image
docker compose up                  # later starts
docker compose down                # stop it
```

Without compose:

```bash
docker build -t deposit-service .
docker run --rm -p 8080:8080 deposit-service
```

The image build skips the tests. If you have no local Go, a second service runs
the full build in a container instead:

```bash
docker compose run --rm verify
```

Slower than a local build, but the same result. See
[docs/setup.md](docs/setup.md) for the caveats.

## Check that it runs

Open `http://localhost:8080`. The API documentation appears, and every endpoint
can be called from there with **Try it out** — no curl, no Postman.

```bash
curl http://localhost:8080/api/products
```

## Endpoints

| Method | Path                 | Status                    |
|--------|----------------------|---------------------------|
| GET    | `/api/products`      | works                     |
| GET    | `/api/products/{id}` | works                     |
| POST   | `/api/returns`       | **not implemented — 501** |

Request and response formats, deposit rates and the error format:
[docs/api.md](docs/api.md).

## The exercises

The tickets live in [issues/](issues/), so you can work from the repository
alone:

| File | What it asks for |
|------|------------------|
| [01-products-filterable.md](issues/01-products-filterable.md) | narrow the product list down |
| [02-deposit-return.md](issues/02-deposit-return.md) | make `POST /api/returns` work |

The second one is the main exercise. Everything it needs is already there:
`catalog.Repository` resolves an article number, `deposit.Calculator` knows the
rates. `returns.Handler` gets both passed in and answers `501`.

## Build

```bash
go test ./...          # run the tests
go run ./cmd/verify    # format check, vet, tests
gofmt -w .             # format the code
```

## Layout

```
main.go                 entry point, wires the packages together
internal/
  catalog/              what the store sells
  deposit/              what a package is worth
  returns/              what a customer hands back
  apierror/             every failure answers as JSON
  apidocs/              the API documentation at /
cmd/verify/             the full build check
```

Tests sit next to the code they test, as `_test.go` files.

# Go Web App Template

A blank-slate Go web app following the community-standard [`golang-standards/project-layout`](https://github.com/golang-standards/project-layout) conventions. It boots an HTTP server that serves one empty page, reads its port/host from a JSON config file, and has VS Code wired up for formatting, linting, and test coverage out of the box.

### Why?
Because I got tired of remaking basically the same starting point for every web app I wanted to create. This way, one can very quickly spin up a quick and ready to go web server with almost all the bells and whistles - including all the vscode features one (mostly a personal want really) could need.

## Layout

```
.
├── cmd/server/ # main package - entrypoint binary
│   └── main.go
├── internal/ # private application code
│   ├── api/ # api code
│   ├── config/ # config struct + loader
│   └── server/ # http.Server setup, routes, handlers
├── configs/ # default config file
├── .vscode/ # editor settings
├── .golangci.yml # linter configuration
├── Makefile # Makefile entrypoints
└── go.mod
```

## Requirements

- Go 1.26+
- [golangci-lint](https://golangci-lint.run/usage/install/) for `make lint`

## Usage

#### Makefile method:
```bash
make build  # Build the server, outputs to ./bin/server
make run  # Builds and runs with configs/config.local.json
```

#### Go method:
```bash
go build -o bin/server cmd/server # Build the binary
./bin/server -config configs/config.json  # Run the binary
```

> Note: The makefile basically just runs the go commands anyway

The binary takes a single flag:

```
-config string
    path to the JSON config file (default "configs/config.json")
```

See the [config documentation](configs/README.md) to understand more.

## Testing

#### Makefile method:
```bash
make test              # go test -race ./...
make test-coverage     # writes coverage.out and coverage.html
```

#### Go method:
```bash
go test ./... #
```

Tests live alongside the code they cover (`*_test.go` next to the package). `internal/config` and `internal/server` each have their own table-driven tests using only the standard library (`testing`, `net/http/httptest`).


## Making this your own

Obviously, you're not going to want to have a bunch of semi-coherently typed `README.md`s everywhere, you want a fresh repo with a prebuilt web server - much as I don't want to have to remove these everytime I make something new.

To solve this, I've added a `make from-fresh` command. What this does, is it will remove all existing `README.md`s, licenses and git clutter. Leaving you with a fresh, G2G webapp.

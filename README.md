# eoly

Read public eolymp.com problems and contests

`eoly` is a single pure-Go binary. It reads public eolympics data
over plain HTTPS, shapes it into clean records, and prints output that pipes
into the rest of your tools. No API key, nothing to run alongside it.

The same package is also a [resource-URI driver](#use-it-as-a-resource-uri-driver),
so a host program like [ant](https://github.com/tamnd/ant) can address
eolympics as `eolympics://` URIs.

## Install

```bash
go install github.com/tamnd/eolympics-cli/cmd/eoly@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/eolympics-cli/releases), or run
the container image:

```bash
docker run --rm ghcr.io/tamnd/eoly:latest --help
```

## Usage

```bash
eoly list                             # list problems (newest first)
eoly list --difficulty easy -n 20     # easy problems, 20 results
eoly list --difficulty hard           # hard problems only
eoly problem <id>                     # fetch one problem by id
eoly search <query>                   # full-text search problems
eoly problem <id> -o json             # as JSON, ready for jq
eoly --help                           # the whole command tree
```

Every command shares one output contract: `-o table|json|jsonl|csv|tsv|url|raw`,
`--fields` to pick columns, `--template` for a custom line, and `-n` to limit.
The default adapts to where output goes (a table on a terminal, JSONL in a
pipe), so the same command reads well by hand and parses cleanly downstream.

## Commands

| Command | Description |
|---------|-------------|
| `eoly list` | List problems from eolymp.com |
| `eoly problem <id>` | Fetch a single problem by numeric id |
| `eoly search <query>` | Search problems by keyword |

## Serve it

The same operations are available over HTTP and as an MCP tool set for agents,
with no extra code:

```bash
eoly serve --addr :7777    # GET /v1/problem/<id>  returns NDJSON
eoly mcp                   # speak MCP over stdio
```

## Use it as a resource-URI driver

`eoly` registers an `eolympics` domain the way a program registers a
database driver with `database/sql`. A host enables it with one blank import:

```go
import _ "github.com/tamnd/eolympics-cli/eolympics"
```

Then [ant](https://github.com/tamnd/ant) (or any program that links the package)
dereferences `eolympics://` URIs without knowing anything about eolymp.com:

```bash
ant get eolympics://problem/<id>   # fetch the record
ant url eolympics://problem/<id>   # the live https URL
```

## Development

```
cmd/eoly/   thin main: hands cli.NewApp to kit.Run
cli/                 assembles the kit App from the eolympics domain
eolympics/                the library: HTTP client, data models, and domain.go (the driver)
docs/                tago documentation site
```

```bash
make build      # ./bin/eoly
make test       # go test ./...
make vet        # go vet ./...
```

## Releasing

Push a version tag and GitHub Actions runs GoReleaser, which builds the
archives, Linux packages, the multi-arch GHCR image, checksums, SBOMs, and a
cosign signature:

```bash
git tag v0.1.0
git push --tags
```

The Homebrew and Scoop steps self-disable until their tokens exist, so the first
release works with no extra secrets.

## License

Apache-2.0. See [LICENSE](LICENSE).

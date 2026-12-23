# Contributing to DJL Stream

Fixes and improvements are welcome as pull requests against the `develop` branch of [Anthonysu798/djl-stream](https://github.com/Anthonysu798/djl-stream). Everyone taking part is expected to follow the [code of conduct](CODE_OF_CONDUCT.md).

## Before you open a pull request

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/). `make install-hooks` sets up hooks that check your commits for you.

For web changes, from the `web/` directory:

```bash
npm run check                    # Verify your code will pass CI
npm run lint && npm run format   # Auto-fix errors
```

For Go changes, from the repository root:

```bash
make lint && make fmt
go test ./...
```

[AGENTS.md](AGENTS.md) has the longer version: project layout, API and database changes, and what to include in a pull request.

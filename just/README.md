# just.just

This module formats and checks the justfiles in a repository with the formatter
of just.

## Usage

A consumer imports `just.just` with `import?`. Its recipes are flat, and their
names have a prefix. Thus it needs no `.mod.just` shim.

```just
import? '.just/remote/just.just'

# Fetch shared justfiles from osapi-justfiles
fetch:
    #!/usr/bin/env bash
    set -euo pipefail
    sha=$(git ls-remote https://github.com/osapi-io/osapi-justfiles refs/heads/main | cut -f1)
    base="https://raw.githubusercontent.com/osapi-io/osapi-justfiles/$sha"
    mkdir -p .just/remote
    for module in just; do
        curl -sSfL --retry 3 --retry-all-errors "$base/$module/$module.just" -o ".just/remote/$module.just"
    done
    echo "$sha" > .just/remote/VERSION
```

Then run these recipes:

```bash
just fetch            # Download the shared recipe file
just just-fmt         # Reformat every justfile in the repository
just just-fmt-check   # Check formatting, non-zero exit on drift
```

## What it covers

The module formats all `justfile` and `*.just` files in the repository, except
these:

| Skipped        | Why                                                         |
| -------------- | ----------------------------------------------------------- |
| `**/.just/*`   | downloaded modules at any depth, which this repository owns |
| `.worktrees/*` | checkouts of other branches                                 |
| `.claude/*`    | tools generate these files and generate them again          |

## License

The [MIT](../LICENSE) License.

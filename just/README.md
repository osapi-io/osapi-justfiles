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
    src=$(mktemp -d)
    trap 'rm -rf "$src"' EXIT
    for try in 1 2 3; do
        git clone -q --depth 1 https://github.com/osapi-io/osapi-justfiles "$src" && break
        [ "$try" = 3 ] && exit 1
        sleep 10
    done
    sha=$(git -C "$src" rev-parse HEAD)
    mkdir -p .just/remote
    for module in just; do
        cp "$src/$module/$module.just" .just/remote/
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

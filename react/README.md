# react.just

This module builds, lints, formats, and serves a React application with
[Bun](https://bun.sh), [Prettier](https://prettier.io),
[ESLint](https://eslint.org), and [orval](https://orval.dev).

## Usage

A consumer imports `react.just` with `import?`, not with `mod?`. Its recipes are
flat, and their names have a prefix. Thus it needs no `.mod.just` shim.

```just
import? '.just/remote/react.just'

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
    for module in react; do
        cp "$src/$module/$module.just" .just/remote/
    done
    echo "$sha" > .just/remote/VERSION
```

The default of `react_dir` is `.`, the repository root. If the application is in
a different directory, change `react_dir`. See Configuration.

Then run these recipes:

```bash
just fetch              # Download the shared recipe file
just react-deps         # Install dependencies
just react-dev          # Start the development server
just react-build        # Production build
just react-fmt          # Reformat with Prettier
just react-fmt-check    # Check formatting
just react-lint         # Run ESLint
just react-test         # fmt-check, lint, build
just react-generate     # Regenerate the TypeScript SDK with orval
```

## Configuration

| Variable            | Default                 | Purpose                                    |
| ------------------- | ----------------------- | ------------------------------------------ |
| `react_dir`         | `.`                     | Directory that holds the React application |
| `react_fmt_pattern` | `src/**/*.{ts,tsx,css}` | Glob that Prettier formats                 |

To change a variable, set `allow-duplicate-variables`. Then assign the variable
again:

```just
set allow-duplicate-variables := true

import? '.just/remote/react.just'

react_dir := "ui"
```

## License

The [MIT](../LICENSE) License.

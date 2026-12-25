set allow-duplicate-variables

# Justfile formatting recipes run against local recipe files, and markdown
# formatting for this repository's own documentation.

import? '.just/remote/md.just'

# No documentation site, so md formats every markdown file in the repository.
md_site_dir := ""

# List the recipes
default:
    @just --list

# Fetch shared justfiles from osapi-justfiles
#
# It clones the latest commit of main from github.com. The raw URL of a branch
# is cached for five minutes, so a run just after a merge got the old modules
# and said nothing (osapi-io/osapi-justfiles#108). raw.githubusercontent.com
# also answered 503 for more than a minute on 25 December 2026. A clone has
# neither problem. The commit goes to .just/remote/VERSION, so a build records
# what it used.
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
    for module in md; do
        cp "$src/$module/$module.just" .just/remote/
    done
    echo "$sha" > .just/remote/VERSION
    echo "osapi-justfiles $sha"

# Check formatting
test:
    just --justfile just/just.just --working-directory . just-fmt-check
    just md-fmt-check

# Format and lint before committing
ready:
    just --justfile just/just.just --working-directory . just-fmt
    just md-fmt

# ansible.just

This module runs, lints and formats [Ansible](https://docs.ansible.com) content
through [uv](https://docs.astral.sh/uv/). The recipes run from the Ansible
directory of the consumer.

## Usage

A consumer imports `ansible.just` with `import?`, not with `mod?`. Its recipes
are flat, and their names have a prefix. Thus it needs no `.mod.just` shim.

```just
import? '.just/remote/ansible.just'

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
    for module in ansible; do
        cp "$src/$module/$module.just" .just/remote/
    done
    echo "$sha" > .just/remote/VERSION
```

Then run these recipes:

```bash
just fetch                   # Download the shared recipe file
just ansible-deps            # Install Ansible and ansible-lint from uv.lock
just ansible-run <playbook>  # Run playbooks/<playbook>.yml; extra args pass through
just ansible-fmt             # Reformat with ansible-lint's fixes
just ansible-fmt-check       # Check formatting
just ansible-lint            # Run ansible-lint, syntax check included
just ansible-test            # fmt-check, lint
```

The recipes of the consumer name its playbooks:

```just
# Rebuild the fleet
push:
    just ansible-run push -K
```

## Configuration

| Variable            | Default     | Meaning                                         |
| ------------------- | ----------- | ----------------------------------------------- |
| `ansible_dir`       | `ansible`   | The Ansible directory, from the repository root |
| `ansible_playbooks` | `playbooks` | Where playbooks are, inside `ansible_dir`       |

To change a variable, define it again after the import, with
`set allow-duplicate-variables`.

The Ansible directory holds `ansible.cfg`. Ansible reads this file from the
current directory. Thus each recipe runs from the Ansible directory. The
directory also holds a `pyproject.toml` and a `uv.lock`. The `pyproject.toml`
has a dependency on `ansible`, and a dev dependency on `ansible-lint`. The
`uv.lock` pins their versions.

Each recipe runs through `uv run`. The recipes never use an Ansible on the path,
because the recipes cannot know its version.

`ansible-fmt-check` runs only the `yaml` rules of ansible-lint. Thus it fails
only on a format problem. `ansible-fmt` applies all the fixes that ansible-lint
knows. `ansible-lint` reports the problems that remain. Its `syntax-check` rule
parses each playbook. Thus there is no separate recipe for the syntax check.

## License

The [MIT](../LICENSE) License.

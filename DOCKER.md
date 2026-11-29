# git-hours

Utility to calculate working hours using git commits.

Images are published on [GitHub Container Registry](https://github.com/matiboux/git-hours/pkgs/container/git-hours) and [Docker Hub](https://hub.docker.com/r/matiboux/git-hours). Source code and full documentation: [matiboux/git-hours](https://github.com/matiboux/git-hours).

## Quick start

Run it from your git repository:

```bash
docker run --rm -v "$(pwd)":/repo -w /repo matiboux/git-hours
```

The options go after the image name. By default, it reports last month's hours:

```bash
docker run --rm -v "$(pwd)":/repo -w /repo matiboux/git-hours \
  -since 2025-01-01 -before today -author "Jane,John"
```

```text
From "2025-01-01" to "2025-11-30 23:59:59 -0000" : 13h20m9s
```

On Windows PowerShell, use `${PWD}` instead of `$(pwd)`.

## Options

| Option | Description |
| --- | --- |
| `-since`, `-before` | Date range (default: last month) |
| `-author` | Author names, comma-separated |
| `-duration` | Maximum gap between two commits counted as continuous work (default `1h`) |
| `-all` | Include all branches |
| `-reflog` | Include reflog entries |
| `-periods` | Show the list of active periods |
| `-debug` | Show every commit and the interval between them |
| `-version` | Print the version |
| `-help` | Print all options |

See the [README](https://github.com/matiboux/git-hours#detail-options) for examples of each option.

## Tags

| Tag | Description |
| --- | --- |
| `latest` | Latest stable release |
| `X.Y.Z`, `X.Y`, `X` | A specific release (for example `0.1.0`, `0.1`, `0`) |
| `main` | Latest build of the `main` branch |

Pre-release versions are tagged with their full version only. Every image is also tagged with its commit SHA.

## Tips

Shorten the command with a shell alias:

```bash
alias git-hours='docker run --rm -v "$(pwd)":/repo -w /repo matiboux/git-hours'
```

Or use Docker Compose:

```yaml
services:
  git-hours:
    image: matiboux/git-hours:latest
    working_dir: /repo
    volumes:
      - .:/repo
```

```bash
docker compose run --rm git-hours -since 2025-01-01
```

Notes:

- The container runs in UTC, so the default date range and its time zone follow UTC. Pass `-since` and `-before` with an offset (for example `"2025-01-01 00:00:00 +0100"`) to use your own time zone.
- The image is built for `linux/amd64` and `linux/arm64`.

## License

[BSD 3-Clause](https://github.com/matiboux/git-hours/blob/main/LICENSE)

# pcns-exporter

Exporter for collected APC PowerChute Network Shutdown data.

## Runtime

By default, the exporter listens for PCNS UDP packets on `:3052`, stores raw
packet fields by source IP address for `1m`, and serves Prometheus metrics on
`:9820`.

Relevant flags:

```sh
pcns-exporter \
  --pcns-listen-address=:3052 \
  --field-ttl=1m \
  --listen-address=:9820
```

## Development

This project uses [mise](https://mise.jdx.dev/) to manage development tools and
tasks.

Install configured tools:

```sh
mise install
```

Run common tasks:

```sh
mise run build
mise run test
mise run lint
mise run fmt
```

Use `mise run fmt` to format project source files. `mise fmt` formats mise
configuration files only.

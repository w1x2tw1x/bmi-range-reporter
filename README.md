# bmi-range-reporter

A small Go command for reporting adult BMI from metric or imperial measurements. The implementation keeps the arithmetic in one package and exposes both a CLI and an optional HTTP endpoint for quick checks.

## Observed behaviour

- Metric mode accepts `--kg` and `--cm`; values are converted to metres internally.
- Imperial mode accepts `--lb` and `--in`; conversions use exact standard factors.
- Supplying both metric and imperial flags is rejected rather than silently preferring one system.
- Categories follow the conventional adult cut-offs: under 18.5, 18.5-24.9, 25-29.9, and 30 or above.
- The HTTP endpoint mirrors the CLI calculation and returns JSON with `BMI`, `Category`, and `Error` fields when relevant.

## Usage

```sh
go run . --kg 70 --cm 175
```

The command prints a single line:

```text
BMI: 22.9 (healthy range)
```

Imperial input uses the same shape:

```sh
go run . --lb 154 --in 69
```

For the HTTP mode, start the process on a loopback address:

```sh
go run . --serve --addr 127.0.0.1:8080
curl 'http://127.0.0.1:8080/bmi?kg=70&cm=175'
```

The clone line for local development can use `git clone https://github.com/w1x2tw1x/bmi-range-reporter`.

## Notes and limits

- The categories are intended for adults only; paediatric BMI requires age- and sex-specific charts.
- BMI is a screening measure, not a diagnosis, and does not distinguish muscle from fat.
- The CLI does not round inputs; only the printed BMI is formatted to one decimal place.
- The HTTP endpoint currently accepts metric query parameters only in the base tree.
- There is no persistence, configuration file, or network dependency beyond the optional listener.

## Tests

```sh
go test ./...
```

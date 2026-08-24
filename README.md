# bridge-shm

`bridge-shm` is a Go module for **bridge
structural-health monitoring (SHM) vibration analysis**. It imports long-format
sensor time-series (CSV grouped by label) and computes:

- **Signal statistics** — RMS, peak amplitude, discrete Fourier transform (DFT),
  and dominant frequency.
- **Modal parameters** — natural frequency (dominant frequency), damping ratio
  (logarithmic decrement on a decaying-oscillation segment), and a frequency-shift
  damage indicator.
- **Long-term monitoring** — control limits (mean ± k·σ), anomaly detection, and a
  frequency-drop warning against a baseline.

It is pure Go standard library only (no third-party imports).

## HTTP service

By default (no arguments), the binary starts an HTTP server on port 8080:

```sh
go build -o bridge-shm .
./bridge-shm              # starts HTTP on :8080
./bridge-shm serve -addr :9090  # custom port
```

Endpoints:

- `GET  /health` — returns `{"status":"ok"}`
- `POST /api/analyze` — signal statistics (RMS, peak, dominant frequency)
- `POST /api/spectrum` — PSD analysis with windowing
- `POST /api/monitor` — health monitoring with alerts and trend
- `POST /api/report` — full analysis report (JSON or text)

All POST endpoints accept a JSON body with a `series` array:

```json
{
  "series": [
    {"label": "accel", "sample_rate": 32, "data": [0.1, 0.2, ...]}
  ]
}
```

## Docker

```sh
docker build -t bridge-shm .
docker run -d -p 8080:8080 bridge-shm
curl http://localhost:8080/health
```

## CLI usage

Build and run the command-line tool:

```sh
go build -o bridge-shm .
./bridge-shm -series example/vibration.csv
```

Flags:

- `-series <path>` — (required) path to a long-format CSV with header
  `label,samplerate,value`. Rows are grouped by `label`.
- `-baseline <float>` — baseline natural frequency (Hz) used for the damage warning.
- `-drop <float>` — drop-percentage threshold; a warning is printed when the
  measured dominant frequency falls below `baseline * (1 - drop/100)`.

Exit codes:

- `2` — missing `-series` (usage printed to stderr).
- `1` — malformed / unreadable input (clear message to stderr).
- `0` — success; per-series RMS/peak/dominant frequency are printed, the damping
  ratio for any `decay` series, and (with `-baseline`) the frequency-shift warning.

## Example files

The `example/vibration.csv` file contains three deterministic series:

- `accel` — pure 2 Hz sine at 32 Hz sample rate (dominant frequency ≈ 2 Hz).
- `strain` — pure 5 Hz sine at 32 Hz sample rate.
- `decay` — exponentially decaying 3 Hz sine, used to demonstrate damping ratio.

## Library usage

```go
import "bridge-shm/internal/signal"

series, err := signal.ParseSeries("example/vibration.csv")
// series[0].Label, signal.RMS(series[0]), signal.DominantFreq(series[0]) ...
```

See the `internal/signal`, `internal/modal`, and `internal/monitor` packages for
the full exported API.

# brewferm

Brewery fermentation tank controller: glycol jacket cooling, CO2 sparge/vent, recipe stage execution, processing-clock hold windows, and web HMI.

## Build

```bash
make build
make test
```

## Run

```bash
go run ./cmd/brewferm
```

Open http://127.0.0.1:8080/ for the tank HMI dashboard.
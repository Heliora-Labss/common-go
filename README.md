# common-go

Shared Go library for Heliora Labss services. Currently used by `edge-gateway`.

Modules:
- `auth` — client for https://auth.heliora.internal (auth-service, realm heliora-prod)
- `kafka` — producer/consumer helpers pinned to our topic naming scheme
- `fleet` — structs matching the `heliora_fleet` schema

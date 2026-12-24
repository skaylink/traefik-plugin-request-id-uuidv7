# traefik-plugin-request-id-uuidv7

A [Traefik](https://traefik.io) middleware plugin that tags every HTTP request with a request ID in [UUIDv7](https://www.rfc-editor.org/rfc/rfc9562#name-uuid-version-7) format.

For each request, the plugin:

1. Generates a new UUIDv7 (time-ordered, so IDs sort by creation time).
2. Sets it as a request header, so the backend service receives it.
3. Sets the same value as a response header, so the client receives it.

A request ID sent by the client is always replaced with a newly generated one. Clients can't choose or spoof the ID.

## Configuration

| Option               | Type   | Default        | Description                                                                                                  |
|----------------------|--------|----------------|--------------------------------------------------------------------------------------------------------------|
| `headerName`         | string | `X-Request-ID` | Name of the header that carries the request ID.                                                              |
| `enabled`            | bool   | `true`         | Set to `false` to turn the middleware off without removing it from the router.                               |
| `preserveHeaderCase` | bool   | `false`        | Send `headerName` exactly as written (for example `x-request-id`). See [Header name casing](#header-name-casing). |

### Static configuration

Declare the plugin in the Traefik static configuration:

```yaml
experimental:
  plugins:
    request-id-uuidv7:
      moduleName: github.com/METADEVS-GMBH/traefik-plugin-request-id-uuidv7
      version: v0.1.0 # use the release tag you want to deploy
```

### Dynamic configuration

Define the middleware and attach it to a router. File provider (YAML):

```yaml
http:
  routers:
    my-router:
      rule: Host(`example.localhost`)
      service: my-service
      entryPoints:
        - web
      middlewares:
        - request-id

  services:
    my-service:
      loadBalancer:
        servers:
          - url: http://127.0.0.1:5000

  middlewares:
    request-id:
      plugin:
        request-id-uuidv7:
          headerName: X-Request-ID
```

The same middleware with Kubernetes CRDs:

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: request-id
spec:
  plugin:
    request-id-uuidv7:
      headerName: x-request-id
      preserveHeaderCase: true
```

Or with Docker labels:

```yaml
labels:
  - traefik.http.middlewares.request-id.plugin.request-id-uuidv7.headerName=x-request-id
  - traefik.http.middlewares.request-id.plugin.request-id-uuidv7.preserveHeaderCase=true
  - traefik.http.routers.my-router.middlewares=request-id
```

### Header name casing

Go, and therefore Traefik, normalizes header names to their canonical form by default. `x-request-id` and `X-Request-ID` are both sent as `X-Request-Id`. HTTP header names are case-insensitive, so most systems accept this.

If a backend or client compares header names case-sensitively, set `preserveHeaderCase: true`. The plugin then sends `headerName` exactly as configured. It also removes any existing header with the same name in a different case, so only one request ID header is forwarded.

This only affects HTTP/1.1. HTTP/2 and HTTP/3 always send header names in lowercase.

## Local mode

To test changes without publishing a release, load the plugin from a local directory. Place the source at `./plugins-local/src/github.com/METADEVS-GMBH/traefik-plugin-request-id-uuidv7` relative to Traefik's working directory, then use:

```yaml
experimental:
  localPlugins:
    request-id-uuidv7:
      moduleName: github.com/METADEVS-GMBH/traefik-plugin-request-id-uuidv7
```

The dynamic configuration is the same as above.

## Development

Requirements: Go, [golangci-lint](https://golangci-lint.run) v2, and [Yaegi](https://github.com/traefik/yaegi) (the Go interpreter Traefik uses to run plugins).

```sh
make lint        # golangci-lint run
make test        # go test -v -cover ./...
make yaegi_test  # run the tests under Yaegi, as Traefik would
make vendor      # go mod vendor
```

Traefik plugins can't download dependencies at runtime, so the `vendor/` directory must be committed. Run `make vendor` after changing dependencies.

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE).

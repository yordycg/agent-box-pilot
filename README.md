# agent-box-pilot

Repo público y desechable para probar la frontera de la caja `paude` de
`nodo1`: filesystem, credenciales, red y git. No es producto ni plantilla.

## Uso

```bash
go run . version
go run . hello box
go test ./...
```

## La caja

El agente corre dentro de un contenedor Podman rootless de `paude`, sin `$HOME`
del host, sin `~/.ssh`, sin `~/.config/gh` y sin claves reales. La única salida
es un proxy con allowlist (`opencode.ai`, `proxy.golang.org`,
`sum.golang.org`) y una API key dedicada inyectada por el proxy.

- `opencode.json` fija el `baseURL` de OpenCode Go y el sentinel
  `paude-proxy-managed`; la clave real vive en el proxy.
- El agente commitea en `agent/*`; el mensajero del host cosecha la rama,
  empuja y abre el PR con el PAT del host. El checkout del host no cambia.
- La recreación de la caja vive en `dotfiles/provision/agent-box/box`.

## Fuera de alcance

T3 dentro de la caja, auto-merge, PAT dentro de la caja, otros repos.

<!-- box t2 probe -->

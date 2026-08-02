# Vendored go-sentex (HNTerminal patch)

Upstream: https://github.com/edgetools/go-sentex @ v0.1.0

## Patch

`inference.go`: after `context.NewExec`, call `exec.SetMaxCache(512)`.

GoMLX’s default graph-shape cache is 32. Distinct MiniLM sequence lengths
exhaust it mid-poll; later `Embed` calls fail for the process lifetime.
go-sentex does not expose `SetMaxCache`, so the module is vendored under
`replace` until upstream accepts an equivalent knob.

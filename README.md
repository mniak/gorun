# gobuildrun

Builds a Go package on demand and replaces itself with the result, forwarding the remaining arguments. If the build fails it runs the last successful build instead.

```
go install github.com/mniak/gobuildrun@latest
```

## Usage

```
gobuildrun <file.go|directory> [program-args...]
gobuildrun install <file.go|directory> [name]
```

The target can be a `.go` file or a directory inside a Go module. The module is found by walking up to the nearest `go.mod`, and the package is built from there.

- One binary per executable is kept in `~/.local/bin/gobuildrun-bin/<module>-<package path>`.
- The build is atomic: it writes a temporary file and renames it over the previous binary, so a failed build never damages the last good one.
- When the build fails and a previous binary exists, it is run and a warning goes to stderr. Without a previous binary, the exit code of `go build` is returned.
- The process is replaced by the program (`exec`), so exit codes and signals pass through untouched.
- `install` builds the target and copies it to `~/.local/bin/<name>`.

## Wrapper script

```bash
#!/bin/bash
gobuildrun ~/Projects/example/cmd/tool "$@"
```

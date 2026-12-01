module github.com/tannevaled/tamago/ci

go 1.27.4

// tamagoexec is pinned to the commit of go-fleettools/fleettools#521. Bump it
// to the release tag when #521 lands. `go tool`, never `go run ...@version`:
// sum.golang.org lags fresh tags.
tool github.com/go-fleettools/fleettools/cmd/tamagoexec

require (
	github.com/go-fleettools/fleettools v0.206.1-0.20261201135213-993f08e67e1b // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
)

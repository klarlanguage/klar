module github.com/klarlanguage/klar

go 1.27.0

require (
	github.com/ergochat/readline v0.1.3
	github.com/sanity-io/litter v1.5.8
	golang.org/x/sync v0.25.0
	golang.org/x/term v0.48.0
	golang.org/x/tools v0.53.0
)

require (
	github.com/aclements/go-moremath v0.0.0-20241023150245-c8bbc672ef66 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

ignore (
	./docs
	./samples
	./std
	node_modules
)

tool (
	golang.org/x/perf/cmd/benchstat
	golang.org/x/tools/cmd/stringer
)

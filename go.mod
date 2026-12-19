module github.com/datapointchris/weatherboard

go 1.26.8

toolchain go1.26.12

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/datapointchris/goclikit v0.5.3
	github.com/datapointchris/goselfupdate v0.11.2
	github.com/datapointchris/gotermstyle v0.6.0
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
)

ignore ./web/node_modules

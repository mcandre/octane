# octane: MIDI transformer

[![man page](https://badgen.net/static/man/page/yellow?icon=readthedocs)](https://mcandre.github.io/octane/mandoc/octane.html) [![API Docs](https://badgen.net/static/docs/API/007d9c?icon=go)](https://pkg.go.dev/github.com/mcandre/octane) [![License](https://badgen.net/static/license/BSD/ab2b29?icon=freebsd)](LICENSE.md) [![AI](https://badgen.net/static/人/NO%20AI?color=aa4a44)](AI-DECLARATION.md)

# DOWNLOAD

```sh
go install github.com/mcandre/octane/cmd/octane@latest
```

## Prerequisites

* a [C++](https://isocpp.org/) compiler

### FreeBSD

* Enable `snd_uaudio` driver

### Linux

* [ALSA](https://www.alsa-project.org/wiki/Main_Page)

## Postinstall

Register output of `go env GOBIN` to `PATH` environment variable.

For details on building from source, see [DEVELOPMENT](DEVELOPMENT.md).

# RESOURCES

Prior art, personal plugs, and tools for developing applications (including non-music projects)!

* [gomidi](https://gitlab.com/gomidi) - Go MIDI framework
* [mcandre/linters](https://github.com/mcandre/linters) - curated linter collection

🏎️

# reflagt

[![Github Actions Workflow Status](https://github.com/bdreece/reflagt/actions/workflows/build.yml/badge.svg)](https://github.com/bdreece/reflagt/actions/workflows/build.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bdreece/reflagt.svg)](https://pkg.go.dev/github.com/bdreece/reflagt)

Reflection-based extensions for the Go standard library [flag] package.

## Installation

```sh
go get -u gopkg.in/bdreece/reflagt.v1
```

## Usage

```go
var flags struct {
    Port        int           `flag:"port" usage:"http port"`
    JwtSecret   string        `flag:"jwt.secret" usage:"jwt secret"`
    JwtLifetime time.Duration `flag:"jwt.lifetime" usage:"jwt lifetime"`
}

func init() {
    reflagt.StructVar(&flags)
    flag.Parse()
}

func main() {
    // use flags...
}
```

[flag]: https://pkg.go.dev/flag

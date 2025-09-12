# sterlo - (st)ructured (er)rors and (lo)gging

This is a very basic and crude implementation of a package that unifies the `slog` and `errors` standard library packages.

This package enables you to:

- Create errors that can hold structured logging attributes (`slog.Attr`)
- Wrap errors in new errors (with more attributes)
- Log these errors via functions that wrap `slog`

## Example

```go
package main

import (
	"log/slog"
	"os"

	"github.com/sveinnthorarins/sterlo"
)

func setup() error {
	// example variables
	var err error
	var mode string
	var instanceId int

	if mode == "unsupported" {
		return sterlo.NewError(
			"unsupported mode encountered",
			slog.Int("instanceId", instanceId),
		)
	}

	// perform some setup
	// ...

	if err != nil {
		return sterlo.NewErrorWrap(
			err,
			"error setting up",
			slog.String("mode", mode),
			slog.Int("instanceId", instanceId),
		)
	}

	return nil
}

func main() {
	// configure a JSON handler as the default slog handler, if desired
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelInfo,
	})))

	err := setup()
	if err != nil {
		sterlo.Log(slog.LevelError, err)
		os.Exit(1)
	}

	// continue execution
	// ...
}
```

## Versions and future

I don't have any further plans for this package at this moment.

I am using it for myself in a couple of projects and just wanted to openly publish it.

I will be updating it as I see fit and needed.

Versions will strictly follow semantic versioning. Note that major version number 0 indicates a developmental stage where versions can/will include breaking changes.

Despite major version being 0, the package still works and is very useful, but it is a crude implementation that was quickly developed for my use case without much thought, general testing and/or performance optimizing.

## License

This project is licensed under the MIT license - see the [LICENSE](LICENSE) file for details.

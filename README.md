# sterlo - (st)ructured (er)rors and (lo)gging

This is a very basic and crude implementation of a package that unifies the `slog` and `errors` standard library packages.

This package enables you to:

- Create errors that can hold structured logging attributes (`slog.Attr`)
- Wrap errors in new errors (with more attributes)
- Log these errors via functions that wrap `slog`

## Versions and future

I don't have any further plans for this package at this moment.

I am using it for myself in a couple of projects and just wanted to openly publish this basic v0.1.0 version.

If I publish further versions they will strictly follow semantic versioning.

Current major version is 0 to indicate that this is a crude implementation that was quickly developed for my use case without much thought, general testing and/or performance optimizing.

## License

This project is licensed under the MIT license - see the [LICENSE](LICENSE) file for details.

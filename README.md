# monwire

API contracts shared by [monbooru](https://github.com/monbooru/monbooru) and its related apps, as a Go module: request and response types, constants, error codes and validation.

monbooru, monloader, monworker and their plugins import it. monsender, which is not written in Go, uses `send/words.json`, generated from the `send` package.

## Packages

- `monwire` (root) - app names, default ports, API scopes, common error codes, and the error and health responses.
- `pair` - the pairing API between two apps: routes, request and status types, error codes.
- `send` - the monloader API for sending downloads and following them, used by monsender and monbooru: requests, jobs, items, states, outcomes, error codes, and the supported sites, galleries and folders.
- `loader` - the rest of the `/api/v1` API between monbooru and monloader: lookups, pushes, tag rules, PTR (Public Tag Repository).
- `worker` - the monworker `/v1` API: model descriptions, tagging, upscaling, and an HTTP client. `worker/workertest` provides a fake worker for tests.
- `plugin` - the `plugin.toml` manifest: parsing and validation of slots, grants, events, settings and plugin names. `plugin.Host` describes what an app offers to plugins (slots, events, environment variables, headers); `plugin.Monbooru` is the one for monbooru. Also covers the buttons of contract 1 plugins.
- `registry` - the registry's signed manifest: public key, signature verification and file checksums.
- `install` - the install states of themes, plugins, models and workers.
- `booru` - ratings, built-in tag categories, and the file extensions monbooru accepts.
- `tagname` - tag name normalization, with test vectors in `tagnames.json`.

## Compatibility

Existing names and values are not changed, so that different versions of the apps keep working together. New fields are optional.

## Development

- `make words` regenerates `send/words.json` after a change in `send`. A test fails if the file is out of date.

## License

[AGPL-3.0](LICENSE).

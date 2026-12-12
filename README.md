# Audiobookshelf for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `audiobookshelf.wasm`.

```sh
cliamp plugins install cliamp/provider-audiobookshelf
cliamp plugins setup audiobookshelf
cliamp --provider audiobookshelf
```

Set `url` to the server base URL. Supply `token` or both `user` and `password`. Use a comma-separated `libraries` list to select libraries. The provider supports books, podcasts, chapters, position and progress reports.

For a local server, add its literal IP and port to `[plugins] allowed_private_addresses` in `config.toml`. For example:

```toml
[plugins]
allowed_private_addresses = ["127.0.0.1:13378"]
```

## Configuration

Use `[plugins.audiobookshelf]` in `config.toml` for ordinary settings. `cliamp plugins setup audiobookshelf` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `url` | Plugin config |
| `token` | Credential store |
| `user` | Plugin config |
| `password` | Credential store |
| `libraries` | Plugin config |

The module requests these permissions: `provider`, `http`, `credentials`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./audiobookshelf.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update audiobookshelf`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).

# Keyring CLI

The entry point in `cmd/keyring` passes arguments to `internal/keyring`. The MCP server and CLI use the same local inventory. The build embeds the sibling Dashboard bundle before compiling the binary.

From this directory, after installing the Dashboard dependencies, run

```sh
npm run build
npm test
./bin/keyring --help
./bin/keyring list
```

Use `keyring snapshot` for a searchable HTML snapshot. It contains account metadata. Keep it private. Use `keyring serve` for interactive MCP sessions.

`keyring legacy` lists older npm records separately. Version 0.1 did not record whether the user entered the token or imported a CLI session, so both stay out of the main inventory. Old encrypted values remain accessible through the local desktop prompt using their original names.

GitHub repository listing requires a named token and returns up to 30 names. It never falls back to the current CLI account.

# Authentication and credential storage

Get a developer token from the AutoDL console → Account → Settings → Developer Token. Container Instance Pro APIs require personal or enterprise identity verification.

```sh
export AUTODL_TOKEN='your-developer-token'
# PowerShell:
# $env:AUTODL_TOKEN = 'your-developer-token'
autodl account balance
```

For local persistence, run:

```sh
autodl config set-token
```

At the hidden terminal prompt, paste the token and press Enter. With redirected
stdin, the command reads until EOF. A successful save confirms storage without
printing the token. Use `autodl account balance` to verify the token.

The default store is the **system keyring** (Windows Credential Manager, macOS
Keychain, or Linux Secret Service via D-Bus with an unlocked `login`
collection). Credentials use service `autodl-cli` and account
`developer-token`. If the keyring is unavailable, set `AUTODL_TOKEN` for the
process or explicitly select a plaintext file with `--config PATH`.

The CLI checks `--token`, then `AUTODL_TOKEN`, then the configured store. With
`--config PATH`, the store is that plaintext file. Write it with
`autodl config set-token --config PATH`. New files have mode `0600` on Unix and
inherit the user's directory ACLs on Windows.

When upgrading from v0.1.0, run `autodl config set-token` to save your token in
the keyring. Verify access before removing the old file. To keep using the old
file, pass its path with `--config`. The v0.1.0 defaults were
`$XDG_CONFIG_HOME/autodl/config.json` or `~/.config/autodl/config.json` on Linux,
`~/Library/Application Support/autodl/config.json` on macOS, and
`%AppData%\autodl\config.json` on Windows.

[Back to the README](../README.md).

# Folio

Right-click up to 16 files in Omarchy’s Files app, choose **Share → ClipSend…**,
then select a paired device. Esc cancels the picker. Folio shows the transfer
result in its status bar.

With `clipsend` on Folio’s PATH, run these commands from the repository root:

```sh
plugin_dir="${XDG_DATA_HOME:-$HOME/.local/share}/folio/plugins/clipsend"
install -d -m 755 "$plugin_dir"
install -m 644 integrations/folio/manifest.json "$plugin_dir/manifest.json"
install -m 755 integrations/send-files.sh "$plugin_dir/send"
```

Press F5 in Folio to reload plugins.

# Flea file manager

Right-click up to 16 local files, choose **Actions → Send with ClipSend**, then
pick a paired device. Flea shows the transfer result in Jobs.

With ClipSend installed, run these commands from the repository root:

```sh
scripts_dir="${XDG_CONFIG_HOME:-$HOME/.config}/flea/scripts"
mkdir -p "$scripts_dir"
install -m 755 integrations/send-files.sh "$scripts_dir/Send with ClipSend"
```

If the Actions menu is hidden, enable it in Flea’s menu settings.

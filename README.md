# ClipSend

Send text, clipboard images, and files between Linux and your paired iPhone or
iPad. Tap a notification to receive in ClipSend, then explicitly Copy, Share, or
Save. No LocalSend or Shortcuts, automatic clipboard monitoring, exported text
files, or permanent message history.

**Native receiver.** Direct delivery, notification opening, and Copy have been
tested on physical iPhone and iPad devices. The iOS app currently requires a signed developer installation;
public distribution and hosted customer enrollment are not yet available; see [release readiness](docs/RELEASE.md).

## Daily use

```sh
clipsend iphone
clipsend ipad
clipsend iphone --text "https://example.com"
clipsend send ipad --text "Meet downstairs"
printf 'A link or some text' | clipsend send ipad --stdin
clipsend ipad "$PWD/photo.png" "$PWD/document.pdf"
clipsend iphone --screenshot
clipsend send ipad --screenshot
clipsend iphone --screenshot --dry-run
clipsend iphone --dry-run
clipsend send ipad --dry-run "trip photo.png" notes.pdf
```

`--screenshot` sends the most recently modified Omarchy screenshot from
`Screenshots` in your XDG Pictures directory (default `~/Pictures/Screenshots`).
It sends the original PNG with its filename intact and leaves the clipboard
alone. If the latest screenshot is unreadable or over five minutes old, take
a new one or pass a file path explicitly. Use `--screenshot` on its own
without `--text`, `--stdin`, or file paths.

Use `--dry-run` after the device and before any files to preview a send locally.
It shows the paired alias, up to 80 characters of text and the full character
count, or file names, byte sizes, image dimensions when available, and the batch
total. Clipboard, `--stdin`, and `--text` inputs work as usual. The preview
doesn’t change the clipboard, contact the device, or send a notification.

For delivery, the computer and device must be on the same local IPv4 network. Keep the computer
awake and the command running until the device confirms receipt. Text is UTF-8,
up to 64,000 bytes. A send can contain up to 16 files, with a 128 MiB limit per
file and 256 MiB per batch. Relative file paths resolve from your current directory. With no file
arguments, screenshot, or explicit text input, the command reads clipboard text or a PNG image
on demand. `--text` sends its argument exactly as supplied, including whitespace,
Unicode, and newlines, without reading or changing the clipboard. It uses the same
64,000-byte UTF-8 text limit and validation as other text sends. It cannot be
combined with `--stdin` or file attachments; `--text ""` is invalid and never falls
back to the clipboard.
Each send expires after two minutes. The command reports
**Received** after the app validates and acknowledges the complete delivery; it does not claim that you
have copied or pasted it. Cancellation or expiry means receipt was not confirmed.

When the app is already open it can discover the send directly. Otherwise, tapping a generic
notification opens ClipSend to retrieve it. Each send and notification targets only
the named paired device. Notification service failure does not
prevent opening the app manually while the send is pending.

On Omarchy, right-click files and choose **Share → ClipSend…** in
[Folio](integrations/folio/README.md) or **Actions → Send with ClipSend** in
[Flea](integrations/flea/README.md), then select a paired device.

## Optional desktop panel

The [Omarchy plugin](integrations/omarchy/README.md) provides Send, Inbox, and
Devices tabs. It uses the same Go binary, pairings, and aliases as the CLI. Open
it with its bar icon or `omarchy-shell shell summon clipsend.omarchy '{}'`.

Choose a device and **Send clipboard**, choose files, or drop files on the
ClipSend bar icon and confirm the destination in the panel. Transfers show
progress and support cancellation. Failed sends offer an explicit retry.
Retrying the clipboard reads its current contents.

Turn on **Receive on this computer** in Inbox to send back from iOS. In ClipSend,
expand **Send to a computer**, or choose **ClipSend** in another app's Share menu.
The Share extension sends directly to a paired, receiving computer. Receiving
starts off on first use. Its toggle is remembered across ClipSend and shell restarts;
closing the panel leaves receiving on. Turning it off keeps it off after restarts.

Send a single text item, URL, or supported image to paste it directly into the
focused Linux app. ClipSend uses `wl-copy` once after receipt. Text and URLs
stay plain text. Screenshots and photos go on the clipboard as PNG. The desktop
notification confirms the copy without taking keyboard focus.

Other files and multi-item deliveries open Inbox and leave the clipboard alone.
If copying fails, the delivery still appears in Inbox. You can copy again, open,
save, or clear items there. Save keeps the original bytes and refuses to
overwrite an existing file.

While the panel is running, ordinary CLI sends delegate to its private local
socket, so existing aliases continue to work with receiving enabled. There is no
separate system service to install.

## Install and pair

The desktop build needs Go 1.26+ and Linux. Run the build commands from a clone
of this repository and ensure `~/.local/bin` is on your `PATH`. Clipboard reading uses `wl-clipboard`
in a Wayland session; `--stdin` works independently of the clipboard.

```sh
go build -trimpath -o clipsend .
mkdir -p ~/.local/bin
ln -s "$PWD/clipsend" ~/.local/bin/clipsend
clipsend pair iphone
```

Install the [native iOS app](native/ios/README.md) and choose **Set up ClipSend**.
Setup requests notification permission, checks local-network discovery, then offers
the pairing scanner. Camera permission is requested when you scan. Denied access
has an Open Settings action; setup checks again when you return. You can explicitly
continue without alerts and receive with the app open.

Scan the terminal QR code, then approve the named device on the computer. The CLI
offers an optional test notification after pairing (requires notification configuration
below): put the device on its Home
Screen before accepting the test. Pairing expires in five minutes. If camera access is unavailable,
`clipsend pair iphone --code` prints pairing content for the app’s Paste pairing code
action. `--qr /path/to/pair.png` additionally creates a private QR image for scanning; the command removes that image when pairing ends.

```sh
clipsend devices
clipsend rename iphone mobile
clipsend unpair mobile
clipsend doctor
```

Choose a unique name when pairing each device, such as `iphone`, `ipad`, or
`family-phone`. These are stored pairing names, not built-in device types or shell
aliases. Aliases are exact, case-insensitive names. Unpairing deletes the device credential
and revokes its access to the computer. Forgetting a computer in the mobile app
removes its locally saved pairing. If you lose a device, unpair it on each computer.

If several supported local networks are active, run `clipsend doctor` and pass
`--host <local-IP>` to pairing or sending. This avoids guessing which network your
phone is on. Multicast/Bonjour must be permitted for foreground discovery; wake
notifications also carry direct local endpoint information. Guest Wi-Fi client
isolation can prevent direct delivery.

Pairing and sends listen on TCP port **53318**, bound to the chosen LAN address.
Allow that port from your trusted local subnet through the computer's firewall.
The panel shares its receiving listener with outgoing sends; pairing temporarily
pauses receiving and restores it afterward. Standalone operations need the port
to be available. `--port PORT` selects an explicitly allowed alternative.
The CLI never changes firewall rules itself. It listens while pairing, sending,
or while panel receiving is enabled; no router port forwarding is needed. Push notifications use outbound
HTTPS to Apple or your configured relay.

## Version

Run `clipsend --version` or `clipsend -V` to print the build version and,
when available, the first seven characters of the Git commit. For example,
`clipsend 1.2.0 (a3f8c21)`. Builds without Git metadata print just the name
and version. Neither command needs Git or a paired device.

## Shell completion

ClipSend uses Cobra for commands, options, help, and generated shell completion:

```sh
clipsend completion bash
clipsend completion zsh
clipsend completion fish
clipsend completion powershell
```

Completion reads the local pairing store without creating or updating it. It never
contacts devices, starts a listener, reads the clipboard, or sends notifications.
`clipsend ip<Tab>` suggests `iphone` and `ipad` only if those aliases are paired.
Aliases also complete after `send`, `unpair`, and the first argument of `rename`;
the new name in `rename` is free text. Matching ignores case. Renames and unpairing
are reflected immediately. Missing or unreadable pairing data only disables device
suggestions; command and flag completion remains available.

After the device, both send forms complete file paths, including quoted paths
containing spaces. Options keep their existing placement: after the alias, before
the first file. Anything after that first file remains an attachment argument;
`--` explicitly ends options. `--qr` completes file paths too.

For Bash, install `bash-completion` and generate a saved script:

```sh
mkdir -p ~/.local/completions
clipsend completion bash > ~/.local/completions/clipsend.bash
```

Add this near your other completions in `~/.bashrc`:

```bash
# ClipSend Completion
[ -f "$HOME/.local/completions/clipsend.bash" ] && source "$HOME/.local/completions/clipsend.bash"
```

Remove any source line for the old handwritten script, and remove old copies from
`~/.local/share/bash-completion/completions/clipsend` or
`/etc/bash_completion.d/clipsend` if you installed it there. Replace its registration
once in an existing shell:

```bash
complete -r clipsend 2>/dev/null || true
unset -f _clipsend_complete
source ~/.bashrc
```

New shells load the saved script directly. Paired aliases are queried at completion
time, so pairing or renaming devices does not require regenerating the script.
After upgrading the CLI, regenerate the saved script using the command above.
The tracked `completions/clipsend.bash` is also generated; refresh it after CLI
changes with `go run . completion bash > completions/clipsend.bash`.

For other shells:

```sh
# Zsh: place _clipsend in a directory on $fpath, then enable compinit in ~/.zshrc.
mkdir -p ~/.zsh/completions
clipsend completion zsh > ~/.zsh/completions/_clipsend
# Add to ~/.zshrc: fpath=(~/.zsh/completions $fpath)
#                 autoload -Uz compinit && compinit

# Fish:
mkdir -p ~/.config/fish/completions
clipsend completion fish > ~/.config/fish/completions/clipsend.fish
```

In PowerShell, add `clipsend completion powershell | Out-String | Invoke-Expression`
to `$PROFILE`. All scripts come from Cobra's built-in generators.

Use `clipsend --help` or `clipsend send --help` for command help. For compatibility,
the older alias-first help forms (`clipsend ipad --help`, `clipsend send ipad --help`,
and `clipsend pair ipad --help`) still print help and exit with status 1. Normal
command help and successful operations exit 0; errors exit 1.

## Notifications

Notifications are optional: foreground delivery works without them. Configure
either direct APNs access for a personal Apple developer installation or an
operator-provided hosted relay. Neither route sends clipboard text through Apple.

### Hosted relay

With a hosted notification service, the desktop client does not need an Apple
developer account or APNs private key.
A separately operated [notification service](internal/relay/README.md) holds those
credentials and accepts scoped installation credentials. The service sends fixed
alert text and opaque computer/transfer IDs plus local connection endpoints. It
never receives clipboard text or device-pairing secrets.

Public hosting and automatic customer enrollment are not deployed. For a private
installation, the operator provisions a scoped credential and supplies a mode `0600`
file containing:

```json
{"url":"https://notify.example.com","token":"REPLACE_WITH_OPERATOR_ISSUED_INSTALLATION_TOKEN"}
```

Import it with `clipsend relay /path/to/private-config.json`. For local operator
work, HTTP is accepted only on a numeric loopback address; remote services require
verified HTTPS. Installing the client never starts a background daemon.

### Personal Apple developer installation

An operator who owns an APNs key can send notifications directly from the CLI,
without a running relay process. Keep the service configuration described in
[the operator guide](internal/relay/README.md) in a private file, then import:

```json
{"operatorConfig":"/absolute/path/to/operator.json","token":"REPLACE_WITH_SCOPED_CREDENTIAL"}
```

`operatorConfig` and `url` are mutually exclusive. The operator file and APNs key
must remain private and outside the repository. The scoped credential must match
the paired computer and signed app bundle. Direct sends use the same notification
validation and TLS transport as the service. Service rate limits apply to the
hosted HTTP endpoint; direct operator sends are trusted local operations.

## Data and trust

Desktop identity, paired-device credentials and notification routing live in
`$XDG_CONFIG_HOME/clipsend-native` (default `~/.config/clipsend-native`). This is a
separate store from the prior release. Files are private and written atomically.
The phone stores paired credentials in Keychain, shared only with its signed
Share extension. Text remains in memory. Attachments use private temporary files
for streaming, integrity checks, previews, and sharing; they are not automatically
exported to Photos, Files, or Downloads. Clearing a delivery removes its temporary
attachments. Stale mobile temporary files are removed at the next app launch.
The desktop inbox lives under `$XDG_CACHE_HOME/clipsend/inbox` (normally
`~/.cache/clipsend/inbox`), is capped at 32 deliveries and 256 MiB including pending
uploads, and clears on process exit or restart. Incomplete uploads expire after
two minutes; completed desktop deliveries expire after 24 hours. The OS clipboard and
clipboard history can retain copied content after you clear Inbox. Explicit Save or
Share creates a copy controlled by the chosen destination.

A scanned invitation pins the computer's certificate. Subsequent direct transfers
require both that TLS pin and the device's bearer credential. Bonjour discovery
and push metadata never grant trust by themselves. See [protocol](docs/PROTOCOL.md)
and [security boundaries](docs/SECURITY.md).

## Development and releases

```sh
go test -race -timeout 120s ./...
go vet ./...
# Go tests also exercise generated Bash via real readline when Python 3 and
# bash-completion are available; those are development-only test dependencies.
bash native/ios/scripts/check.sh
bash scripts/build-release.sh v0.1.0
```

The release script builds Linux amd64/arm64 executables and checksums in ignored
`dist/`. Generated Bash completion is in `completions/clipsend.bash`. Native builds use the
existing Swift/xtool workflow; private signing materials never belong in the repo.
Use the documented [device build](native/ios/README.md#install-on-a-device) so both
the app and Share extension receive the correct signing identities.

An opt-in integration suite exercises the real LAN listener, CLI, QR decoding,
mock notification service and pinned receiver. It uses disposable credentials,
not your clipboard or paired devices. It needs a single eligible LAN and `zbarimg`:

```sh
CLIPSEND_NETWORK_TEST=1 go test -race -run TestNative -timeout 40s .
go build -race -o /tmp/clipsend-check .
CLIPSEND_TEST_BINARY=/tmp/clipsend-check go test -race -count=1 -timeout 60s ./integration/ui
node integrations/omarchy/State.test.cjs
```

[Release readiness](docs/RELEASE.md) distinguishes automated evidence from device
acceptance, service operation, and App Store distribution.

#!/bin/bash
set -euo pipefail
export PATH="$PATH:$HOME/.local/bin"

if (( $# < 1 || $# > 16 )); then
    echo 'Select 1 to 16 files.' >&2
    exit 1
fi

for path in "$@"; do
    if [[ $path != /* || ! -f $path ]]; then
        echo 'Select regular local files.' >&2
        exit 1
    fi
done

devices=$(clipsend devices)
aliases=()
options=()
while IFS= read -r row; do
    [[ $row == *$'\t'* ]] || continue
    alias=${row%%$'\t'*}
    [[ -n $alias && $alias != -* ]] || continue
    aliases+=("$alias")
    options+=("󰌸"$'\t'"$alias")
done <<< "$devices"

if (( ${#aliases[@]} == 0 )); then
    echo 'Pair a device in ClipSend first.' >&2
    exit 1
fi

if target=$(omarchy menu select 'Send to' "${options[@]}"); then
    for alias in "${aliases[@]}"; do
        if [[ $target == "$alias" ]]; then
            if [[ -n ${FOLIO_PLUGIN_DIR:-} ]]; then
                # Folio reads JSON on stdout and shows stderr on failure.
                clipsend send "$alias" -- "$@" >/dev/null
                echo '{"notice":"Sent."}'
                exit 0
            fi
            exec clipsend send "$alias" -- "$@"
        fi
    done
    echo 'Choose a paired device.' >&2
    exit 1
else
    status=$?
    if (( status == 1 )); then
        exit 0
    fi
    echo 'Could not open the device picker.' >&2
    exit "$status"
fi

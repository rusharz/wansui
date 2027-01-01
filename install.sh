#!/usr/bin/env bash
# Builds wansui and its WhatsApp helper, and installs both.
#
#   ./install.sh               into ~/.local/bin
#   BIN=/some/dir ./install.sh elsewhere
#
# Your login and settings are not touched. A wansui that runs keeps running; start it again for the
# new version.
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
bin=${BIN:-$HOME/.local/bin}

case ${1:-} in
    "") ;;
    -h | --help) sed -n '2,8s/^# \{0,1\}//p' "$0"; exit 0 ;;
    *) echo "install.sh: unknown option $1 (see --help)" >&2; exit 2 ;;
esac

missing=0
need() {
    command -v "$1" >/dev/null && return
    echo "missing: $1 ($2)" >&2
    missing=1
}
need blood "the Blood compiler, https://github.com/anomalyco/blood"
need clang "Blood builds with it; version 16 or newer"
need go "for the WhatsApp helper, https://go.dev/dl"
[ "$missing" = 0 ] || exit 1

mkdir -p -- "$bin"
bin=$(cd -- "$bin" && pwd)
# Built beside where they go, so that moving them there is one step and never leaves half a program.
tmp=$(mktemp -d -- "$bin/.wansui-install.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT

echo "building the WhatsApp helper (the first time, Go downloads its libraries)..."
(cd helper && CGO_ENABLED=0 go build -trimpath -o "$tmp/uc-whatsapp" .)
echo "building wansui..."
blood build -o "$tmp/wansui"
"$tmp/wansui" --version >/dev/null

# Only when both are built.
mv -f -- "$tmp/uc-whatsapp" "$bin/uc-whatsapp"
mv -f -- "$tmp/wansui" "$bin/wansui"
echo "installed wansui and uc-whatsapp in $bin"

# For the browser: the "Join Chat" and "Open app" buttons of WhatsApp's pages are whatsapp: links.
apps=${XDG_DATA_HOME:-$HOME/.local/share}/applications
mkdir -p -- "$apps"
# xdg-open does not understand quotes on desktops it doesn't know, so they are only put where needed.
# In them, \ " ` and $ need two backslashes in this file, \ itself four, and % is doubled.
case $bin in
    *[!A-Za-z0-9/._+-]*) exe=\"$(printf '%s' "$bin/wansui" | sed 's/\\/\\\\\\\\/g; s/["`$]/\\\\&/g; s/%/%%/g')\" ;;
    *) exe=$bin/wansui ;;
esac
cat >"$tmp/wansui.desktop" <<END
[Desktop Entry]
Type=Application
Name=wansui
Comment=WhatsApp in the terminal
Exec=$exe --open %u
Terminal=false
NoDisplay=true
MimeType=x-scheme-handler/whatsapp;
END
mv -f -- "$tmp/wansui.desktop" "$apps/wansui.desktop"
if command -v update-desktop-database >/dev/null; then update-desktop-database -q "$apps" || true; fi
if command -v xdg-mime >/dev/null; then
    now=$(xdg-mime query default x-scheme-handler/whatsapp || true)
    case $now in
        wansui.desktop) ;;
        "") xdg-mime default wansui.desktop x-scheme-handler/whatsapp || true ;;
        *) echo "WhatsApp links from the browser open in ${now%.desktop}. To open them in wansui:"
           echo "    xdg-mime default wansui.desktop x-scheme-handler/whatsapp" ;;
    esac
fi

for tool in "mpv:sound and video" "notify-send:notifications" "xdg-open:opening links and files"; do
    command -v "${tool%%:*}" >/dev/null || echo "optional: ${tool%%:*} is not here (${tool#*:})"
done
command -v wl-paste >/dev/null || command -v xclip >/dev/null || echo "optional: wl-clipboard or xclip is not here (pasting pictures)"

case ":$PATH:" in
    *":$bin:"*) echo "run: wansui" ;;
    *) found=$(command -v wansui || true)
       if [ -n "$found" ] && [ "$found" -ef "$bin/wansui" ]; then echo "run: wansui"
       else echo "$bin is not in your PATH; add it, or run: $bin/wansui"; fi ;;
esac

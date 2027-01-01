# wansui

WhatsApp in the terminal, written in [Blood](https://github.com/anomalyco/blood). A WhatsApp-only
remake of [underchat](https://github.com/tarilka0gg/underchat).

Chats with unread counts, pictures (real pixels in kitty, Ghostty and underterm, half blocks elsewhere),
answers, reactions, editing, deleting, @mentions, files, voice messages, moving stickers and those with
sound, search, notifications,
typing and online state, the pinned, archived and muted chats of your phone (`m` mutes one there too), and a blur for the
chat list (`b`). `?` shows every key.

![wansui showing a group chat with a photo, reactions, a voice message and a poll](docs/screenshot.png)

The people and chats in the picture are made up.

## Install

    ./install.sh

It builds two programs and puts them in `~/.local/bin` (or in `$BIN`). It needs Blood, Clang 16+ and Go.

- **wansui** is all of the app, in Blood.
- **uc-whatsapp**, in `helper/`, is underchat's own helper, changed to show names in @mentions,
  to give stickers their sound, to join groups by link and to mute chats. It does WhatsApp's encryption
  and protocol, through the Go library [whatsmeow](https://github.com/tulir/whatsmeow).

wansui looks for the helper in `$WANSUI_HELPER`, then beside itself, then in the `PATH`.

Then run `wansui`, and link it like WhatsApp Web: by QR code or with your phone number.
WhatsApp does not support other clients, and may block accounts that use them.

Optional: `mpv` for sound and video, `wl-clipboard` or `xclip` to paste pictures, `notify-send` and
`xdg-open`.

## Links from the browser

WhatsApp's pages (`https://chat.whatsapp.com/...`, `https://wa.me/...`) have a button that opens the app.
`./install.sh` makes wansui that app, unless another one is already; then it prints the command that
changes it. The link opens in the wansui that runs, or else in a new terminal window: `$TERMINAL` if it
is set, or the first one found.

- An invite to a group shows its name and members, and asks before joining.
- A link to a number opens the chat. Words that come with it are put in the input line, not sent.

`wansui LINK` does the same from a shell, and `L` on a message with such a link opens it here.
Links to channels, and the short `wa.me/message` and `wa.me/qr` ones, can't be opened.

## Memory

About 60 to 70 MB in all, measured on Linux in the first minutes after starting:

| | |
|---|---|
| `wansui` | 23 MB |
| `uc-whatsapp` | 38 to 48 MB |

It grows with use: wansui keeps up to about 64 MB of the pictures it has shown, then lets go of those
not seen for longest. Videos play in `mpv`, which is not counted here.
Moving stickers are read one frame at a time. They play three times while in view, and for as long as
they are picked; that takes some processor time, and none while the window is away.

## Files

| | |
|---|---|
| `~/.local/share/wansui/whatsapp/` | the login and the messages. Whoever has it can read your WhatsApp. |
| `~/.local/share/wansui/helper.log` | what the helper reports |
| `~/.config/wansui/config` | notifications, blur and layout |

## Not here

From underchat: Telegram, Discord, calls, several accounts, the command line and MCP server, more
windows on one session, video inside the terminal, and the sticker and GIF picker. Polls can be
read, not voted in. WhatsApp's own drawn (Lottie) stickers can't be shown.

## Working on it

    blood check && blood lint && blood test
    cd helper && go test ./...

`tests/fake_helper.py` stands in for the helper with made-up chats:

    WANSUI_HELPER=$PWD/tests/fake_helper.py XDG_DATA_HOME=/tmp/wansui blood run

With `FAKE_DEMO=1` too, it has the chats of the screenshot.

| | |
|---|---|
| `model` `wire` | chats and messages; the helper's JSON lines |
| `app` `keys` `draft` | the state and what changes it. They only ask for outside work. |
| `talk` `view` `pictures` `moving` `qr` | drawing |
| `phone` `table` | pinned, archived and muted chats, read from a copy of the helper's database |
| `visit` | WhatsApp's links, and the way from a later wansui to the one that runs |
| `link` `desktop` `main` | the helper process, the desktop, the loop |

## Licence

MIT, see `LICENSE`. `helper/` is `helpers/whatsapp` of underchat at commit `d5886da` (2026-12-24),
copyright tarilka0gg, also MIT: see `helper/LICENSE`.

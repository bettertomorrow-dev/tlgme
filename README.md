# TlgMe

`tlgme` sends plain-text or formatted Telegram messages and can wait for replies.

## Install

Install the latest release with Homebrew on macOS or Linux:

```bash
brew install --cask bettertomorrow-dev/tap/tlgme
```

Or run the installer for the latest release. On macOS and Linux, it asks whether
to install globally with `sudo` or for the current user. On a first install, it
can open TlgMe's setup right away.

```bash
curl -fsSL https://raw.githubusercontent.com/bettertomorrow-dev/tlgme/main/install.sh | bash
```

In PowerShell on Windows:

```powershell
irm https://raw.githubusercontent.com/bettertomorrow-dev/tlgme/main/install.ps1 | iex
```

To try the installer locally without downloading anything or changing your
computer, run a preview from a repository checkout:

```bash
bash ./install.sh --preview --scenario first --platform darwin --arch arm64
bash ./install.sh --preview --scenario update --platform linux --arch amd64
```

```powershell
.\install.ps1 -Preview -Scenario First -Architecture arm64
.\install.ps1 -Preview -Scenario Update -Architecture amd64
```

Prebuilt archives for macOS, Linux, and Windows are also available from
[GitHub Releases](https://github.com/bettertomorrow-dev/tlgme/releases). Verify the installation with:

```bash
tlgme --version
```

## First run

Create a bot through [@BotFather](https://t.me/BotFather) with `/newbot`, then run:

```bash
tlgme
```

The setup wizard is a chat with the tool itself. It greets you with the current
version, asks you to paste the bot token (masked as bullets, never echoed),
and checks it against Telegram. It then shows the bot's username, asks you to
send `/start` to the bot in a private chat, and waits five minutes. When
`/start` arrives, it saves the settings, sends a test message to your chat,
and prints the commands you can use. If `/start` doesn't arrive in time, press
Enter to wait another five minutes or Ctrl+C to give up (exit code 130).

The finished transcript stays in your terminal history, and Ctrl+C works at
any step. If the Telegram API is unreachable, the wizard shows the CLI
commands for setting the token and chat ID directly instead.

On Linux, macOS, and WSL, the config lives at
`$XDG_CONFIG_HOME/tlgme/config.json`, or `~/.config/tlgme/config.json` when
`XDG_CONFIG_HOME` is unset. On native Windows, it lives at
`%AppData%\tlgme\config.json`. The config also stores the bot's username. On
Unix-like systems, the file is created with mode `0600`. Windows uses the
access controls of the user profile.

If either setting is missing, running `tlgme` resumes setup and asks
only for the missing value. A token from `TG_BOT_TOKEN` or `--token` is used
for the session but never written to the config. Once setup is complete,
running the command without arguments shows help.

If `tlgme` is not on your `PATH`, the wizard shows an export line
for zsh, bash, or fish. It never edits shell files.

The wizard needs an interactive terminal to read a missing token. For scripts,
provide `TG_BOT_TOKEN`, `--token`, or save it first with `--set-token`.

Commands that need settings (`--text`, `--prompt`, `--learn`) write
`tlgme: not configured: missing <what>` to stderr and exit 3 when a required
value is unavailable from flags, environment, or saved config.

## Send a message

```bash
tlgme --text "The agent finished the task"
tlgme --text "Tests passed on $HOST"
tlgme --text "The agent finished the task" --silent
```

Text must be passed with `--text`. Positional messages are not supported. Add
`--silent` to suppress the Telegram notification sound. The setting applies to
this send only and is not saved in the config.

## Format a message

Messages and captions parse Telegram HTML by default, so formatting needs no
extra flag. HTML is usually simpler for agents because fewer characters need
escaping:

```bash
tlgme --text '<b>Build passed</b>
Branch: <code>feature/formatting</code>
<a href="https://github.com/bettertomorrow-dev/tlgme">Repository</a>'
```

HTML supports bold, italic, underline, strikethrough, spoilers, links, inline
code, code blocks, and block quotations. Use literal newlines for line breaks.
Escape dynamic text with `&lt;`, `&gt;`, and `&amp;`, and attribute quotes with
`&quot;`. Telegram accepts only its documented HTML tags, not arbitrary HTML.

For literal text, including unescaped angle brackets or HTML you want displayed
as source, use `--parse-mode plain`:

```bash
tlgme --parse-mode plain --text '<b>This stays literal</b> and 2 < 3'
```

This changes the previous plain-text default. Escape dynamic content for HTML,
or select `plain` when sending verbatim text. There is no format autodetection.

Choose `--parse-mode MarkdownV2` for Telegram's Markdown syntax. It is not
ordinary Markdown. For example:

```bash
tlgme --parse-mode MarkdownV2 --text '*Build passed* on `main`\!'
```

Outside code and link targets, escape these characters and backslashes with a
backslash: `` _ * [ ] ( ) ~ ` > # + - = | { } . ! ``. See the
[Telegram formatting reference](https://core.telegram.org/bots/api#formatting-options)
for syntax and context-specific escaping rules.

The selected mode also applies to attachment captions and prompt questions.
Button-answer edits preserve formatting and append the answer as literal text.
Check-ins and timeout notices remain plain text.

Telegram limits ordinary messages to 4096 characters and captions to 1024 after parsing
formatting. Plain captions are checked locally by Unicode character count;
Telegram validates formatted lengths and markup. Invalid markup fails with an
error, without a plain-text retry. Dry runs show the selected mode but cannot
validate Telegram markup or its parsed length.

## Send a Rich Message

Choose `--rich` explicitly for a structured report or native table. Use a UTF-8
file or `-` for stdin. Keep ordinary notifications and questions on `--text`.

```bash
tlgme --rich - --retry 0 <<'EOF_MD'
# Build times

| Step | Seconds |
| --- | ---: |
| Compile | 25 |
| Test | 15 |
EOF_MD

tlgme --rich report.md --silent
tlgme --rich-html report.html
tlgme --rich-html - --dry-run < report.html
```

Each command stands alone. Rich Markdown supports pipe tables with a header
and separator row, lists, quotes, fenced code, `$$E=mc^2$$` and
`<details><summary>More</summary>Notes</details>`. Use Rich HTML for finer
control over tables. Keep MarkdownV2 escaping out of Rich Markdown.

[Telegram limits](https://core.telegram.org/bots/api#rich-message-formatting-options)
include 32,768 text characters including formula source and emoji alternatives,
500 blocks including nested blocks, list items and table rows, 16 nesting
levels, 20 columns per table and 50 media attachments. TlgMe accepts up to
1 MiB of raw markup. Telegram checks the parsed limits and syntax.
`--dry-run` only checks local input and reports the rich format.

TlgMe sends one [sendRichMessage](https://core.telegram.org/bots/api#sendrichmessage)
request per attempt using either Markdown or HTML. It accepts no raw block
JSON or media uploads in this mode. Omit `--text`, `--parse-mode`, attachments
and `--prompt`. Use `--retry 0` for one attempt. If delivery is uncertain,
do not resend. If `tlgme --help` lacks `--rich`, use a current checkout build
or report the missing feature. Never substitute a padded table or screenshot.

## Send an image or file

```bash
tlgme --text "Chart regenerated" --image /tmp/chart.png
tlgme --image https://example.com/build.png
tlgme --text "Coverage report" --file ./coverage.html
tlgme --text "Report" --file - --filename report.pdf < report.pdf
```

`--image` sends an inline Telegram photo. `--file` sends a document without
recompressing it and accepts any file type. Use `--file` for PDFs, logs,
archives, source files, and screenshots whose text must remain sharp.

Both flags accept an HTTP(S) URL, a file path, a base64 `data:` URI, raw
base64, or `-` for stdin. Only one attachment can be sent at a time.
`--filename` overrides the name shown in Telegram. It is mainly useful for
stdin and base64 payloads; paths and URLs supply a name automatically.

`--text` is the attachment caption and is limited to 1024 characters. If an
`--image` upload is over 10 MB or is not an image, the command warns and sends
it as a file instead. Uploads have a 60-second timeout.

TlgMe retries transient Telegram send failures twice by default. Use `--retry N` to
choose the number of additional attempts, including `--retry 0` to send once.
The wait between retries is 1, 2, 4, 8, 16, then 30 seconds, unless Telegram
returns a `retry_after` value. A connection can fail after Telegram accepts a
message, so retrying a transport failure may produce a duplicate message.

## Validate a send without sending it

Add `--dry-run` to any send command to resolve settings and
the outgoing payload without contacting Telegram:

```bash
tlgme --text "Chart regenerated" --image /tmp/chart.png --dry-run
```

It prints the resolved target, message or caption length, attachment type,
filename, byte size, parse mode, prompt state, and button count. Length fields
report UTF-8 source bytes, including any markup. It reads local files,
base64 data, data URIs, and stdin as usual. URL attachments are not downloaded
and report `byte-size: unknown`. Dry runs require both configured settings,
never print the bot token, skip the background update check, and do not write
configuration or update-cache files.

## Ask for a reply

Add `--prompt` to send a question and wait for the answer:

```bash
answer=$(tlgme --text "Which environment should I deploy to?" --prompt)
```

The command waits up to five minutes for a plain-text reply and prints the
reply on stdout. The bot reacts with 👀 to the reply. Use `--timeout` with a
Go duration when a different initial wait fits the job:

```bash
answer=$(tlgme --text "Which environment should I deploy to?" --prompt \
  --timeout 90s)
```

`--timeout` defaults to `5m` and accepts values such as `30s`, `2m`, and
`1h`. It only applies to `--prompt` and must be greater than zero. For waits
of more than 30 seconds, the bot sends its check-in 30 seconds before the
deadline. Shorter waits skip the check-in. A reaction still adds five minutes
after a check-in.

Add preset answers with repeatable `--button` flags:

```bash
answer=$(tlgme --text "Proceed with deploy?" --prompt \
  --button Yes --button No)
```

A button tap removes the buttons, appends `Answer: <label>` to the question,
reacts with 👍, and prints the label on stdout. A text reply still works when
buttons are present.

An image or file can carry the question. Button answers update its caption:

```bash
answer=$(tlgme --text "Does this look right?" --image /tmp/preview.png \
  --prompt --button Yes --button "Needs changes")
```

Prompt questions can also be sent silently:

```bash
answer=$(tlgme --text "Proceed with deploy?" --prompt --silent)
```

About 30 seconds before the deadline, the bot sends a check-in message when
the configured wait is long enough. React to it with any emoji to add five
minutes. This can repeat. On timeout, the bot
removes the buttons, sends `Request timed out waiting for a reply.`, writes an
error to stderr, and exits nonzero without writing to stdout.

For a silent prompt, the check-in and timeout notice are silent as well.
Callback acknowledgements, reactions, and message edits keep their normal
behavior.

Prompt mode requires a numeric private or group chat ID. Channel usernames are
valid send targets but cannot receive prompts.

## Exit codes

`tlgme` uses stable process exit codes for scripts and agents:

| Code | Meaning |
| ---: | --- |
| 0 | The command completed successfully. |
| 1 | A local or internal failure occurred. |
| 2 | The command arguments or input payload are invalid. |
| 3 | A required bot token or chat ID is missing. |
| 4 | A prompt timed out waiting for an answer. |
| 5 | Telegram, GitHub Releases, or another external service failed. |
| 130 | The command was interrupted with Ctrl+C, SIGTERM, or context cancellation. |

## Override or replace settings

Environment variables are the weakest source, saved config overrides them, and
command-line overrides are strongest:

```bash
TG_BOT_TOKEN=temporary TG_CHAT_ID=42 tlgme --text "Hello"
tlgme --token temporary --chat-id 42 --text "Hello"
```

`TG_CHAT_ID` and `--chat-id` accept a nonzero numeric ID or an `@channel`
username.

Save new values without contacting Telegram:

```bash
tlgme --set-token TOKEN
tlgme --set-chat-id 42
tlgme --set-token TOKEN --set-chat-id @alerts
```

These flags update only the fields you provide. `--set-token` checks only that
the value is not empty. `--set-chat-id` checks its format. Passing a token on
the command line can leave it in shell history and the process list.

To replace the saved private chat through Telegram, run:

```bash
tlgme --learn
```

Then send `/start` to the bot. Learning and prompt modes use Telegram long
polling and cannot run while the bot has an active webhook. Press Ctrl+C to
stop waiting.

## Updates

Once a day, `tlgme` checks the latest GitHub Release after finishing the
requested command. When an update is available, it writes a notice to stderr:

```text
TlgMe update available: 0.1.2 → 0.1.3
https://github.com/bettertomorrow-dev/tlgme/releases/tag/v0.1.3

Run:
tlgme --update
```

The URL is bright cyan, italic, and clickable in terminals that support color
and hyperlinks. Redirected output receives the plain URL. The notice never
changes the result of a Telegram send, and prompt answers remain the only
content written to stdout.

The release check is cached for 24 hours. Set `TLGME_NO_UPDATE_CHECK=1` to
disable automatic checks. You can still request an update explicitly:

```bash
tlgme --update
```

Homebrew installations are upgraded through `brew upgrade --cask
bettertomorrow-dev/tap/tlgme`. Direct installations download the release for
the current operating system and architecture, verify its published SHA-256
checksum, and replace the executable. The updater supports the same macOS,
Linux, and Windows targets published on the Releases page.

## Skill

This repository ships the [`tlg` skill](skills/tlg/SKILL.md), which teaches
agents to send completion pings, formatted summaries, and questions through `tlgme`.
Install it from
[skills/tlg](https://github.com/bettertomorrow-dev/tlgme/tree/main/skills/tlg).

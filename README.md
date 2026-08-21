# study-bot

Personal Telegram bot that turns lecture text, photos, and voice notes into structured Markdown study notes via Claude, GPT, or Gemini, then saves them to Google Drive for [Obsidian](https://obsidian.md).

One authorized owner. One Submission at a time. Swap the AI Provider at runtime without redeploying.

> **Status:** early development. The pipeline described below is the product target; the repo is still being built.

## How it works

```
Telegram (text / photo / audio / album)
        │
        ▼
  Submission orchestrator
        │
        ▼
  AI Provider (Claude, GPT, or Gemini)
        │
        ▼
  Study Note (Markdown)
        │
        ▼
  Google Drive  →  Obsidian
```

You send what you captured after class. The bot acknowledges immediately, generates a Study Note (summary, key concepts, exercises, solutions), uploads it to a Drive folder your vault already syncs, and replies with the file link.

Speed is not a goal. Correctness is.

## What counts as a Submission

| You send | Result |
|---|---|
| Text | One Study Note |
| One photo (caption optional) | One Study Note |
| Telegram album of photos | **One** Study Note from all photos together |
| Photos one-by-one (not grouped) | One Study Note **each** |
| Voice note or audio file | One Study Note from *your* speech |

Video is out of scope. If a video sneaks into an album, it is ignored and the photos still generate a note. Audio is you dictating — not a recording of the lecture.

Only one Submission is processed at a time. Send another while it is working and the bot asks you to wait.

## Commands

| Command | Effect |
|---|---|
| `/start` | Confirms the bot is up |
| `/model` | Shows the active Provider |
| `/model gemini` | Switch to Gemini (default) |
| `/model claude` | Switch to Claude |
| `/model gpt` | Switch to GPT |

The command switches **Provider** (`claude`, `gpt`, `gemini`), not a vendor model id. The choice is stored in a local JSON file and survives restarts. Anyone who is not the owner gets `Bot de uso pessoal.` and nothing is processed.

## Study Note

Every note uses the same Markdown shape, regardless of Provider:

- YAML frontmatter: `title`, `date`, `tags`, `source`, `provider`
- `Resumo`
- `Conceitos-chave`
- `Exercícios` (at least four, labelled fácil / médio / difícil)
- `Resoluções`

Files are named `YYYY-MM-DD-slug.md`. A second note with the same title on the same day becomes `-2`, then `-3` — never overwritten.

If Drive fails after generation, the bot attaches the `.md` in Telegram and keeps a local copy until upload succeeds.

## Stack

- **Go** — single binary, low footprint
- **Telegram** — long polling (no public URL, DNS, or TLS)
- **Providers** — Anthropic, OpenAI, Google Gemini behind one interface
- **Google Drive** — owner OAuth, not a service account
- **Deploy** — systemd on a 24/7 VPS (Lightsail or similar)

Packages outside the AI layer must not import a vendor SDK. Telegram replies to the owner are Portuguese; code, comments, and docs are English.

## Configuration

Environment variables (`.env` or systemd). Copy `.env.example` to `.env` and fill in real values.

| Variable | Purpose |
|---|---|
| `TELEGRAM_BOT_TOKEN` | BotFather token |
| `ALLOWED_TELEGRAM_USER_ID` | Numeric Telegram id of the single owner |
| `DEFAULT_AI_PROVIDER` | `gemini`, `claude`, or `gpt` (default: `gemini`) |
| `GEMINI_API_KEY` | Google AI Studio key (required if Gemini is used) |
| `ANTHROPIC_API_KEY` | Optional unless Claude is used |
| `OPENAI_API_KEY` | Optional unless GPT is used |
| `GOOGLE_DRIVE_FOLDER_ID` | Destination folder in the owner's Drive |
| `STATE_FILE_PATH` | JSON file that persists the active Provider |

The process refuses to start if the default Provider’s key is missing. API keys are never logged or sent to Telegram.

## Development

Requires Go 1.26+.

```bash
go run ./cmd
```

## Out of scope (v1)

Multi-user access, a web UI, editing existing notes, video, flashcards, streaming the model reply into Telegram, and routing a different Provider per media type.

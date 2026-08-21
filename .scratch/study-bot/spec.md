# Spec — Multi-Provider AI Study Bot

**Status:** ready-for-agent

**Project language:** English. Code, comments, identifiers, tests, docs, commit messages, and this spec are written in English. Telegram replies to the owner and the Study Note template headings stay in Portuguese (the owner's working language). Do not mix the two.

---

## Problem Statement

The owner leaves class with text, photos of the board, or an audio note they dictated, and needs structured study material (summary, key concepts, exercises, and solutions) in Obsidian on computer and phone. Doing that by hand is slow. Locking the pipeline to a single AI vendor makes it hard to switch when quality, price, or availability changes. Recording the lecture on video is not allowed; the bot must work from what the owner can capture or dictate afterwards.

## Solution

A personal Telegram bot receives a Submission (text, photo, audio, or a photo Album), generates one Study Note in Markdown through a swappable AI Provider (Claude, GPT, or Gemini), and uploads it to a Drive folder on the owner's Google account, which Obsidian already syncs. The owner switches the active Provider with a command, without redeploying. Anyone who is not the owner is refused. Slowness is acceptable: the bot acknowledges immediately and delivers the result later.

## User Stories

1. As an owner, I want to open the bot and send `/start`, so that I know it is alive and listening only to me.
2. As an owner, I want to send a block of lecture text, so that I receive one Study Note without retyping the structure by hand.
3. As an owner, I want that Study Note to follow a fixed Markdown template (frontmatter, summary, key concepts, exercises, solutions), so that every note looks the same in Obsidian regardless of which Provider wrote it.
4. As an owner, I want at least four numbered exercises with difficulty (fácil, médio, or difícil) and matching solutions, so that I can practice from the same note.
5. As an owner, I want a short Title on the note, so that I can find it in the Obsidian file list.
6. As an owner, I want tags for subject and subtopics in the frontmatter, so that I can filter notes in Obsidian.
7. As an owner, I want `source` and `provider` in the frontmatter, so that later I can compare quality across Providers and media types.
8. As an owner, I want to send a photo of the board or a slide, so that the visual content becomes a Study Note.
9. As an owner, I want to add a caption to a photo, so that extra context I type travels with the Submission.
10. As an owner, I want to send several photos as a Telegram Album, so that I get one Study Note of the whole set instead of one file per slide.
11. As an owner, I want photos I send one by one (not grouped) to stay separate Submissions, so that unrelated shots never get fused by guesswork.
12. As an owner, I want a video that sneaks into an Album to be ignored with a short warning, so that the photos still become a note and I am not punished for Telegram’s mixed groups.
13. As an owner, I want an Album that contains only video to be refused clearly, so that I understand nothing was generated.
14. As an owner, I want to send a voice note instead of typing, so that a thought I remember after class still becomes a Study Note.
15. As an owner, I want to send an audio file the same way as a voice note, so that I am not limited to Telegram’s voice-note button.
16. As an owner, I want audio to mean my own speech, so that the bot is useful even though recording the lecture is not allowed.
17. As an owner, I want the transcription of my audio to disappear after the note is generated, so that Obsidian only holds the Study Note, not a second raw-text artifact.
18. As an owner, I want a confirmation as soon as I send something, so that I do not resend while the Provider is still working.
19. As an owner, I want to wait as long as it takes, so that correctness matters more than speed.
20. As an owner, I want only one Submission processed at a time, so that two overlapping sends cannot produce duplicate notes or a torn Album.
21. As an owner, I want a clear “still generating the previous note” reply if I send another Submission too soon, so that I know to retry later instead of assuming the bot died.
22. As an owner, I want `/model gemini`, `/model claude`, and `/model gpt` to switch the active Provider, so that I can change AI without a redeploy.
23. As an owner, I want the bot to confirm which Provider is now active, so that I know what will handle the next Submission.
24. As an owner, I want a clear warning if I switch to a Provider whose API key is missing, so that I do not send a Submission that cannot be fulfilled.
25. As an owner, I want the Provider I chose to survive a process restart, so that I do not have to `/model` again after a VPS reboot.
26. As an owner, I want Gemini to be the default Provider on first boot, so that text, photo, and audio work natively without extra setup.
27. As an owner, I want the same active Provider to handle every Submission type, so that `/model` means “who generates the note now”, not a maze of per-media rules.
28. As an owner, I want to switch Provider by short name (`claude`, `gpt`, `gemini`), not by a vendor model id, so that I am not coupled to strings that vendors rename.
29. As an owner, I want a Study Note to appear in my Google Drive folder, so that Obsidian on the computer (Drive Desktop) and on the phone (Remotely Save) both see it.
30. As an owner, I want the bot to reply with the Drive link after a successful upload, so that I can open the note immediately.
31. As an owner, I want files named `YYYY-MM-DD-slug.md`, so that the vault sorts by day and stays readable.
32. As an owner, I want a second note with the same Title on the same day to become `…-2.md` (then `-3`), so that an afternoon Submission never overwrites the morning one.
33. As an owner, I want a local copy on the VPS to remain until Drive confirms the upload, so that a flaky network does not throw away a paid generation.
34. As an owner, I want the `.md` attached in Telegram if Drive fails after generation, so that I still have the note without resending the Submission.
35. As an owner, I want the bot to retry the Drive upload a few times without rushing, so that a transient 5xx can succeed without me doing anything.
36. As an owner, I want a readable error if transcription, generation, or upload fails for good, so that I know what to do next and the bot process stays up.
37. As a non-owner, I want a one-line refusal (`Bot de uso pessoal.`), so that I understand this is not a public bot and I stop retrying.
38. As a non-owner, I want my Submission not to be processed, so that I cannot spend the owner's API quota or write to the owner's Drive.
39. As an owner, I want API keys never to appear in logs or in Telegram errors, so that a screenshot or a log file cannot leak secrets.
40. As an owner, I want the bot to fail fast at startup if the default Provider’s key is missing, so that I do not discover the misconfig on the first real Submission.
41. As an owner, I want Claude to generate a Study Note from text and from photos, so that I can compare quality with Gemini.
42. As an owner, I want GPT to generate a Study Note from text and from photos, for the same reason.
43. As an owner, I want an audio Submission with Claude (or GPT without a native-audio model) to still produce a Study Note, so that switching Provider does not disable voice notes.
44. As an owner, I want that fallback to transcribe privately and then call the Provider’s text path, so that I still get one Study Note and never see a transcript file.
45. As an owner, I want Gemini audio to go straight into the model (no separate transcription step), so that the default path stays simple.
46. As an owner, I want the system prompt that defines the Markdown shape to be shared across Providers, so that switching AI does not change the template.
47. As an owner, I want packages outside the AI layer to ignore which vendor SDK is in use, so that adding or replacing a Provider does not rewrite Telegram or Drive.
48. As an owner, I want the bot to run as a single binary under systemd on a 24/7 VPS with Telegram long polling, so that I do not need a public URL, DNS, or TLS.
49. As an owner, I want to complete Google OAuth once on my machine and copy the refresh token to the VPS, so that files in Drive belong to my account and Obsidian keeps working.
50. As an owner, I want optional Provider keys (Claude/GPT) to be omitable, so that I can start with only Gemini configured.
51. As an owner, I want `/model` with an unknown name to be rejected clearly, so that a typo does not silently keep the previous Provider.
52. As an owner, I want to ask which Provider is active (for example `/model` with no argument), so that I can check state after a restart.
53. As an owner, I want a photo without caption to still generate a note, so that I am not forced to type when the image is enough.
54. As an owner, I want the Album caption (usually on the first photo) to apply to the whole Submission, so that one hint covers all slides.
55. As an owner, I want the bot to ignore commands and media from other chats/groups I did not authorize, so that a forwarded group mention cannot trigger generation.
56. As an owner, I want generation errors to tell me it was the Provider, not “something failed”, so that I can retry or switch Provider.
57. As an owner, I want Drive errors to tell me it was storage, and still attach the `.md`, so that I can drop the file into Obsidian by hand if needed.
58. As an owner, I want the process to stay up if one Submission blows up, so that I do not SSH into the VPS after every bad photo.
59. As an owner, I want a date in the note frontmatter equal to the day the Submission was processed, so that the note’s `date` matches the filename prefix.
60. As an owner, I want no web app, no multi-user accounts, no video support, no flashcards, and no streaming of the model output into Telegram, so that v1 stays a personal pipeline I can actually finish.

## Implementation Decisions

- **Language standard is English** for everything the project owns: Go code, comments, identifiers, tests, logs (except quoted user-facing copy), documentation, and commit messages. Telegram copy shown to the owner is Portuguese. Study Note section headings are Portuguese, as in the template below. Generated note body follows the language of the Submission (typically Portuguese).
- Go; a single binary; Telegram via long polling (`telebot` or equivalent). No webhook, domain, or TLS in v1.
- Deploy: binary + systemd on a 24/7 VPS (Lightsail or equivalent). Development on WSL. Docker is not required.
- Configuration via environment variables. Active Provider state in a JSON file at `STATE_FILE_PATH`. No BoltDB/SQLite.
- A single Owner, identified by `ALLOWED_TELEGRAM_USER_ID`. Any other ID receives the short refusal and the Submission never enters the pipeline.
- The bot processes one Submission at a time. A concurrent arrival is refused with a busy message; there is no queue.
- Immediate ack describing what arrived (text / N photos / audio) and that the note is being generated. Result (link, attachment, or error) in a later message. No Markdown streaming.
- Submission = a standalone text, photo, or audio message, or a Telegram Album (`media_group_id`). Photos sent in sequence without grouping are distinct Submissions. There is no session and no “end of class” command.
- Album: wait for the group to close (short buffer timeout), then one generation with every photo. Video in the group is ignored with a warning. A group with no photos is refused.
- Submission caption: the isolated photo’s caption, or the Album caption (usually on the first item).
- The Study Note destination is the folder `GOOGLE_DRIVE_FOLDER_ID` on the owner’s Google account, authenticated with the owner’s OAuth (refresh token on the VPS disk). No service account in v1.
- Filename: `YYYY-MM-DD-slug.md`. Collision in the Drive folder: suffix `-2`, `-3`, never overwrite. No time and no UUID in the name.
- A local copy of the Study Note remains until Drive confirms the upload. A few unhurried upload retries. If Drive fails for good, attach the `.md` in Telegram and report the error.
- One active Provider for every Submission type. Initial default: Gemini. Runtime switch via `/model <name>`. The concrete vendor model id is adapter config, not the owner’s choice.
- Three Providers behind the same interface: Claude, GPT, Gemini. Packages outside the AI layer must not import a vendor SDK.
- Audio with an `AudioCapable` Provider (Gemini) goes native. Otherwise: private transcription (Whisper or equivalent) and then the text path. The transcription is not persisted.
- The system prompt that defines the Markdown shape is shared once; each adapter only embeds it in that API’s request format.
- Boot validation: the default Provider’s key must exist, or the process exits with a clear error.
- API keys are never logged or sent to Telegram.
- AI-layer contract (stable shape from planning; a single photo is the N=1 case):

```go
type Provider interface {
    Name() string // "claude" | "gpt" | "gemini"
    SummarizeText(ctx context.Context, text string) (StudyNote, error)
    SummarizeImages(ctx context.Context, images []Image, caption string) (StudyNote, error)
}

type AudioCapable interface {
    Provider
    SummarizeAudio(ctx context.Context, audio []byte, mimeType string) (StudyNote, error)
}

type Image struct {
    Bytes    []byte
    MIMEType string
}

type StudyNote struct {
    Title    string
    Tags     []string
    Markdown string
}
```

- Every `StudyNote.Markdown` follows exactly this template (Portuguese headings are product copy, not the project language):

```markdown
---
title: "<short topic title>"
date: <YYYY-MM-DD>
tags: [<subject>, <relevant subtopics>]
source: <text | image | audio>
provider: <claude | gpt | gemini>
---

# <title>

## Resumo
...

## Conceitos-chave
...

## Exercícios
(at least 4, each labelled fácil/médio/difícil)

## Resoluções
(same order, step by step)
```

- A name registry is the only place that decides “which Provider now”. Type-assert `AudioCapable` in the orchestrator, not in the Telegram handler.
- The Submission orchestrator (not the handler) owns: active Provider, audio fallback, filename, Drive, ack/busy. The Telegram handler only authenticates the Owner, assembles the Submission (including Album buffering), and dispatches.
- Delivery stays in vertical slices (tickets), not by layer. Do not jump to multi-provider before the Gemini+Drive path is demoable.

## Testing Decisions

A good test observes external behaviour of the Submission pipeline: what the owner would see (acks, refusals, Study Note Markdown, Drive name, fallback attachment, readable errors) and domain invariants (one Submission → one note; Album → one generation with N images; transcription not persisted; one Submission at a time). It does not test SDK internals, log formatting, or file paths.

**Primary seam (preferred):** the Submission processor/orchestrator. Input: an already-authorized Submission with bytes in memory. Injected fakes: Provider, transcriber, Drive, clock, active-Provider store. Observed output: reply actions (texts, video warning, `.md` document, errors) and what the fake Drive received. This seam covers text, photo, Album, native audio, audio fallback, name collision, busy, Provider failure, and Drive failure. No real network calls.

**Secondary seam:** each Provider adapter, with the HTTP/SDK client mocked, only to prove the shared prompt is sent and the response becomes a `StudyNote` without calling an external API. Do not retest Album/busy/Drive flows here — those belong to the orchestrator.

There are no existing tests in the repository (greenfield). The suite starts at these two seams. Anthropic, OpenAI, Google AI, and Google Drive APIs are never called in tests.

## Out of Scope

- Multiple owners, accounts, or tenants.
- A web UI or app besides Telegram.
- Editing or appending an existing Study Note.
- Video as a Submission (including recording the lecture).
- Flashcards / spaced repetition.
- Streaming the AI response into Telegram.
- Provider routing by media type (audio always on Gemini, and so on).
- Automatic fallback between Providers when one is down.
- Cache to avoid reprocessing the same media.
- Persisting the transcription (section in the note or a sibling file).
- Owner-chosen concrete model ids (`gpt-4o`, `claude-opus`, …).
- Google service account, Telegram webhook, mandatory Docker, PaaS (Fly/Railway).
- A Submission queue (busy-refuse only).
- Merging photos sent one-by-one into a session.

## Further Notes

Canonical English terms in this spec and in code: Submission, Album, Audio, Study Note, Provider, Owner, Drive. Avoid: lesson, session, summary (as the artifact name), model (as what the owner switches), transcription (as an artifact), user.

`CONTEXT.md` still uses the Portuguese names from planning (Envio, Álbum, Nota de Estudo, Provedor, Dono). Treat those as synonyms of the English terms above; new code and docs must use English.

Pending decisions from the original brief, now closed:

1. Default: Gemini.
2. Persistent state: JSON.
3. Deploy: 24/7 VPS (Lightsail or equivalent), binary + systemd, polling.
4. Provider by media type: not in v1.
5. Transcription: discarded after the Study Note is generated.

The original singular `SummarizeImage` contract is superseded: the Provider receives N images per Submission.

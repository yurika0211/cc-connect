# CC-Connect Completion Checklist

Last updated: 2026-06-06

This checklist tracks the remaining work after the Telegram progress-card,
skill-pagination, CI split, and OpenCode model-refresh changes.

## Completed

- [x] Render Telegram agent progress as one editable card-style message.
- [x] Keep Telegram skill commands usable when the bot command menu exceeds Telegram's 100-command limit.
- [x] Add paginated `/skills` output for inline-button platforms.
- [x] Document Telegram progress style and skill pagination.
- [x] Split GitHub CI and release workflows.
- [x] Make OpenCode initial model refresh wait for provider/model wiring.
- [x] Make atomic-write chmod tests skip on mounts that do not support chmod.
- [x] Add Telegram `allow_chat` filtering for chat and forum-topic restrictions.

## Verification

- [x] `GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache go test ./...`
- [x] `cd web && npm run build`
- [x] `cd web && corepack pnpm build`
- [x] `TMPDIR=$PWD/.tmp/cgo GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache go test -parallel=4 -race ./...`
- [x] `GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache make test-release-local`
- [ ] Manual Telegram smoke test for progress cards, `/skills` pagination, `allow_from`, and `allow_chat`.

## Remaining Work

- [ ] Validate the split CI workflow on GitHub Actions after pushing the branch.
- [ ] Add Windows exclusive instance locking; current Windows lock file is diagnostic only.
- [ ] Decide whether Discord thread isolation should separate users inside one Discord thread when `share_session_in_channel=false`.
- [ ] Revisit Feishu/Lark session-key derivation and reply-thread behavior so thread/root handling has one clear code path.
- [ ] Add release notes for Telegram progress cards, skill pagination, and chat allowlisting.
- [ ] Expand platform docs to mention `progress_style` consistently where compact/card styles are supported.

## Local Notes

- The root filesystem is currently tight on space. Full Go tests should use a
  project-local `GOTMPDIR` and `GOCACHE` until `/tmp` has enough free space.
- `pnpm` is not directly on PATH in this shell, but `corepack pnpm` is available.
- Keep new core behavior capability-based. Do not special-case Telegram or any
  other platform in `core/`; expose optional interfaces from platforms instead.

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
- [x] Add Windows exclusive instance locking with PID-based `--force` termination.
- [x] Add release notes for Telegram progress cards, skill pagination, chat allowlisting, CI split, OpenCode refresh, and Windows locking.
- [x] Document `progress_style` for Telegram, Discord, and Feishu/Lark.
- [x] Make Discord thread isolation respect `share_session_in_channel=false` by keying thread sessions per user.
- [x] Consolidate Feishu/Lark session-key derivation helpers and document thread/root card-action behavior with tests.

## Verification

- [x] `GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache go test ./...`
- [x] `cd web && npm run build`
- [x] `cd web && corepack pnpm build`
- [x] `TMPDIR=$PWD/.tmp/cgo GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache go test -parallel=4 -race ./...`
- [x] `GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache make test-release-local`
- [x] `GOOS=windows GOARCH=amd64 go test -c -o .tmp/instance_lock_windows.test.exe cmd/cc-connect/instance_lock_windows.go cmd/cc-connect/instance_lock_windows_test.go`
- [x] `TMPDIR=$PWD/.tmp/cgo GOPATH=$PWD/.tmp/go-path GOMODCACHE=$PWD/.tmp/go-mod GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache go test ./platform/discord`
- [x] `TMPDIR=$PWD/.tmp/cgo GOPATH=$PWD/.tmp/go-path GOMODCACHE=$PWD/.tmp/go-mod GOTMPDIR=$PWD/.tmp/go-build GOCACHE=$PWD/.tmp/go-cache go test ./platform/feishu`
- [ ] `GOOS=windows GOARCH=amd64 go test ./cmd/cc-connect` (blocked locally by low disk space while compiling Windows dependencies)
- [ ] Manual Telegram smoke test for progress cards, `/skills` pagination, `allow_from`, and `allow_chat`.

## Remaining Work

- [ ] Validate the split CI workflow on GitHub Actions after pushing the branch.

## Local Notes

- The root filesystem is currently tight on space. Full Go tests should use a
  project-local `GOTMPDIR` and `GOCACHE` until `/tmp` has enough free space.
- `pnpm` is not directly on PATH in this shell, but `corepack pnpm` is available.
- Keep new core behavior capability-based. Do not special-case Telegram or any
  other platform in `core/`; expose optional interfaces from platforms instead.

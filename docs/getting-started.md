# Getting started (Flutter)

Tern v0 automates **Flutter** Android & iOS release lanes: bump → sign → build → upload.

**New here?** Use the short path: **[setup.md](setup.md)** (layout + 5 steps) and **[play-setup.md](play-setup.md)** (credentials).

## 1. Install

```bash
go install github.com/darkmintis/Tern/cmd/tern@latest
# or
curl -sSL https://raw.githubusercontent.com/darkmintis/Tern/main/install/install.sh | sh

tern version
```

Requires **Go 1.25.12+** to build from source.

## 2. Init in your Flutter app

```bash
cd /path/to/your_flutter_app
tern init
```

Creates at the **app root** (not under `android/`):

- `Ternfile`
- `.env.example`
- `secrets/` directory + `.gitignore` entries for `.env`, `.tern/`, `secrets/`
- `.github/workflows/tern-release.yml` (standard GitHub Actions path)

**First Play upload:** create the app once in Play Console (browser). You usually do **not** need a manual AAB upload first — Tern can upload the first internal build. Details: [setup.md](setup.md).

Then:

```bash
cp .env.example .env
# fill secrets — see play-setup.md
tern doctor
```

Tern auto-loads `.env` from the project root (shell/CI env still wins if already set).

## 3. Android → Play Store

### Env vars

See [ENV.md](ENV.md) and [play-setup.md](play-setup.md).

### One-time project setup

Your `android/app/build.gradle` must load `key.properties` (Flutter’s usual template). Tern’s `sign` step writes `android/key.properties` from env.

### Release

```bash
tern doctor
tern release --dry-run
tern release
```

Default `release` lane:

1. bump `pubspec.yaml` patch  
2. write `android/key.properties`  
3. `flutter build appbundle --release`  
4. upload AAB to Play `internal` track  
5. git tag  

## 4. iOS → TestFlight

Requires **macOS + Xcode** with signing already working for `flutter build ipa`.

```bash
tern run release_ios --dry-run
tern run release_ios
```

## 5. CI

```yaml
- uses: actions/checkout@v4
- uses: subosito/flutter-action@v2
- uses: darkmintis/Tern/action/setup-tern@main
# or: tern cache --github-actions
- run: tern doctor
- run: tern release
```

## 6. Ship without rebuild

After a successful build, Tern stores metadata under `.tern/artifacts/`. If Play upload fails:

```bash
tern validate --to play_store --artifact last
tern ship last --to play_store --track internal
```

## 7. Release name & notes

By default Tern sets the Play release name from your app version and notes to `Bug fixes and improvements.`  
Override per upload — see [release-name-and-notes.md](release-name-and-notes.md).

## 8. Flavors / schemes

```text
build android release flavor:prod
build ios release scheme:Runner   # Flutter maps scheme → --flavor when flavor unset
```

## 9. Production safety

Uploads to Play `track:production` (or `prod`) and iOS `app_store` require confirmation:

- Interactive: type `yes` when prompted  
- CI / non-TTY: pass `--yes` (or `-y`)

Optional staged Play rollout:

```text
upload android to play_store track:production rollout:10
# or: tern ship last --to play_store --track production --rollout 10 --yes
```

## 10. Commit & tag

`bump` edits `pubspec.yaml`; it does not commit. When you want git to follow the release, add `commit` before `tag`:

```text
  commit message:"release: v$version"           # stages pubspec.yaml only
  commit message:"release: v$version" all:true  # stages all changes (git add -A)
  tag git prefix:v
```

- `$version` expands to the current pubspec version; the tag prefix is `v` by default.
- `all:true` runs `git add -A` first — review the working tree; secrets such as `android/key.properties` must stay gitignored.
- Keep `commit` before `tag` so the tag points at the release commit.
- `tern commit` and `tern tag` do the same for the current pubspec version (`tern commit --all`, `tern tag --prefix v`).

## Next

- Setup (simple): [setup.md](setup.md)  
- Play credentials: [play-setup.md](play-setup.md)  
- Env reference: [ENV.md](ENV.md)  
- Troubleshooting: [TROUBLESHOOTING.md](TROUBLESHOOTING.md)  
- Example configs: [../examples/](../examples/)  
- Release Engine: [adr/0006-release-engine.md](adr/0006-release-engine.md)  
- Future adapters: [adapters.md](adapters.md)  

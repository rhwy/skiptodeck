# Install & prerequisites

Choose the CLI if you want to run the tool directly. Choose the bundled `skiptodeck` skill if you want an assistant to extract material, write a clear summary and render HTML. Both contain the same platform-specific native binary. You can install both.

## Download the correct build

Use the landing page's platform selector. macOS, Linux and Windows each have amd64/x86-64 and arm64 builds. Select the CPU of the machine where the binary will run. macOS Intel uses amd64; Apple Silicon uses arm64.

The CLI archive contains `skiptodeck` (`skiptodeck.exe` on Windows), installation information and third-party notices. The skill ZIP contains `skiptodeck/`, including its `bin/`, instructions, references and editable templates. Every archive has a SHA-256 entry in `SHA256SUMS`.

## Install on macOS or Linux

Download the site's `install.sh`, then run it against the Pages downloads:

```sh
curl -fsSL https://rhwy.github.io/skiptodeck/install.sh -o install-skiptodeck.sh
sh install-skiptodeck.sh --base-url https://rhwy.github.io/skiptodeck/downloads
# Optional assistant workflow:
sh install-skiptodeck.sh --base-url https://rhwy.github.io/skiptodeck/downloads --skill
```

The installer chooses your OS/CPU, verifies the archive, and installs the CLI to `~/.local/bin`. It adds that directory to the appropriate zsh, bash or POSIX shell startup file. Open a new terminal, then run `skiptodeck --version` and `skiptodeck doctor`.

Use `--bin-dir /your/bin` for another destination or `--no-path` to manage PATH yourself. For fish, add the directory with `fish_add_path ~/.local/bin`. A downloaded archive can also be unpacked manually; run its binary with `install --bin-dir DIR`.

## Install on Windows

Download `install.ps1` from the site and run it in PowerShell:

```powershell
Invoke-WebRequest https://rhwy.github.io/skiptodeck/install.ps1 -OutFile install-skiptodeck.ps1
./install-skiptodeck.ps1 -BaseUrl https://rhwy.github.io/skiptodeck/downloads
# Optional assistant workflow:
./install-skiptodeck.ps1 -BaseUrl https://rhwy.github.io/skiptodeck/downloads -Skill
```

The default directory is `%LOCALAPPDATA%/SkipToDeck/bin`, added to your user PATH. Open a new terminal afterwards. `-BinDir DIR`, `-NoPath`, and `-Dest SKILL_DIR` override those choices. The script uses PowerShell's native download, checksum and ZIP features.

## Install local build artifacts

From this repository after a [distribution build](development.md):

```sh
./scripts/install.sh --source dist/releases
./scripts/install-skill.sh --source dist/releases
# Explicit isolated destinations:
./scripts/install.sh --source dist/releases --bin-dir /your/bin --no-path
./scripts/install-skill.sh --source dist/releases --dest /your/skills/skiptodeck
```

```powershell
./scripts/install.ps1 -Source dist/releases
./scripts/install.ps1 -Source dist/releases -Skill
```

The installer can use a published GitHub Release by default, or another download location with `--base-url` / `-BaseUrl` / `SKIPTODECK_DOWNLOAD_BASE`. The Pages commands above work independently of whether a tagged Release has been published.

## Native prerequisites

**HTML/PDF conversion, help, template export and installation need only the binary.** Video extraction needs `ffmpeg` and `ffprobe` in PATH. Install native FFmpeg using your platform's package manager or native distribution. `skiptodeck doctor` reports whether it is available. You can also pass explicit `--ffmpeg` and `--ffprobe` paths to acquisition commands.

Captions are downloaded directly by the native Go client. When local speech recognition is needed, configure a native whisper.cpp executable and compatible GGML model:

```sh
skiptodeck run talk.mp4 --transcript-source asr \
  --whisper /path/to/whisper-cli --model /path/to/ggml-base.en.bin
```

From the source checkout, `./scripts/setup-native.sh base.en` explicitly builds the pinned native engine and downloads verified weights. `./scripts/run-youtube.sh URL` uses that checkout's configured engine/model. Engines and weights remain separate from redistributable application archives.

## Skill location, upgrades and removal

The default skill directory is `${CODEX_HOME:-~/.codex}/skills/skiptodeck`. Override it with `--dest` / `-Dest` for another assistant. Restart the assistant after installation. The installed **skiptodeck** skill runs its own bundled binary and does not require the CLI in PATH. Its description supports natural-language discovery for video-to-slides, PDF and conference/folder/playlist requests; explicit invocation spelling depends on the assistant host. Managed legacy `video-to-slides` installs are retired when installing the new default name; unrelated directories are left intact.

Re-run an installer to upgrade. Managed skills carry `.skiptodeck-install.json`; the tool refuses to replace an unrelated existing directory. To remove the tool, delete the installed binary and/or skill directory, and remove the installer-added PATH line if it is no longer needed. Extracted material and optional speech dependencies are managed separately.

macOS builds are currently unsigned/not notarized. See [troubleshooting](troubleshooting.md) for platform and dependency issues.

# AI-CLI – Complete Development Task-Book  
*(no MVP slices; every task below must be finished for the product to be considered shippable)*

The document is broken into **sequential work-packages** (W1 → Wn).  
Each package contains **concrete, assignable tasks** with:  
- **deliverable file path**  
- **acceptance test / checklist**  
- **interface or UX spec**  

Work strictly top-to-bottom; later packages assume all earlier ones are green in CI.

---

## W1 – Repository & Build-Legend
| Task | Deliverable (path) | Acceptance Criteria |
|------|--------------------|---------------------|
| W1.1 | `go.mod` | Module name `github.com/you/ai-cli`, Go 1.22, exact pinned deps listed in W1.2 |
| W1.2 | `Makefile` | Targets: `build` (static), `test` (race), `lint` (golangci-lint), `install`, `clean` |
| W1.3 | `.goreleaser.yaml` | Cross-compile linux/darwin/windows amd64+arm64, sign with cosign, upload tar.gz & deb |
| W1.4 | `.github/workflows/ci.yml` | Push & PR trigger; jobs: lint, unit-test, integration-test, build |
| W1.5 | `.gitignore` | Ignores: `ai-cli`, `dist/`, `*.test`, `.env` |
| W1.6 | `README.md` | Badge row, one-liner description, install script, quick demo asciinema, license section |
| **Gate** | `make lint && make test` must pass before proceeding |

---

## W2 – Core Kernel & Shared Contracts
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W2.1 | `internal/shared/geometry.go` | Func `SplitLayout(w,h int)(chatW,chatH,editW,editH,termW,termH)` + unit table-test |
| W2.2 | `internal/shared/messages.go` | Declares **all** cross-pane tea.Msg: `RunCommandMsg`, `SaveFileMsg`, `ExecDoneMsg`, `PickFileMsg`, `ConfigReloadMsg` |
| W2.3 | `internal/shared/styles.go` | Lipgloss styles: `ChatStyle`, `EditorStyle`, `TermStyle`, `StatusStyle`, `ErrorStyle`; 256-colour, rounded borders, 1 px pad |
| W2.4 | `internal/shared/errors.go` | Sentinel errors: `ErrCancelled`, `ErrPermission`, `ErrNotFound` |
| **Gate** | 100% coverage on geometry.go; no lint warnings |

---

## W3 – Logger, Config, Flags
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W3.1 | `internal/logger/logger.go` | Func `New(debug bool) zerolog.Logger`; console writer if TTY, JSON otherwise |
| W3.2 | `internal/config/config.go` | Struct `Config` with fields: `Model string`, `Theme string`, `Dangerous bool`, `Keymap map[string][]string`, `AllowedCommands []string`; `Load(path)` with env fallback |
| W3.3 | `internal/cmd/flags.go` | Stdlib `flag` parse: `--dangerous`, `--debug`, `--config PATH`, `--version`; prints version injected via `-ldflags "-X main.version=xxx"` |
| **Gate** | `go run . --version` prints non-empty semver; `go run . --help` shows all flags |

---

## W4 – History & State Persistence
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W4.1 | `internal/history/repo.go` | Interface: `Save(chatLine string) error`, `List(limit int) ([]string, error)` |
| W4.2 | `internal/history/bbolt.go` | Implements interface; bucket `chat`; mutex guarded; close on `tea.Quit` |
| W4.3 | `internal/state/state.go` | Struct `Session` (UUID, Start, LastModel, FilePath); CRUD on bbolt bucket `sessions` |
| **Gate** | Unit test: save 10k messages < 1 s on laptop SSD; no data loss on SIGINT |

---

## W5 – Chat Pane (full)
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W5.1 | `internal/chat/model.go` | tea.Model; fields: client, viewport, textarea, msgs [], err, logger |
| W5.2 | `internal/chat/ollama.go` | NewOllamaClient() with 5 s HTTP timeout; supports generate endpoint (streaming off for now) |
| W5.3 | `internal/chat/keys.go` | KeyMap struct: Send, Quit, Prev, Next, Copy; defaults mimic VSCode but vim-able |
| W5.4 | `internal/chat/commands.go` | Parse leading `/run`, `/code`, `/test`, `/commit`; return appropriate shared.Msg |
| W5.5 | `internal/chat/view.go` | View() returns border + viewport + input; wraps long lines at word boundary |
| W5.6 | `internal/chat/copy.go` | `CopyLastAnswer()` uses charmbracelet/bubbletea-clipboard; Ctrl-Y |
| **Gate** | Integration test: send prompt → receive answer within 5 s; `/run echo hi` injects command |

---

## W6 – Editor Pane (full)
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W6.1 | `internal/editor/model.go` | tea.Model; textarea, path, dirty flag, syntax lexer string |
| W6.2 | `internal/editor/open.go` | `Open(path)` loads file, detects mime, sets lexer via chroma registry |
| W6.3 | `internal/editor/save.go` | `Save()` writes disk, clears dirty, logs path; Ctrl-S |
| W6.4 | `internal/editor/picker.go` | Fuzzy file picker (bubbles/list) triggered by Ctrl-O; root = current git repo or cwd |
| W6.5 | `internal/editor/undo.go` | In-memory undo stack (max 100); Ctrl-Z / Ctrl-Shift-Z |
| W6.6 | `internal/editor/syntax.go` | Highlight lines using chroma.HTMLRenderer then convert to lipgloss text; keep sync while typing |
| **Gate** | Open 5 MB log file < 500 ms; save adds newline at EOF if missing; undo restores previous state |

---

## W7 – Terminal Pane (full)
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W7.1 | `internal/terminal/model.go` | tea.Model; viewport, pty file, output chan, logger |
| W7.2 | `internal/terminal/pty.go` | Start `$SHELL -l` with creack/pty; set env `TERM=xterm-256color`; handle resize signals |
| W7.3 | `internal/terminal/read.go` | Goroutine reads pty → line-buffered → tea.Program.Send(ptyLine) |
| W7.4 | `internal/terminal/write.go` | `Write(b []byte) (int, error)` exposes ptmx; used by `/run` and user keystrokes |
| W7.5 | `internal/terminal/scroll.go` | Page-Up / Page-Down, Ctrl-U / Ctrl-D, mouse wheel via tea.MouseMsg |
| W7.6 | `internal/terminal/clear.go` | Ctrl-L sends clear screen escape and resets viewport |
| **Gate** | Run `htop` → renders correctly; resize while `htop` open → no corruption; exit code propagated |

---

## W8 – Focus & Status Bar
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W8.1 | `internal/focus/manager.go` | Tracks active pane index; Tab / Shift-Tab cycles; paints border color accordingly |
| W8.2 | `internal/statusbar/model.go` | Left: current pane icon + file path; centre: git branch + dirty flag; right: model name + latency |
| W8.3 | `internal/statusbar/keys.go` | Shows contextual hints when user holds Alt (transient footer) |
| **Gate** | Selenium-style key-send test: 10 Tab presses → focus order chat→editor→terminal→chat; status text updates synchronously |

---

## W9 – App Wiring & Message Routing
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W9.1 | `internal/app/router.go` | Central switch on shared.Msg types; executes side effects (save disk, exec command, reload config) |
| W9.2 | `internal/app/update.go` | Single Update() that delegates to sub-models then merges cmds |
| W9.3 | `internal/app/view.go` | Joins three panes + status bar; computes dynamic widths every frame |
| **Gate** | Race detector on: no data races during rapid resize + `/run` + save simultaneously |

---

## W10 – Cloud LLM Adapter (pluggable)
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W10.1 | `internal/llm/driver.go` | Interface: `Generate(ctx, req Request) (Response, error)` |
| W10.2 | `internal/llm/ollama.go` | Implements driver using Ollama REST |
| W10.3 | `internal/llm/openai.go` | Implements driver using OpenAI ChatCompletion SSE |
| W10.4 | `internal/llm/factory.go` | `New(cfg Config) (Driver, error)`; switches on `cfg.Provider` |
| W10.5 | `internal/llm/stream.go` | Unified streaming iterator: `Next() (chunk []byte, err)` |
| **Gate** | Unit test: same prompt produces comparable text from both drivers within 5 % token variance |

---

## W11 – Slash-Command Framework
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W11.1 | `internal/slash/registry.go` | map[string]Command; Command has Run(args []string) tea.Msg |
| W11.2 | `internal/slash/code.go` | `/code` → inserts response into editor buffer, sets dirty |
| W11.3 | `internal/slash/test.go` | `/test` → generates `*_test.go` next to current file |
| W11.4 | `internal/slash/commit.go` | `/commit` → produces conventional commit message → copies to clipboard |
| **Gate** | Integration test: `/code fibonacci` inserts func, file compiles without error |

---

## W12 – Theming & Colour
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W12.1 | `internal/theme/loader.go` | Load JSON theme file: palette, border runes, status icons |
| W12.2 | `internal/theme/builtin.go` | Ship `dark.json` and `light.json`; auto-detect background via OSC 11 |
| W12.3 | `internal/theme/applier.go` | Replace all lipgloss colour values at runtime; reload on `ConfigReloadMsg` |
| **Gate** | Switch theme without restart; no visual glitches; passes colour-blind checker (WCAG 2.1) |

---

## W13 – Key-Binding System
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W13.1 | `internal/keymap/config.go` | Decode user map[string][]string; supports single key, chord, sequence |
| W13.2 | `internal/keymap/validate.go` | Fail fast on duplicate bindings; print helpful error |
| W13.3 | `internal/keymap/vim.go` | Optional vim-mode layer; implements normal/insert/visual states for editor |
| **Gate** | User changes bind for `Ctrl-S` to `Ctrl-Shift-S` → works instantly; vim-mode gg=G formats entire file |

---

## W14 – Security & Policy Engine
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W14.1 | `internal/policy/matcher.go` | Evaluate allow-list and deny-list regex against command string |
| W14.2 | `internal/policy/confirm.go` | If not dangerous mode, shows bubbletea confirmation prompt for risky commands (rm, curl, sudo, etc.) |
| W14.3 | `internal/policy/audit.go` | Write JSON log line: timestamp, user, command, exit code, cwd |
| **Gate** | Deny-list blocks `rm -rf /` even with `--dangerous`; audit log rotates at 100 MB |

---

## W15 – Packaging & Install
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W15.1 | `scripts/install.sh` | One-liner curl pipe: detects arch, downloads tar.gz, verifies cosign signature, places in `/usr/local/bin` |
| W15.2 | `.deb` & `.rpm` | Generated by GoReleaser; post-install creates `/etc/ai-cli/config.yaml` example |
| W15.3 | `homebrew-tap` | GitHub repo template for `brew install you/tap/ai-cli` |
| **Gate** | Fresh docker container `ubuntu:22.04` → run install script → binary runs and renders panes |

---

## W16 – Documentation & Community
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W16.1 | `docs/cli.md` | Complete man-page in markdown; auto-published to GitHub Pages |
| W16.2 | `docs/config.md` | Every config key documented with example |
| W16.3 | `docs/themes.md` | How to write custom theme JSON |
| W16.4 | `CONTRIBUTING.md` | Dev setup, branch naming, commit msg convention, release process |
| W16.5 | `CODE_OF_CONDUCT.md` | CNCF template |
| **Gate** | Netlify build passes; markdown lint free; searchable docusaurus site live |

---

## W17 – Final Integration & Exit Criteria
| Task | Deliverable | Acceptance Criteria |
|------|-------------|---------------------|
| W17.1 | `scripts/e2e.sh` | End-to-end scenario: start → open file → edit → save → `/run go test` → observe pass → quit → assert audit log exists |
| W17.2 | Performance report | Binary size ≤ 15 MB, RSS ≤ 30 MB, cold start ≤ 200 ms, 60 fps resize on 4K screen |
| W17.3 | Security audit | `gosec` clean, `govulncheck` clean, docker image `distroless` static, no curl|bash at runtime |
| W17.4 | Tag v1.0.0 | Signed tag, release notes, docker hub image, home-brew bump PR opened |

---

**CHECKLIST FOR COMPLETION**
- [ ] Every file path above exists and compiles  
- [ ] Every acceptance test passes on Linux, macOS, Windows (WSL)  
- [ ] `make lint && make test && make e2e` green on CI  
- [ ] One-line install script works on fresh VM  
- [ ] Documentation site live  
- [ ] Community repo guidelines accepted  

**When every box is ticked, the product is considered **feature-complete** and ready for public launch.**

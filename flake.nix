{
  description = "Go library for go-cqrs-lite with HTMX, templ, and Casbin authorization";

  inputs = {
    # adr/0003 §canon: fleet-pinned nixpkgs rev (go 1.27.3 ships natively —
    # the 2026-09..11 overrideAttrs patch-forward hack is gone with it).
    nixpkgs.url = "github:NixOS/nixpkgs/d5cc6833999746cffdfe0598f7bc801a57b887a9";
    flake-parts = {
      url = "github:hercules-ci/flake-parts/ea2630b7470978622c7689a1ff75d2b389175399";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      # 0d6d739a + canon nixpkgs d5cc6833 is the verified-working pairing
      # (2026-11-17 A08: treefmt-full-flake templates, check=0); treefmt-nix
      # revs older than this broke on canon nixpkgs' nodePackages removal.
      url = "github:numtide/treefmt-nix/0d6d739a833ba9a9c93034862e4a7b061a062a1c";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{ self, flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [ inputs.treefmt-nix.flakeModule ];

      perSystem =
        {
          config,
          pkgs,
          lib,
          ...
        }:
        let
          # adr/0003: canon nixpkgs (d5cc6833, 2026-11-13) ships go 1.27.3
          # natively, so the 2026-10/11 overrideAttrs patch-forward block
          # (1.27.1 -> 1.27.2 -> 1.27.3 while nixpkgs trailed) is retired.
          goPkg = pkgs.go_1_27;
          playwrightBrowserLibs = pkgs.runCommand "playwright-browser-libs" { } ''
            mkdir -p $out/lib
            for p in ${
              toString (
                with pkgs;
                [
                  gtk3
                  cups.lib
                  expat
                  libgbm
                  udev
                  alsa-lib
                  dbus.lib
                  dbus-glib
                  atk
                  at-spi2-atk
                  cairo
                  pango.out
                  gdk-pixbuf
                  glib.out
                  freetype
                  fontconfig.lib
                  libxkbcommon
                  libdrm
                  mesa
                  libX11
                  libXcomposite
                  libXdamage
                  libXext
                  libXfixes
                  libXrandr
                  libXt
                  libxcb
                  libXi
                  nss
                  nspr
                  libXcursor
                  libXrender
                  stdenv.cc.cc.lib
                ]
              )
            }; do
              if [ -d "$p/lib" ]; then
                for f in "$p"/lib/*.so*; do
                  ln -sfn "$f" $out/lib/ 2>/dev/null || true
                done
              fi
            done
          '';

          goEnv = ''
            export GOWORK=off
            export GOPRIVATE='github.com/larsartmann/*,github.com/LarsArtmann/*'
            export GOEXPERIMENT=jsonv2
            export GOTOOLCHAIN=local

            # forEachGoModule: iterate over all workspace modules from go.work.
            # Usage: forEachGoModule "command" [exclude_regex]
            # The root module (.) runs without cd. Optional 2nd arg skips dirs
            # matching the regex (e.g. '^(e2e/|examples/)' to skip e2e/examples).
            forEachGoModule() {
              local cmd="$1"
              local exclude="''${2:-}"
              while IFS= read -r dir; do
                dir="''${dir#./}"
                if [ -n "$exclude" ] && echo "$dir" | grep -qE "$exclude"; then
                  continue
                fi
                if [ -z "$dir" ] || [ "$dir" = "." ]; then
                  echo "==> Root module"
                  eval "$cmd"
                else
                  echo "==> $dir"
                  (cd "$dir" && eval "$cmd")
                fi
              done < <(env GOWORK= go work edit -json 2>/dev/null | jq -r '.Use[].DiskPath')
            }
          '';

          goApp =
            {
              name,
              text,
              description ? null,
              runtimeInputs ? [ ],
            }:
            {
              type = "app";
              meta = lib.optionalAttrs (description != null) { inherit description; };
              program = lib.getExe (
                pkgs.writeShellApplication {
                  inherit name;
                  runtimeInputs = [
                    goPkg
                    pkgs.jq
                  ]
                  ++ runtimeInputs;
                  text = goEnv + text;
                }
              );
            };
          # benchstat (golang.org/x/perf/cmd/benchstat) is not packaged in
          # nixpkgs; build it from the canonical googlesource repo.
          # To bump: update `rev` + `version`, then fix src.hash (hash.nix)
          # and vendorHash (vendorHash.nix) from the
          # `nix build .#benchstat` error messages.
          benchstat = pkgs.buildGoModule {
            pname = "benchstat";
            version = "0.0.0-20260825160852";

            src = pkgs.fetchgit {
              url = "https://go.googlesource.com/perf";
              rev = "19be9d8e6c701dc8ccabaad34bf705f773fd398b";
              hash = import ./hash.nix;
            };

            subPackages = [ "cmd/benchstat" ];
            vendorHash = import ./vendorHash.nix;
            ldflags = [
              "-s"
              "-w"
            ];
          };
          # templ generator pinned to the CI-canonical version. CI runs
          # `go install github.com/a-h/templ/cmd/templ@v0.3.1118`; nixpkgs'
          # pkgs.templ is older (v0.3.1020) and regenerating with it
          # downgrades every _templ.go stamp+form (hit live 2026-11-05:
          # `nix run .#gen` emitted 1020-form files that CI's codegen-drift
          # step reds on — gotcha 10's ambient-templ trap, then embodied in
          # these flake apps). To bump: update `version` + the zip URL, then
          # fix templ-hash.nix + templ-vendorHash.nix from the
          # `nix build .#templGen` error messages. treefmt's templ-fmt
          # wrapper intentionally keeps pkgs.templ (fmt-only, offline-tuned
          # — gotcha 22; codegen is the CI-parity surface).
          templGen = pkgs.buildGoModule {
            pname = "templ";
            version = "0.3.1118";

            src = pkgs.fetchgit {
              url = "https://github.com/a-h/templ";
              rev = "v0.3.1118";
              hash = import ./templ-hash.nix;
            };

            subPackages = [ "cmd/templ" ];
            vendorHash = import ./templ-vendorHash.nix;
            ldflags = [
              "-s"
              "-w"
            ];
          };
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            programs = {
              nixfmt.enable = true;
              templ.enable = true;
              gofmt.enable = true;
              # Markdown formatter (2026-10-17, plan M03): nixpkgs prettier —
              # hermetic (no plugin downloads, unlike dprint), no Go
              # involvement (the templ-wrapper trap class cannot fire).
              # Scoped to **/*.md ONLY (never .json/.yaml — CI workflows and
              # configs have their own canonical shapes; the first run with
              # the bare `*.md` pattern formatted js/yaml/json across the
              # tree and was reverted). Prose is never re-wrapped
              # (.prettierrc proseWrap: preserve) so annotation rows and
              # hand-wrapped tables keep their lines.
              prettier.enable = true;
              # Aligned with the golangci-lint golines config (.golangci.yml
              # settings.golines.max-len: 120). The 2026-08-29 275-file churn
              # came from treefmt's default max-len of 100 reflowing every
              # 101-120-char line the lint gate had deliberately kept.
              golines.enable = true;
              shfmt.enable = true;
              shellcheck.enable = true;
            };
            settings = {
              formatter = {
                golines.options = [
                  "--max-len"
                  "120"
                ];
                prettier.includes = lib.mkForce [
                  "*.md"
                  "**/*.md"
                ];
                # treefmt-nix's templ module wraps templ with nixpkgs' DEFAULT go
                # (1.26.x). Since the fleet re-pin moved the module floors to
                # 1.27.1 (2026-09-19), that go hits a GOTOOLCHAIN=auto download of
                # go1.27.1 inside the network-free check sandbox — templ fmt
                # hard-fails and takes the formatting/treefmt checks (and nix
                # buildflow steps) down with it. Pin the formatter's go to goPkg
                # + force offline env: 1.27.1 satisfies the floor locally and
                # GOPROXY=off makes import resolution fail fast so goimports
                # falls back to stdlib-only fixing (same behavior as pre-re-pin;
                # validated offline in-module-context: rc=0, changed=0).
                templ.command = lib.mkForce (
                  lib.getExe (
                    pkgs.writeShellApplication {
                      name = "templ-fmt-offline";
                      runtimeInputs = [
                        goPkg
                        pkgs.templ
                      ];
                      text = ''
                        export GOTOOLCHAIN=local
                        export GOPROXY=off
                        exec templ "$@"
                      '';
                    }
                  )
                );
              };
              # Historical / append-only corpora stay byte-identical (plan
              # guardrail: no reformatting of historical artifacts — annotation
              # shapes, verdict tables, and append-only sections must not
              # churn): status reports (live tail + archived), plans, research,
              # ADRs, feedback, analysis ledgers, agents-notes narratives, the
              # append-only CHANGELOG, and the deliberately-untidy testdata
              # fixtures. Global excludes hide these from every formatter —
              # safe: none of these trees carry formattable Go/nix/shell.
              global.excludes = [
                "CHANGELOG.md"
                "docs/adr/**"
                "docs/agents-notes.md"
                "docs/analysis/**"
                "docs/architecture-understanding/**"
                "docs/feedback/**"
                "docs/modularization/**"
                "docs/planning/**"
                "docs/research/**"
                "docs/status/**"
                "scripts/testdata/**"
              ];
            };
            # shfmt/shellcheck enabled 2026-08-30 after fixing all findings
            # in scripts/*.sh (dead vars, SC2155, SC1091, shfmt layout).
          };

          packages = {
            default = pkgs.stdenvNoCC.mkDerivation {
              pname = "cqrs-htmx";
              version = self.rev or self.dirtyRev or "dev";

              dontUnpack = true;
              dontConfigure = true;
              dontBuild = true;

              installPhase = ''
                mkdir -p $out
              '';

              meta = with lib; {
                description = "Go library for go-cqrs-lite with HTMX, templ, and Casbin authorization";
                homepage = "https://github.com/larsartmann/cqrs-htmx";
                license = licenses.mit;
                maintainers = [
                  {
                    name = "Lars Artmann";
                    github = "LarsArtmann";
                  }
                ];
                platforms = platforms.unix;
              };
            };

            inherit benchstat templGen;
          };

          devShells = {
            default = pkgs.mkShellNoCC {
              packages = [
                goPkg
                pkgs.gopls
                pkgs.golangci-lint
                pkgs.govulncheck
                benchstat # benchmark comparison (golang.org/x/perf; used by nix run .#bench-spike)
                pkgs.ginkgo
                pkgs.tailwindcss_4
                templGen # the CI-canonical generator (v0.3.1118 — true-1118 source after the 2026-11-19 hash-fix poison find, gotcha 10); pkgs.templ is 1020-era
                # BuildFlow pre-commit hook formatters/linters
                pkgs.shfmt # shell scripts (scripts/*.sh)
                pkgs.shellcheck # same set CI lints; check-shellcheck.sh + BuildFlow shellcheck step
                pkgs.nixfmt # flake.nix
                # dprint removed 2026-10-18: markdown formatting belongs to
                # treefmt/prettier (programs above, plan M03); dprint.json and
                # this devShell binary were dead config after the switch.
                pkgs.prettier # YAML/JSON/CSS/config files
                # biome removed 2026-10-26: nothing consumed biome.json (no
                # treefmt program, no BuildFlow step, no CI job) — JS
                # formatting rides BuildFlow's prettier-format step.
                pkgs.codespell # spell check across all files
                pkgs.treefmt # nix fmt aggregator
                # BuildFlow pre-commit steps that failed on missing binaries
                pkgs.typescript # tsc (type-check + tsconfig-check)
                # license-check: the nixpkgs go-licenses wrapper hard-exports
                # GOROOT of nixpkgs' DEFAULT go (1.26.x). go-webauthn
                # v0.18.2 imports crypto/mldsa (Go 1.27 std), so go/packages
                # dies with "package crypto/mldsa is not in std" and the
                # BuildFlow license-check step fails deterministically.
                # Bypass the wrapper: exec the wrapped binary with goPkg's
                # GOROOT and goPkg first on PATH (the go/packages driver
                # shells out to `go`).
                (pkgs.writeShellApplication {
                  name = "go-licenses";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    export GOROOT="${goPkg}/share/go"
                    exec "${pkgs.go-licenses}/bin/.go-licenses-wrapped" "$@"
                  '';
                })
                pkgs.vulnix # NixOS vulnerability scan
                pkgs.deadnix # dead-code linter for .nix files (BuildFlow step)
              ];

              GOWORK = "off";
              GOPRIVATE = "github.com/larsartmann/*,github.com/LarsArtmann/*";
              GOEXPERIMENT = "jsonv2";
              GOTOOLCHAIN = "local";
            };

            ci = pkgs.mkShellNoCC {
              packages = [
                goPkg
                pkgs.golangci-lint
                templGen # the CI-canonical generator (v0.3.1118 — true-1118 source after the 2026-11-19 hash-fix poison find, gotcha 10); pkgs.templ is 1020-era
              ];

              GOWORK = "off";
              GOPRIVATE = "github.com/larsartmann/*,github.com/LarsArtmann/*";
              GOEXPERIMENT = "jsonv2";
              GOTOOLCHAIN = "local";
            };
          };

          checks = {
            build = config.packages.default;
            formatting = config.treefmt.build.check self;
          };

          apps = {
            # Scoped formatting: `nix run .#fmt -- <paths...>` formats ONLY the
            # given paths with the repo's generated treefmt config. treefmt's
            # config is flake-generated into the store, so a bare `treefmt
            # <paths>` on the host fails ("no treefmt.toml"); this app forwards
            # the paths to the wrapped treefmt (config + project-root already
            # baked in). With no paths it behaves like `nix fmt`. Added
            # 2026-10-01 (TODO P3 h).
            fmt = {
              type = "app";
              meta.description = "Format ONLY the given paths with the repo treefmt config (e.g. `nix run .#fmt -- scripts/x.sh docs/y.md`)";
              program = pkgs.lib.getExe config.treefmt.build.wrapper;
            };

            bump-dep = {
              type = "app";
              meta.description = "Sweep a family dependency to one version across the workspace (tidy + go mod verify + build + vet per module); supports --dry-run / --commit / --no-verify";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "bump-dep";
                  runtimeInputs = [
                    goPkg
                    pkgs.git
                    pkgs.procps
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.coreutils
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/bump-dep.sh "$@"
                  '';
                }
              );
            };

            test-bump-dep = {
              type = "app";
              meta.description = "Fixture self-test for bump-dep.sh discovery (block + single-line require forms, $ anchor, testdata skip, no-match)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-bump-dep";
                  runtimeInputs = [
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.coreutils
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-bump-dep.sh
                  '';
                }
              );
            };

            test-check-templ-codegen-staged = {
              type = "app";
              meta.description = "Fixture self-test for the staged-templ codegen-drift pre-commit gate (stale pair red, regenerated pair green, hand-edit caught; stubbed templ)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-templ-codegen-staged";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-templ-codegen-staged.sh
                  '';
                }
              );
            };

            land = {
              type = "app";
              meta.description = "Land this private dev worktree onto the shared tree as ONE patch (staged, unstaged and untracked alike, staged renames included); a rejected patch leaves the shared tree byte-identical (gotcha 73: the auto-commit daemon only ever sees complete states)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "land";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/land.sh "$@"
                  '';
                }
              );
            };

            resync = {
              type = "app";
              meta.description = "Fast-forward this private dev worktree onto the shared tree's current HEAD without losing the worktree's uncommitted work (staged renames included; on any doubt exits 1 and leaves a safety backup patch) (gotcha 73)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "resync";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/resync.sh "$@"
                  '';
                }
              );
            };

            hermetic-tests = {
              type = "app";
              meta.description = "Run ONE Go module's test suite hermetically: GOWORK=off (never the ambient go.work), GOEXPERIMENT=jsonv2 and -count=1, with the repository's Go cache guard applied";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "hermetic-tests";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.git
                    pkgs.go
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/hermetic-tests.sh "$@"
                  '';
                }
              );
            };

            test-landing-helpers = {
              type = "app";
              meta.description = "Fixture self-test for the landing helpers (gotcha 73): one-patch landing incl. new files and staged renames, rejected-patch byte-identity, resync onto a moved shared HEAD";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-landing-helpers";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.git
                    pkgs.go
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-landing-helpers.sh
                  '';
                }
              );
            };

            test = goApp {
              name = "run-tests";
              description = "Run Go tests with race detector across all workspace modules (auto-discovered, excludes e2e/examples)";
              text = ''
                forEachGoModule "go test ./... -count=1 -race" '^(e2e/|examples/)'
              '';
            };

            test-race = goApp {
              name = "run-tests-race";
              description = "Run all Go tests with the race detector across all workspace modules (auto-discovered, excludes e2e/examples)";
              text = ''
                forEachGoModule "go test ./... -count=1 -race" '^(e2e/|examples/)'
              '';
            };

            # Race tests over EVERY workspace module, including the e2e/examples
            # set that #test / #test-race deliberately exclude (8 modules). The
            # e2e/server module has no Go tests, so it is a clean no-op there.
            # Added 2026-10-01 (TODO P3 j). On-demand only — not wired into the
            # default gates because the embedded example servers bind ports.
            test-all = goApp {
              name = "run-tests-all";
              description = "Run ALL workspace-module tests with the race detector, including e2e/examples (the #test/#test-race exclusion set)";
              text = ''
                forEachGoModule "go test ./... -count=1 -race"
              '';
            };

            test-flake = goApp {
              name = "run-tests-flake";
              description = "Run all Go tests 3x with race detector to detect flaky tests (auto-discovered, excludes e2e/examples)";
              text = ''
                runFlake() {
                  local i
                  for i in 1 2 3; do
                    echo "  (flake run $i/3)"
                    go test ./... -count=1 -race
                  done
                }
                forEachGoModule "runFlake" '^(e2e/|examples/)'
              '';
            };

            test-fuzz = goApp {
              name = "run-tests-fuzz";
              description = "Run all Go fuzz tests across all workspace modules (auto-discovered, FUZZTIME env var, default 30s)";
              text = ''
                FUZZTIME="''${FUZZTIME:-30s}"
                runModuleFuzz() {
                  local pkg fuzzList fuzz
                  for pkg in $(go list ./... 2>/dev/null || true); do
                    fuzzList=$(go test -run='^$' -list='Fuzz.*' "$pkg" 2>/dev/null | grep '^Fuzz' || true)
                    for fuzz in $fuzzList; do
                      echo "    -> $fuzz ($pkg)"
                      go test -run='^$' -fuzz="$fuzz" -fuzztime="$FUZZTIME" "$pkg"
                    done
                  done
                }
                forEachGoModule "runModuleFuzz" '^(e2e/|examples/)'
              '';
            };

            lint = goApp {
              name = "run-lint";
              description = "Run golangci-lint across all workspace modules (auto-discovered, excludes e2e/examples)";
              runtimeInputs = [ pkgs.golangci-lint ];
              text = ''
                lintFail=0
                while IFS= read -r dir; do
                  dir="''${dir#./}"
                  if [ -n "$dir" ] && echo "$dir" | grep -qE '^(e2e/|examples/)'; then
                    continue
                  fi
                  if [ -z "$dir" ] || [ "$dir" = "." ]; then
                    echo "==> Root module"
                    dir="."
                  else
                    echo "==> $dir"
                  fi
                  if ! (cd "$dir" && golangci-lint run); then
                    lintFail=1
                  fi
                done < <(env GOWORK= go work edit -json 2>/dev/null | jq -r '.Use[].DiskPath')
                if [ "$lintFail" -eq 1 ]; then
                  echo "FAIL: one or more modules had lint issues"
                  exit 1
                fi
              '';
            };

            coverage = goApp {
              name = "run-coverage";
              description = "Run Go tests with coverage across all workspace modules (auto-discovered, excludes e2e/examples)";
              text = ''
                forEachGoModule "go test ./... -count=1 -coverprofile=coverage.out && go tool cover -func=coverage.out" '^(e2e/|examples/)'
              '';
            };

            build = goApp {
              name = "run-build";
              description = "Build all workspace modules (auto-discovered from go.work)";
              text = ''
                forEachGoModule "go build ./..."
                echo "All modules built successfully."
              '';
            };

            bench-spike = goApp {
              name = "run-bench-spike";
              description = "Run the setup spike benchmark (default 5x2s) and fail on a >10% median ns/op regression vs docs/benchmarks/setup-baseline.raw.txt (10% default: run-to-run noise on the pinned machine measures up to ~9% on the ~1us json-roundtrip sub-bench; tighten via BENCH_SPIKE_THRESHOLD). Per-bench overrides: BENCH_THRESHOLD_<NAME> with NAME = bench name uppercased, non-alnum -> _ (suffix match works, e.g. BENCH_THRESHOLD_JSON_ROUNDTRIP=15). Load guard: refuses to measure when 1-min load >= BENCH_MAX_LOAD (default cores/4; 0 disables) because concurrent builds make ns/op garbage. Env: BENCH_COUNT, BENCHTIME, BENCH_SPIKE_THRESHOLD, BENCH_MAX_LOAD, BENCH_THRESHOLD_*. --save-baseline [path] re-pins the baseline (records a load1 context header; re-pin when quiet-state medians drift >10% or after any machine change).";
              runtimeInputs = [
                benchstat
                pkgs.git
                pkgs.coreutils
                pkgs.gawk
                pkgs.gnugrep
              ];
              text = ''
                baseline="docs/benchmarks/setup-baseline.raw.txt"
                # 10% default: measured run-to-run median noise on the pinned
                # machine reaches ~9% on the ~1us json-roundtrip sub-bench and
                # ~5% on the ~20us HTTP sub-benches. A noisier gate is a worse
                # gate; real regressions (the 2.8x logging bug class) clear 10%
                # by an order of magnitude. Tighten with BENCH_SPIKE_THRESHOLD.
                threshold="''${BENCH_SPIKE_THRESHOLD:-10}"
                count="''${BENCH_COUNT:-5}"
                benchtime="''${BENCHTIME:-2s}"

                # Fall back to /tmp when the ambient build cache is unwritable
                # (e.g. a dead secondary disk), so the gate never fails on cache
                # init. Shared guard, same lib the isolation script sources.
                # shellcheck disable=SC1091
                source scripts/lib/go-cache-env.sh

                # Load guard: concurrent builds poison ns/op (two sessions in
                # a row burned bench runs on ~8.7 load before checking uptime).
                # Fail above BENCH_MAX_LOAD (default: cores/4); 0 disables.
                cores="$(nproc)"
                max_load="''${BENCH_MAX_LOAD:-$((cores / 4))}"
                load1="$(cut -d' ' -f1 /proc/loadavg)"
                if [ "$max_load" != "0" ]; then
                  ok="$(awk -v l="$load1" -v m="$max_load" 'BEGIN{print (l < m) ? 1 : 0}')"
                  if [ "$ok" != "1" ]; then
                    echo "bench-spike: 1-min load $load1 >= BENCH_MAX_LOAD $max_load (cores=$cores) — refusing to measure." >&2
                    echo "  Concurrent load makes ns/op comparisons garbage." >&2
                    echo "  Wait for a quiet machine, or override: BENCH_MAX_LOAD=<n> (0 disables the guard)." >&2
                    exit 2
                  fi
                  echo "bench-spike: load $load1 (max $max_load, cores $cores) — OK"
                fi

                bench_args=(
                  -run xxx
                  -bench "^BenchmarkSpikeBaselineVsAppkit$"
                  -benchtime="$benchtime"
                  -benchmem
                  -count="$count"
                  -timeout=120s
                )

                if [ "''${1:-}" = "--save-baseline" ]; then
                  out="''${2:-$baseline}"
                  echo "== bench-spike: pinning baseline to $out ($count x $benchtime) =="
                  { echo "load1: $load1"; (cd setup && go test "''${bench_args[@]}" .); } | tee "$out"
                  echo "Saved $out — commit it so everyone gates against the same numbers."
                  echo "Re-pin policy: re-pin when quiet-state medians drift >10% from this baseline or after any machine change; the load1 header records the pinning context."
                  exit 0
                fi

                if [ ! -f "$baseline" ]; then
                  echo "bench-spike: no baseline at $baseline." >&2
                  echo "  Pin one on this machine first: nix run .#bench-spike -- --save-baseline" >&2
                  exit 2
                fi

                current="$(mktemp /tmp/bench-spike-current.XXXXXX)"
                trap 'rm -f "$current"' EXIT

                echo "== bench-spike: $count x $benchtime vs $baseline =="
                (cd setup && go test "''${bench_args[@]}" .) | tee "$current"

                echo
                echo "== benchstat: baseline -> current =="
                benchstat "$baseline" "$current" || true

                # ns/op is only comparable within the same environment; refuse
                # to gate across machines instead of producing a false verdict.
                for key in goos goarch pkg cpu; do
                  b="$(grep -m1 "^$key:" "$baseline" | cut -d' ' -f2-)"
                  c="$(grep -m1 "^$key:" "$current" | cut -d' ' -f2-)"
                  if [ "$b" != "$c" ]; then
                    echo "bench-spike: environment mismatch for '$key': baseline='$b' current='$c'" >&2
                    echo "  ns/op is not comparable across machines. Re-pin the baseline here:" >&2
                    echo "    nix run .#bench-spike -- --save-baseline" >&2
                    exit 2
                  fi
                done

                medians() {
                  awk '/^Benchmark/ && /ns\/op/ {
                    name = $1
                    sub(/-[0-9]+$/, "", name)
                    for (i = 2; i <= NF; i++) if ($i == "ns/op") { v = $(i - 1); break }
                    vals[name] = vals[name] " " v
                  }
                  END {
                    for (n in vals) {
                      m = split(vals[n], a, " ")
                      for (i = 1; i <= m; i++)
                        for (j = i + 1; j <= m; j++)
                          if ((a[j] + 0) < (a[i] + 0)) { t = a[i]; a[i] = a[j]; a[j] = t }
                      mid = int((m + 1) / 2)
                      med = (m % 2 == 1) ? a[mid] : (a[mid] + a[mid + 1]) / 2
                      printf "%s %.6f\n", n, med
                    }
                  }' "$1"
                }

                joined="$(join -j 1 <(medians "$baseline" | sort) <(medians "$current" | sort))"
                if [ -z "$joined" ]; then
                  echo "bench-spike: no overlapping benchmark names between baseline and current run." >&2
                  echo "  The benchmark set changed; re-pin: nix run .#bench-spike -- --save-baseline" >&2
                  exit 2
                fi

                # Per-bench threshold override: BENCH_THRESHOLD_<NAME> where
                # NAME is the benchmark name uppercased with non-alphanumerics
                # mapped to "_" (exact form), or any distinctive suffix of it
                # — BENCH_THRESHOLD_JSON_ROUNDTRIP=15 covers
                # BenchmarkSpikeBaselineVsAppkit/json-roundtrip. Without a
                # match, the global threshold applies. The ~1us sub-bench
                # flaps near any fixed percentage; this lets it have its own
                # budget without loosening the HTTP benches.
                bench_threshold() {
                  local name key var suffix val
                  name="$1"
                  key="$(printf '%s' "$name" | tr -c '[:alnum:]' '_' | tr '[:lower:]' '[:upper:]')"
                  var="BENCH_THRESHOLD_''${key}"
                  if [ -n "''${!var:-}" ]; then
                    val="''${!var}"
                  else
                    val=""
                    while IFS='=' read -r var _; do
                      [ -n "$var" ] || continue
                      suffix="''${var#BENCH_THRESHOLD_}"
                      [ -n "$suffix" ] || continue
                      case "$key" in
                        *"''${suffix}") val="''${!var}"; break ;;
                      esac
                    done < <(env | grep -E '^BENCH_THRESHOLD_[A-Za-z0-9_]+=' | sort)
                  fi
                  if [ -z "$val" ]; then
                    printf '%s' "$threshold"
                    return 0
                  fi
                  if ! printf '%s' "$val" | grep -Eq '^-?[0-9]+([.][0-9]+)?$'; then
                    echo "bench-spike: invalid threshold override $var='$val' (must be a number)" >&2
                    exit 2
                  fi
                  printf '%s' "$val"
                }

                regressed=0
                while read -r name old new; do
                  delta="$(awk -v o="$old" -v n="$new" 'BEGIN { printf "%+.1f", (n - o) / o * 100 }')"
                  t="$(bench_threshold "$name")"
                  printf '  %-50s median %10.1f -> %10.1f ns/op (%s%%, gate %s%%)\n' "$name" "$old" "$new" "$delta" "$t"
                  over="$(awk -v o="$old" -v n="$new" -v t="$t" 'BEGIN { print (((n - o) / o * 100) > t) ? 1 : 0 }')"
                  if [ "$over" = "1" ]; then
                    echo "  REGRESSION: '$name' regressed more than $t% vs baseline" >&2
                    regressed=1
                  fi
                done <<< "$joined"

                if [ "$regressed" -eq 1 ]; then
                  echo "bench-spike: FAIL (median ns/op regression over a per-bench or global threshold)" >&2
                  exit 1
                fi
                echo "bench-spike: OK (no median ns/op regression over each bench's gate)"
              '';
            };

            bench-adminui = goApp {
              name = "run-bench-adminui";
              description = "ADVISORY: run the adminui 200-user page render benchmark (BenchmarkUsersPageRender) and print a benchstat comparison vs docs/benchmarks/adminui-baseline.raw.txt. Same load guard as bench-spike (BENCH_MAX_LOAD, default cores/4; 0 disables) — concurrent load makes ns/op garbage. A load refusal is a SKIP (exit 0, loud marker — the advisory composite stays green); a bench that cannot run (compile error) exits 1. --save-baseline [path] re-pins the baseline with a load1 context header; re-pin ONLY on an idle machine (bench canon). Env: BENCH_COUNT, BENCHTIME, BENCH_MAX_LOAD. Logic lives in scripts/tools/bench-adminui.sh (the check-modules advisory record runs the same script).";
              runtimeInputs = [
                benchstat
                pkgs.git
                pkgs.coreutils
                pkgs.gawk
                pkgs.gnugrep
              ];
              text = ''
                bash scripts/tools/bench-adminui.sh "$@"
              '';
            };

            test-root = goApp {
              name = "test-root";
              description = "Run the root module's Go tests in isolation";
              text = ''
                go test ./... -count=1 -race "$@"
              '';
            };

            test-usermgmt = goApp {
              name = "test-usermgmt";
              description = "Run the usermgmt submodule's Go tests in isolation";
              text = ''
                cd usermgmt
                go test ./... -count=1 -race "$@"
              '';
            };

            test-adminui = goApp {
              name = "test-adminui";
              description = "Run the adminui submodule's Go tests in isolation";
              text = ''
                cd adminui
                go test ./... -count=1 -race "$@"
              '';
            };

            test-loginpage = goApp {
              name = "test-loginpage";
              description = "Run the loginpage submodule's Go tests in isolation";
              text = ''
                cd loginpage
                go test ./... -count=1 -race "$@"
              '';
            };

            test-dashboardui = goApp {
              name = "test-dashboardui";
              description = "Run the dashboardui submodule's Go tests in isolation";
              text = ''
                cd dashboardui
                go test ./... -count=1 -race "$@"
              '';
            };

            test-integration = goApp {
              name = "test-integration";
              description = "Run the integration_test module's Go tests in isolation";
              text = ''
                cd integration_test
                go test ./... -count=1 -race "$@"
              '';
            };

            test-totp = goApp {
              name = "test-totp";
              description = "Run the usermgmt/totp submodule's Go tests in isolation";
              text = ''
                cd usermgmt/totp
                go test ./... -count=1 -race "$@"
              '';
            };

            test-webauthn = goApp {
              name = "test-webauthn";
              description = "Run the usermgmt/webauthn submodule's Go tests in isolation";
              text = ''
                cd usermgmt/webauthn
                go test ./... -count=1 -race "$@"
              '';
            };

            test-oauth2 = goApp {
              name = "test-oauth2";
              description = "Run the usermgmt/oauth2 submodule's Go tests in isolation";
              text = ''
                cd usermgmt/oauth2
                go test ./... -count=1 -race "$@"
              '';
            };

            build-datastar-demo = goApp {
              name = "build-datastar-demo";
              description = "Build the datastar-demo example binary";
              text = ''
                cd examples/datastar-demo
                go build ./... "$@"
              '';
            };

            build-admin-demo = goApp {
              name = "build-admin-demo";
              description = "Build the admin-demo example binary (runnable admin panel showcase)";
              text = ''
                cd examples/admin-demo
                go build ./... "$@"
              '';
            };

            build-dashboard-demo = goApp {
              name = "build-dashboard-demo";
              description = "Build the dashboard-demo example binary";
              text = ''
                cd examples/dashboard-demo
                go build ./... "$@"
              '';
            };

            build-catalog-demo = goApp {
              name = "build-catalog-demo";
              description = "Build the catalog-demo example binary";
              text = ''
                cd examples/catalog-demo
                go build ./... "$@"
              '';
            };

            build-adminui-css = {
              type = "app";
              meta.description = "Compile adminui Tailwind v4 CSS (tailwind.css → assets/admin-tw.css)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "build-adminui-css";
                  runtimeInputs = [
                    pkgs.tailwindcss_4
                    goPkg
                  ];
                  text = ''
                    cd adminui
                    # Resolve templ-components module dir at build time.
                    TC_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components 2>/dev/null || true)

                    TMP_CSS=$(mktemp --suffix=.css)
                    cp tailwind.css "$TMP_CSS"

                    # Add @source for adminui itself (the temp CSS lives in
                    # /tmp so Tailwind's auto-detection won't find our .templ
                    # files without this).
                    ADMINUI_DIR=$(pwd)
                    echo "@source \"$ADMINUI_DIR\";" >> "$TMP_CSS"

                    if [ -n "$TC_DIR" ]; then
                      # Copy ONLY .templ files to a temp dir.
                      # _templ.go are generated mirrors (same class strings,
                      # 3x larger). Scanning the full module cache causes
                      # 55 GB RAM usage — this approach uses <500 MB.
                      SCAN_DIR=$(mktemp -d)
                      for pkg in display feedback forms htmx icons layout navigation; do
                        if [ -d "$TC_DIR/$pkg" ]; then
                          cp "$TC_DIR/$pkg/"*.templ "$SCAN_DIR/" 2>/dev/null || true
                        fi
                      done
                      # errorpage is a SEPARATE family module (not a package
                      # inside the root module dir) and defines its runtime
                      # class strings in styles.go (Go source, NOT .templ) —
                      # without both, the error-page utility families are
                      # silently absent from the bundle while the build stays
                      # green (dashboardui M6-class false green).
                      ERRORPAGE_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components/errorpage 2>/dev/null || true)
                      if [ -n "$ERRORPAGE_DIR" ] && [ -d "$ERRORPAGE_DIR" ]; then
                        cp "$ERRORPAGE_DIR/"*.templ "$SCAN_DIR/" 2>/dev/null || true
                        cp "$ERRORPAGE_DIR/styles.go" "$SCAN_DIR/" 2>/dev/null || true
                      fi
                      # ADR-0049 (v1.27.2): the tone/token system emits
                      # accent-* classes from GO sources — the display
                      # component builders and the utils module's tone
                      # package — which no .templ scan can see. Without
                      # these the accent utility families are silently
                      # absent while the build stays green (the errorpage
                      # false-green class again).
                      UTILS_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components/utils 2>/dev/null || true)
                      for gosrc in "$TC_DIR/display/"*.go "$UTILS_DIR/"*.go "$UTILS_DIR/tone/"*.go; do
                        case "$gosrc" in
                          *_test.go) continue ;;
                        esac
                        cp "$gosrc" "$SCAN_DIR/" 2>/dev/null || true
                      done
                      echo "@source \"$SCAN_DIR\";" >> "$TMP_CSS"
                    fi

                    tailwindcss -i "$TMP_CSS" -o assets/admin-tw.css --minify

                    rm -f "$TMP_CSS"
                    [ -n "''${SCAN_DIR:-}" ] && rm -rf "$SCAN_DIR"
                    echo "Done: adminui/assets/admin-tw.css"
                  '';
                }
              );
            };

            build-dashboardui-css = {
              type = "app";
              meta.description = "Compile dashboardui Tailwind v4 CSS (tailwind.css → assets/dashboard-tw.css)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "build-dashboardui-css";
                  runtimeInputs = [
                    pkgs.tailwindcss_4
                    goPkg
                  ];
                  text = ''
                    cd dashboardui
                    # Resolve the templ-components ROOT module dir at build
                    # time. dashboardui requires only the icons/utils
                    # submodules (the root module is not in the build list),
                    # so derive the root extraction path from the icons
                    # version: the module cache lays out
                    #   $GOMODCACHE/github.com/larsartmann/templ-components@<ver>/
                    #   $GOMODCACHE/github.com/larsartmann/templ-components/icons@<ver>/
                    # The icons dir's PARENT is NOT the root module (it holds
                    # versioned submodule dirs) — the 2026-09-17 false green
                    # came exactly from that fallback copying zero .templ
                    # files and Tailwind emitting zero library utilities.
                    ICONS_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components/icons 2>/dev/null || true)
                    TC_VERSION=$(basename "''${ICONS_DIR:-}" | sed -n 's/^icons@//p')
                    if [ -z "$TC_VERSION" ]; then
                      echo "ERROR: cannot resolve templ-components/icons via 'go list -m' in dashboardui/ (run 'go mod download' there first)" >&2
                      exit 1
                    fi
                    TC_DIR="$(go env GOMODCACHE)/github.com/larsartmann/templ-components@$TC_VERSION"
                    if [ ! -d "$TC_DIR" ]; then
                      GOWORK=off go mod download "github.com/larsartmann/templ-components@$TC_VERSION" >&2 || true
                    fi
                    if [ ! -d "$TC_DIR" ]; then
                      echo "ERROR: templ-components root module not extracted at $TC_DIR (download failed)" >&2
                      exit 1
                    fi

                    TMP_CSS=$(mktemp --suffix=.css)
                    cp tailwind.css "$TMP_CSS"

                    # Since the 2026-09-22 full-templ migration dashboardui has
                    # its own .templ files; the library's components still emit
                    # Tailwind utilities at RUNTIME (class strings in library
                    # sources only), so scan BOTH the module's .templ files and
                    # the library's .templ + *_go.go class-map sources (NOT the
                    # 3x-larger _templ.go mirrors). errorpage is a separate
                    # family module — included below for the amber family.
                    SCAN_DIR=$(mktemp -d)
                    cp ./*.templ "$SCAN_DIR/" 2>/dev/null || true
                    for pkg in display feedback forms htmx icons layout navigation utils recipes; do
                      if [ -d "$TC_DIR/$pkg" ]; then
                        cp "$TC_DIR/$pkg/"*.templ "$SCAN_DIR/" 2>/dev/null || true
                        # Class maps for enums/variants live in the *_go.go
                        # sources (button_go.go holds every Button variant), NOT
                        # in .templ — without them whole variant families are
                        # silently missing from the bundle (found with
                        # ring-blue-300 after the M10 button swap).
                        cp "$TC_DIR/$pkg/"*_go.go "$SCAN_DIR/" 2>/dev/null || true
                      fi
                    done
                    ERRORPAGE_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components/errorpage 2>/dev/null || true)
                    if [ -n "$ERRORPAGE_DIR" ] && [ -d "$ERRORPAGE_DIR" ]; then
                      cp "$ERRORPAGE_DIR/"*.templ "$SCAN_DIR/" 2>/dev/null || true
                      # errorpage defines its runtime class strings in
                      # styles.go (Go source, NOT .templ) — without copying
                      # it the amber utility family is silently absent from
                      # the bundle while the build stays green (M6-class
                      # false green, found 2026-09-17).
                      cp "$ERRORPAGE_DIR/styles.go" "$SCAN_DIR/" 2>/dev/null || true
                    fi
                    if [ -z "$(find "$SCAN_DIR" -name '*.templ' -print -quit)" ]; then
                      echo "ERROR: zero .templ files copied from $TC_DIR — the @source scan would be empty (false-green guard)" >&2
                      rm -f "$TMP_CSS"; rm -rf "$SCAN_DIR"
                      exit 1
                    fi
                    echo "@source \"$SCAN_DIR\";" >> "$TMP_CSS"

                    tailwindcss -i "$TMP_CSS" -o assets/dashboard-tw.css --minify

                    rm -f "$TMP_CSS"
                    rm -rf "$SCAN_DIR"

                    # Canary: the output MUST contain utilities that adopted
                    # components emit at runtime (display.StatusBadge's badge
                    # classes live only in library .templ files) plus dark:
                    # variants. Absence means the @source scan failed — a
                    # utility-free stylesheet passed to users (exit 0 false
                    # green). Fail loudly instead. NOTE: minified CSS escapes
                    # the variant as dark\: — the canary greps the escaped
                    # form.
                    for needle in 'bg-green-100' 'bg-blue-100' 'bg-green-900' 'dark\\:' 'bg-amber-50' 'bg-amber-100' 'border-amber-200' 'bg-amber-900'; do
                      if ! grep -q "$needle" assets/dashboard-tw.css; then
                        echo "ERROR: canary '$needle' missing from assets/dashboard-tw.css — Tailwind scanned no templ-components source" >&2
                        exit 1
                      fi
                    done
                    echo "Done: dashboardui/assets/dashboard-tw.css ($(wc -c < assets/dashboard-tw.css) bytes, canaries OK)"
                  '';
                }
              );
            };

            build-setup-demo-css = {
              type = "app";
              meta.description = "Compile the setup-demo consumer stylesheet (tailwind.css → assets/app.css) that the login page loads at /app.css";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "build-setup-demo-css";
                  runtimeInputs = [
                    pkgs.tailwindcss_4
                    goPkg
                  ];
                  text = ''
                    cd examples/setup-demo
                    # The demo's login page (via setup → loginpage) renders
                    # templ-components Tailwind utilities. This app compiles
                    # the CONSUMER-side stylesheet — the same job every real
                    # setup consumer must do once (README "Styling").
                    #
                    # Scan sources (NOT the 3x-larger _templ.go mirrors):
                    #   - loginpage: page.templ + assets/login.js (the JS
                    #     injects lp-spinner/animate-spin classes at runtime)
                    #   - templ-components: the 5 packages loginpage imports,
                    #     .templ + *_go.go (variant class maps live in the
                    #     *_go.go sources — the M10 lesson)
                    LP_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/cqrs-htmx/loginpage/v4 || true)
                    if [ -z "$LP_DIR" ]; then
                      echo "ERROR: cannot resolve loginpage via 'go list -m' in examples/setup-demo (run 'go mod download' there first)" >&2
                      exit 1
                    fi
                    TC_DIR=$(GOWORK=off go list -m -f '{{.Dir}}' github.com/larsartmann/templ-components || true)
                    if [ -z "$TC_DIR" ]; then
                      echo "ERROR: cannot resolve templ-components via 'go list -m' in examples/setup-demo" >&2
                      exit 1
                    fi

                    TMP_CSS=$(mktemp --suffix=.css)
                    cp tailwind.css "$TMP_CSS"
                    echo "@source \"$LP_DIR\";" >> "$TMP_CSS"

                    SCAN_DIR=$(mktemp -d)
                    for pkg in layout forms display feedback utils; do
                      if [ -d "$TC_DIR/$pkg" ]; then
                        cp "$TC_DIR/$pkg/"*.templ "$SCAN_DIR/" 2>/dev/null || true
                        cp "$TC_DIR/$pkg/"*_go.go "$SCAN_DIR/" 2>/dev/null || true
                      fi
                    done
                    if [ -z "$(find "$SCAN_DIR" -name '*.templ' -print -quit)" ]; then
                      echo "ERROR: zero .templ files copied from $TC_DIR — the @source scan would be empty (false-green guard)" >&2
                      rm -f "$TMP_CSS"; rm -rf "$SCAN_DIR"
                      exit 1
                    fi
                    echo "@source \"$SCAN_DIR\";" >> "$TMP_CSS"

                    mkdir -p assets
                    tailwindcss -i "$TMP_CSS" -o assets/app.css --minify

                    rm -f "$TMP_CSS"; rm -rf "$SCAN_DIR"

                    # Canaries: utilities the login page emits at runtime —
                    # library button/input classes, dark: variants (escaped
                    # form in minified CSS), and the JS-injected spinner.
                    for needle in 'animate-spin' 'text-blue-600' 'bg-gray-900' 'dark\\:' 'rounded-md'; do
                      if ! grep -q "$needle" assets/app.css; then
                        echo "ERROR: canary '$needle' missing from assets/app.css — Tailwind scanned no loginpage/templ-components source" >&2
                        exit 1
                      fi
                    done
                    echo "Done: examples/setup-demo/assets/app.css ($(wc -c < assets/app.css) bytes, canaries OK)"
                  '';
                }
              );
            };

            gen = {
              type = "app";
              meta.description = "Regenerate adminui + loginpage + dashboardui templ components (module-dir generation is canonical, pinned to CI's templ v0.3.1100 via templGen) and normalize formatting";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "templ-generate";
                  runtimeInputs = [
                    goPkg
                    templGen
                  ];
                  text = ''
                    (cd adminui && templ generate && gofmt -w ./*_templ.go)
                    (cd loginpage && templ generate && gofmt -w ./*_templ.go)
                    (cd dashboardui && templ generate && gofmt -w ./*_templ.go)
                    echo "Done: adminui + loginpage + dashboardui templ components regenerated (module-dir, bare FileName) and formatted"
                  '';
                }
              );
            };

            render-diagrams = {
              type = "app";
              meta.description = "Render all .d2 source files under docs/ to SVG (dark canvas → theme 200, light → default)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "render-diagrams";
                  runtimeInputs = [ pkgs.d2 ];
                  text = ''
                    shopt -s nullglob
                    found=0
                    for file in docs/**/*.d2 docs/*.d2; do
                      [ -f "$file" ] || continue
                      found=1
                      out="''${file%.d2}.svg"
                      if sed -n '1,10p' "$file" | grep -qE 'style:\s*\{[^}]*fill:\s*"#[01][0-9a-fA-F]{5}"'; then
                        echo "[dark]  $file"
                        d2 --layout=elk --theme=200 "$file" "$out"
                      else
                        echo "[light] $file"
                        d2 --layout=elk "$file" "$out"
                      fi
                    done
                    if [ "$found" -eq 0 ]; then
                      echo "No .d2 files found under docs/"
                      exit 1
                    fi
                  '';
                }
              );
            };

            errorfamily = {
              type = "app";
              meta.description = "Verify all errors use go-error-family constructors (no stdlib errors.New/fmt.Errorf/errors.Join)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-errorfamily";
                  runtimeInputs = [ pkgs.go ];
                  text = ''
                    # Root + usermgmt + adminui + identity-model + dashboardui + loginpage + datastar + huma:
                    # error-family constructors are mandatory in non-test code.
                    # Auth sub-modules (totp/webauthn/oauth2) are intentionally exempt:
                    # they don't import go-cqrs-lite/event/v4 (keeping deps minimal), and
                    # the Service layer wraps all provider errors with event.Wrapf at the
                    # boundary — so error families are assigned at the correct layer.
                    #
                    # Uses a Go AST-based scanner (go/parser) instead of ripgrep, which
                    # inherently ignores ALL comment types (//, /* */, inline, multi-line).
                    set -euo pipefail
                    export GOWORK=off
                    export GOEXPERIMENT=jsonv2

                    check_module() {
                      local dir="$1"
                      local name="$2"
                      echo "==> $name"
                      go run scripts/checks/errorfamily_scanner.go "$dir"
                      echo "  OK"
                    }

                    check_module "." "Root module"
                    check_module "usermgmt" "usermgmt submodule"
                    check_module "adminui" "adminui submodule"
                    check_module "identity-model" "identity-model submodule"
                    check_module "dashboardui" "dashboardui submodule"
                    check_module "loginpage" "loginpage submodule"
                    check_module "datastar" "datastar submodule"
                    check_module "huma" "huma adapter submodule"

                    echo "All modules pass errorfamily check."
                  '';
                }
              );
            };

            check-modules = {
              type = "app";
              meta.description = "Run all module architecture checks (isolation, dep budgets, version drift, release train, replaces, docs). DEFAULT: run EVERY stage, print a red/green summary, exit 1 if any failed (report-then-fail since round-45 M11 — abort-at-first-red let a local green skip ~24 stages, the gotcha-40-local class). --sequential: abort at first red (fast partial pass). --report: alias of the default.";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-modules";
                  runtimeInputs = [
                    goPkg
                    pkgs.python3
                    pkgs.shellcheck
                    pkgs.golangci-lint
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    if [ "''${1:-}" = "--sequential" ]; then
                      bash bash scripts/checks/check-module-isolation.sh
                      bash bash scripts/checks/check-module-isolation.sh --examples
                      bash bash scripts/selftests/test-check-module-isolation.sh
                      bash bash scripts/checks/check-dep-budgets.sh
                      bash bash scripts/selftests/test-check-dep-budgets.sh
                      bash bash scripts/checks/check-go-toolchain.sh
                      bash bash scripts/checks/check-workspace-build.sh
                      bash bash scripts/selftests/test-check-workspace-build.sh
                      bash bash scripts/checks/check-version-drift.sh --strict
                    bash bash scripts/selftests/test-check-version-drift.sh
                    bash bash scripts/checks/check-lint-sweep.sh
                    bash bash scripts/selftests/test-check-lint-sweep.sh
                      bash bash scripts/tools/tidy-sweep.sh
                      bash bash scripts/checks/check-release-train.sh
                      bash bash scripts/checks/check-upstream-treadmill.sh
                      bash bash scripts/selftests/test-check-upstream-treadmill.sh
                      bash bash scripts/selftests/test-wave-tag.sh
                      bash bash scripts/checks/check-vcs-cache.sh
                      bash bash scripts/selftests/test-check-vcs-cache.sh
                      bash bash scripts/checks/check-css-bundles.sh
                      bash bash scripts/selftests/test-check-css-bundles.sh
                      bash bash scripts/checks/check-css-bundle-classes.sh
                      bash bash scripts/selftests/test-check-css-bundle-classes.sh
                      bash bash scripts/checks/check-replace-directives.sh
                      bash bash scripts/checks/check-docs-freshness.sh
                      bash bash scripts/selftests/test-check-docs-freshness.sh
                      bash bash scripts/checks/check-docs-links.sh
                      bash bash scripts/checks/check-readme-quickstart.sh
                      bash bash scripts/selftests/test-check-readme-quickstart.sh
                      bash bash scripts/checks/check-status-annotations.sh
                      bash bash scripts/selftests/test-check-status-annotations.sh
                      bash python3 scripts/checks/check-status-rows.py
                      bash bash scripts/selftests/test-check-status-rows.sh
                      bash bash scripts/selftests/test-normalize-status-rows.sh
                      bash bash scripts/checks/check-todo-hygiene.sh
                      bash bash scripts/selftests/test-check-todo-hygiene.sh
                      bash bash scripts/checks/check-conflict-markers.sh
                      bash bash scripts/selftests/test-check-conflict-markers.sh
                      bash bash scripts/checks/check-no-self-symlinks.sh
                      bash bash scripts/selftests/test-check-no-self-symlinks.sh
                      bash bash scripts/checks/check-goos-filename.sh
                      bash bash scripts/selftests/test-check-goos-filename.sh
                      bash bash scripts/checks/check-readme-unreleased.sh
                      bash bash scripts/selftests/test-check-readme-unreleased.sh
                      bash bash scripts/checks/check-features-claims.sh
                      bash bash scripts/selftests/test-check-features-claims.sh
                      bash bash scripts/selftests/test-dep-footprint.sh
                      bash bash scripts/selftests/test-landing-helpers.sh
                      bash bash scripts/checks/check-browser-script-size.sh
                      bash bash scripts/selftests/test-check-browser-script-size.sh
                      bash bash scripts/checks/check-debug-files.sh
                      bash bash scripts/selftests/test-check-debug-files.sh
                      bash bash scripts/selftests/test-e2e-kill-strays.sh
                      bash bash scripts/checks/check-root-size.sh
                      bash bash scripts/selftests/test-check-root-size.sh
                      bash bash scripts/checks/check-root-clusters.sh
                      bash bash scripts/selftests/test-check-root-clusters.sh
                      bash bash scripts/checks/docs-gates-battery.sh
                      bash bash scripts/selftests/test-docs-gates-battery.sh
                      bash bash scripts/selftests/test-evict-archive.sh
                      bash bash scripts/selftests/test-archive-status.sh
                      bash bash scripts/checks/check-docs-tail-budget.sh --ratchet
                      bash bash scripts/checks/check-docs-corpus-budget.sh --ratchet
                      bash bash scripts/selftests/test-check-docs-corpus-budget.sh
                      bash bash scripts/selftests/test-bump-dep.sh
                      bash bash scripts/selftests/test-check-templ-codegen-staged.sh
                      bash bash scripts/checks/check-session-route-wrappers.sh
                      bash bash scripts/selftests/test-check-session-route-wrappers.sh
                      bash bash scripts/checks/check-permission-surface.sh
                      bash bash scripts/selftests/test-check-permission-surface.sh
                      bash bash scripts/checks/check-adminui-surface.sh
                      bash bash scripts/selftests/test-check-adminui-surface.sh
                      bash bash scripts/checks/check-permission-maturity.sh --ratchet
                      bash bash scripts/selftests/test-check-permission-maturity.sh
                      bash bash scripts/selftests/test-check-policy-rows.sh
                      bash bash scripts/checks/check-module-layers.sh
                      bash bash scripts/selftests/test-check-module-layers.sh
                      bash bash scripts/checks/check-branching-flow.sh
                      bash bash scripts/selftests/test-check-branching-flow.sh
                      bash bash scripts/checks/check-shellcheck.sh
                      bash bash scripts/selftests/test-check-shellcheck.sh
                      bash bash scripts/checks/check-route-postures.sh
                      bash bash scripts/selftests/test-check-route-postures.sh
                      echo ""
                      echo "All module architecture checks passed"
                      exit 0
                    fi
                    stages=(
                        "module-isolation:bash scripts/checks/check-module-isolation.sh"
                        "module-isolation-examples:bash scripts/checks/check-module-isolation.sh --examples"
                        "module-isolation-self-test:bash scripts/selftests/test-check-module-isolation.sh"
                        "dep-budgets:bash scripts/checks/check-dep-budgets.sh"
                        "dep-budgets-self-test:bash scripts/selftests/test-check-dep-budgets.sh"
                        "go-toolchain:bash scripts/checks/check-go-toolchain.sh"
                        "workspace-build:bash scripts/checks/check-workspace-build.sh"
                        "workspace-build-self-test:bash scripts/selftests/test-check-workspace-build.sh"
                        "version-drift:bash scripts/checks/check-version-drift.sh --strict"
                        "version-drift-self-test:bash scripts/selftests/test-check-version-drift.sh"
                        "lint-sweep:bash scripts/checks/check-lint-sweep.sh"
                        "lint-sweep-self-test:bash scripts/selftests/test-check-lint-sweep.sh"
                        "tidy-sweep:bash scripts/tools/tidy-sweep.sh"
                        "release-train:bash scripts/checks/check-release-train.sh"
                        "release-train-self-test:bash scripts/selftests/test-check-release-train.sh"
                        "upstream-treadmill:bash scripts/checks/check-upstream-treadmill.sh"
                        "upstream-treadmill-self-test:bash scripts/selftests/test-check-upstream-treadmill.sh"
                        "wave-tag-self-test:bash scripts/selftests/test-wave-tag.sh"
                        "vcs-cache:bash scripts/checks/check-vcs-cache.sh"
                        "vcs-cache-self-test:bash scripts/selftests/test-check-vcs-cache.sh"
                        "css-bundles:bash scripts/checks/check-css-bundles.sh"
                        "css-bundles-self-test:bash scripts/selftests/test-check-css-bundles.sh"
                        "css-bundle-classes:bash scripts/checks/check-css-bundle-classes.sh"
                        "css-bundle-classes-self-test:bash scripts/selftests/test-check-css-bundle-classes.sh"
                        "preflight-self-test:bash scripts/selftests/test-preflight-tree-check.sh"
                        "wait-tree-quiet-self-test:bash scripts/selftests/test-wait-tree-quiet.sh"
                        "train-preflight-self-test:bash scripts/selftests/test-train-preflight.sh"
                        "push-and-watch-self-test:bash scripts/selftests/test-push-and-watch.sh"
                        "verify-remote-tags-self-test:bash scripts/selftests/test-verify-remote-tags.sh"
                        "train-consumers-hermetic:bash scripts/checks/check-train-consumers-hermetic.sh"
                        "train-consumers-hermetic-self-test:bash scripts/selftests/test-check-train-consumers-hermetic.sh"
                        "status-rows-equivalence-self-test:bash scripts/selftests/test-status-table-equivalence.sh"
                        "train-lag-report-self-test:bash scripts/selftests/test-train-lag-report.sh"
                        "replace-directives:bash scripts/checks/check-replace-directives.sh"
                        "docs-freshness:bash scripts/checks/check-docs-freshness.sh"
                        "docs-freshness-self-test:bash scripts/selftests/test-check-docs-freshness.sh"
                        "docs-links:bash scripts/checks/check-docs-links.sh"
                        "readme-quickstart:bash scripts/checks/check-readme-quickstart.sh"
                        "readme-quickstart-self-test:bash scripts/selftests/test-check-readme-quickstart.sh"
                        "status-annotations:bash scripts/checks/check-status-annotations.sh"
                        "status-annotations-self-test:bash scripts/selftests/test-check-status-annotations.sh"
                        "status-rows:python3 scripts/checks/check-status-rows.py"
                        "status-rows-self-test:bash scripts/selftests/test-check-status-rows.sh"
                        "status-rows-normalize-self-test:bash scripts/selftests/test-normalize-status-rows.sh"
                        "todo-hygiene:bash scripts/checks/check-todo-hygiene.sh"
                        "todo-hygiene-self-test:bash scripts/selftests/test-check-todo-hygiene.sh"
                        "conflict-markers:bash scripts/checks/check-conflict-markers.sh"
                        "conflict-markers-self-test:bash scripts/selftests/test-check-conflict-markers.sh"
                        "no-self-symlinks:bash scripts/checks/check-no-self-symlinks.sh"
                        "no-self-symlinks-self-test:bash scripts/selftests/test-check-no-self-symlinks.sh"
                        "goos-filename:bash scripts/checks/check-goos-filename.sh"
                        "goos-filename-self-test:bash scripts/selftests/test-check-goos-filename.sh"
                        "readme-unreleased:bash scripts/checks/check-readme-unreleased.sh"
                        "readme-unreleased-self-test:bash scripts/selftests/test-check-readme-unreleased.sh"
                        "features-claims:bash scripts/checks/check-features-claims.sh"
                        "features-claims-self-test:bash scripts/selftests/test-check-features-claims.sh"
                        "dep-footprint-self-test:bash scripts/selftests/test-dep-footprint.sh"
                        "landing-helpers-self-test:bash scripts/selftests/test-landing-helpers.sh"
                        "browser-script-size:bash scripts/checks/check-browser-script-size.sh"
                        "browser-script-size-self-test:bash scripts/selftests/test-check-browser-script-size.sh"
                        "debug-files:bash scripts/checks/check-debug-files.sh"
                        "debug-files-self-test:bash scripts/selftests/test-check-debug-files.sh"
                        "e2e-kill-strays-self-test:bash scripts/selftests/test-e2e-kill-strays.sh"
                        "root-size:bash scripts/checks/check-root-size.sh"
                        "root-size-self-test:bash scripts/selftests/test-check-root-size.sh"
                        "root-clusters:bash scripts/checks/check-root-clusters.sh"
                        "root-clusters-self-test:bash scripts/selftests/test-check-root-clusters.sh"
                        "docs-gates-battery:bash scripts/checks/docs-gates-battery.sh"
                        "docs-gates-battery-self-test:bash scripts/selftests/test-docs-gates-battery.sh"
                        "evict-archive-self-test:bash scripts/selftests/test-evict-archive.sh"
                        "archive-status-self-test:bash scripts/selftests/test-archive-status.sh"
                        "tail-budget-ratchet:bash scripts/checks/check-docs-tail-budget.sh --ratchet"
                        "corpus-budget-ratchet:bash scripts/checks/check-docs-corpus-budget.sh --ratchet"
                        "corpus-budget-self-test:bash scripts/selftests/test-check-docs-corpus-budget.sh"
                        "bump-dep-self-test:bash scripts/selftests/test-bump-dep.sh"
                        "templ-codegen-staged-self-test:bash scripts/selftests/test-check-templ-codegen-staged.sh"
                        "erraudit-inventory-self-test:bash scripts/selftests/test-erraudit-inventory.sh"
                      "erraudit-strict-advisory:bash scripts/checks/erraudit-inventory.sh --strict"
                      "bench-adminui-advisory:bash scripts/tools/bench-adminui.sh"
                        "cqrs-lint-gate-self-test:bash scripts/selftests/test-check-cqrs-lint.sh"
                        "session-route-wrappers:bash scripts/checks/check-session-route-wrappers.sh"
                        "session-route-wrappers-self-test:bash scripts/selftests/test-check-session-route-wrappers.sh"
                        "permission-surface:bash scripts/checks/check-permission-surface.sh"
                        "permission-surface-self-test:bash scripts/selftests/test-check-permission-surface.sh"
                        "adminui-surface:bash scripts/checks/check-adminui-surface.sh"
                        "adminui-surface-self-test:bash scripts/selftests/test-check-adminui-surface.sh"
                        "permission-maturity:bash scripts/checks/check-permission-maturity.sh --ratchet"
                        "permission-maturity-self-test:bash scripts/selftests/test-check-permission-maturity.sh"
                        "policy-rows-self-test:bash scripts/selftests/test-check-policy-rows.sh"
                        "module-layers:bash scripts/checks/check-module-layers.sh"
                        "module-layers-self-test:bash scripts/selftests/test-check-module-layers.sh"
                        "streamid-identity:bash scripts/checks/check-streamid-identity.sh"
                        "streamid-identity-self-test:bash scripts/selftests/test-check-streamid-identity.sh"
                        "root-files:bash scripts/checks/check-root-files.sh --strict"
                        "root-files-self-test:bash scripts/selftests/test-check-root-files.sh"
                        "large-files:bash scripts/checks/check-large-files.sh --all"
                        "service-methods:bash scripts/checks/check-service-methods.sh"
                        "service-methods-self-test:bash scripts/selftests/test-check-service-methods.sh"
                        "libs-report-count:bash scripts/checks/check-libs-report-count.sh --strict"
                        "libs-report-count-self-test:bash scripts/selftests/test-check-libs-report-count.sh"
                        "reexport-policy:bash scripts/checks/check-reexport-policy.sh --strict"
                        "reexport-policy-self-test:bash scripts/selftests/test-check-reexport-policy.sh"
                        "buildflow-skips:bash scripts/checks/check-buildflow-skips.sh"
                        "buildflow-skips-self-test:bash scripts/selftests/test-check-buildflow-skips.sh"
                        "verify-tag-fixtures-untidy:bash scripts/checks/check-verify-tag-fixtures-untidy.sh"
                        "verify-tag-fixtures-untidy-self-test:bash scripts/selftests/test-check-verify-tag-fixtures-untidy.sh"
                        "skill-claims:bash scripts/checks/check-skill-claims.sh"
                        "skill-claims-self-test:bash scripts/selftests/test-check-skill-claims.sh"
                        "skill-snippets:bash scripts/checks/check-skill-snippets.sh"
                        "skill-snippets-self-test:bash scripts/selftests/test-check-skill-snippets.sh"
                        "readme-splitbrain:bash scripts/checks/check-readme-splitbrain.sh"
                        "family-release-consumable:bash scripts/checks/check-family-release-consumable.sh"
                        "family-release-consumable-self-test:bash scripts/selftests/test-check-family-release-consumable.sh"
                        "selftest-env-leaks:bash scripts/checks/check-selftest-env-leaks.sh"
                        "selftest-env-leaks-self-test:bash scripts/selftests/test-check-selftest-env-leaks.sh"
                        "branching-flow:bash scripts/checks/check-branching-flow.sh"
                        "branching-flow-self-test:bash scripts/selftests/test-check-branching-flow.sh"
                      "check-modules-parity-self-test:bash scripts/selftests/test-check-modules-parity.sh"
                      "readme-badges:bash scripts/checks/check-readme-badges.sh"
                      "readme-badges-self-test:bash scripts/selftests/test-check-readme-badges.sh"
                      "pr-secrets:python3 scripts/checks/check-pr-secrets.py"
                      "pr-secrets-self-test:bash scripts/selftests/test-check-pr-secrets.sh"
                      "dependabot-alerts:bash scripts/checks/check-dependabot-alerts.sh"
                      "coverage-threshold-self-test:bash scripts/selftests/test-check-coverage-threshold.sh"
                      "shellcheck-scripts:bash scripts/checks/check-shellcheck.sh"
                      "shellcheck-scripts-self-test:bash scripts/selftests/test-check-shellcheck.sh"
                      "route-postures:bash scripts/checks/check-route-postures.sh"
                      "route-postures-self-test:bash scripts/selftests/test-check-route-postures.sh"
                    )
                    red=0
                    for stage in "''${stages[@]}"; do
                      name="''${stage%%:*}"
                      cmd="''${stage#*:}"
                      if output=$($cmd 2>&1); then
                        echo "  PASS $name"
                      else
                        echo "  FAIL $name"
                        printf '%s\n' "$output" | sed 's/^/      /' | tail -15
                        red=$((red + 1))
                      fi
                    done
                    echo ""
                    if [ "$red" -gt 0 ]; then
                      echo "FAILED: $red of ''${#stages[@]} module architecture checks failed"
                      exit 1
                    fi
                    echo "OK: all ''${#stages[@]} module architecture checks passed"
                    exit 0
                  '';
                }
              );
            };

            check-dependabot-alerts = {
              type = "app";
              meta.description = "ADVISORY dependabot-alert watch (gh api; auth-absent = CI warning / local exit 3; manifest-path trap printed) — round-45 M18";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-dependabot-alerts";
                  runtimeInputs = [
                    pkgs.gh
                    pkgs.jq
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-dependabot-alerts.sh "$@"
                  '';
                }
              );
            };

            check-pr-secrets = {
              type = "app";
              meta.description = "No-permanently-red-PR gate: every pull_request job consuming secrets.* must be skip-gated on a presence probe (the architecture-gate-preflight shape) — round-45 M16";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-pr-secrets";
                  runtimeInputs = [ pkgs.python3 ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    python3 scripts/checks/check-pr-secrets.py "$@"
                  '';
                }
              );
            };

            check-readme-badges = {
              type = "app";
              meta.description = "Resolve every img.shields.io badge in README.md to its JSON truth (fails on no-tags/inaccessible/lying verdicts; network failure = warning under CI, exit 4 locally) — round-45 M15";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-readme-badges";
                  runtimeInputs = [ pkgs.curl ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-readme-badges.sh "$@"
                  '';
                }
              );
            };

            check-readme-unreleased = {
              type = "app";
              meta.description = "Refuse a README What-you-get claim go get cannot deliver: a root symbol not in the newest root tag must sit on a bullet marked unreleased";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-readme-unreleased";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-readme-unreleased.sh "$@"
                  '';
                }
              );
            };

            test-check-readme-unreleased = {
              type = "app";
              meta.description = "Fixture self-test for check-readme-unreleased.sh (10 cases: tag-symbol bullet passes / unmarked HEAD-only symbol fails / unreleased marker passes / cqrshtmx.NoSuchThing fails / bare word ignored / pinned newer tag / no What-you-get heading rc 2 / tagless repo rc 2 / other-package mention ignored / env-added symbol fails)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-readme-unreleased";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-readme-unreleased.sh
                  '';
                }
              );
            };

            check-erraudit-strict = {
              type = "app";
              meta.description = "ADVISORY strict erraudit sweep (gotcha 44 canonical: --max --disable generic_return per module) — report-only until a green advisory month, then promote to blocking (M01 verdict 5, round-45 M12)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-erraudit-strict";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/erraudit-inventory.sh --strict "$@"
                  '';
                }
              );
            };

            check-docs-freshness = {
              type = "app";
              meta.description = "Scan .md files for version strings that don't match go.mod";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-docs-freshness";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-docs-freshness.sh
                  '';
                }
              );
            };

            check-docs-links = {
              type = "app";
              meta.description = "Check all markdown file-path links resolve correctly";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-docs-links";
                  runtimeInputs = [
                    pkgs.findutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-docs-links.sh
                  '';
                }
              );
            };

            check-readme-quickstart = {
              type = "app";
              meta.description = "Compile the README quick-start fence in a throwaway consumer module (GOWORK=off, real module graph — the README-lies class dies here)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-readme-quickstart";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                  ];
                  text = ''
                    export GOTOOLCHAIN=local
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-readme-quickstart.sh
                  '';
                }
              );
            };

            check-status-annotations = {
              type = "app";
              meta.description = "Presence gate for archived status-report annotations (inline strikethrough + dated blockquote since 2026-09-09; older reports LEGACY-EXEMPT)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-status-annotations";
                  runtimeInputs = [
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-status-annotations.sh
                  '';
                }
              );
            };

            check-session-route-wrappers = {
              type = "app";
              meta.description = "ADR-0055 invariant gate: every /auth/* route whose handler reads the session context must be registered behind h.withSession — a bare context-only mount is a dead route, an ungated ceremony is a takeover hole";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-session-route-wrappers";
                  runtimeInputs = [
                    pkgs.gnugrep
                    pkgs.gawk
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-session-route-wrappers.sh
                  '';
                }
              );
            };

            check-streamid-identity = {
              type = "app";
              meta.description = "Gotcha-25/D12 invariant gate: StreamID().String() is display-form (StreamMarker-branded under the in-flight id train), never identity — every occurrence must sit in the pinned display allowlist; identity positions use .Get()";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-streamid-identity";
                  runtimeInputs = [
                    pkgs.gnugrep
                    pkgs.gawk
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-streamid-identity.sh
                  '';
                }
              );
            };

            check-root-files = {
              type = "app";
              meta.description = "Root-declutter gate: freeze the tracked non-Go file set at repo root (the biome.json class — configs nothing consumes); new root files need a visible baseline bump in the same commit";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-root-files";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.gnugrep
                    pkgs.coreutils
                    pkgs.diffutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-root-files.sh --strict
                  '';
                }
              );
            };

            check-libs-report-count = {
              type = "app";
              meta.description = "Fleet-series integrity gate: docs/review/libs report files must equal the index.html table rows in BOTH directions at the pinned size (the go-etag drop class)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-libs-report-count";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.diffutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-libs-report-count.sh --strict
                  '';
                }
              );
            };

            test-check-libs-report-count = {
              type = "app";
              meta.description = "Fixture self-test for check-libs-report-count.sh (11 cases: green/file-without-row/row-without-file/FORMAT-invisible/shrink/duplicate-row/advisory/strict/update-refused/update-green/missing-baseline)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-libs-report-count";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-libs-report-count.sh
                  '';
                }
              );
            };

            check-reexport-policy = {
              type = "app";
              meta.description = "ADR-0062 Direct Imports Only: no alias file outside the baseline, no alias growth, every re-export deprecated and pointed at the package that owns the symbol";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-reexport-policy";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.findutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-reexport-policy.sh "$@"
                  '';
                }
              );
            };

            test-check-reexport-policy = {
              type = "app";
              meta.description = "Fixture self-test for check-reexport-policy.sh (13 cases: clean/shrink/unexported/exempt class/new file/growth/empty reexport file/no deprecation/unnamed target/unclassified file/unknown class/advisory/missing baseline)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-reexport-policy";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.findutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-reexport-policy.sh "$@"
                  '';
                }
              );
            };

            check-family-release-consumable = {
              type = "app";
              meta.description = "R2 guard: reject upstream tags whose go.mod carries placeholder pseudo-version requires (vX.Y.Z-00010101000000-...) — the templ-components v1.20.0 poison class that blocks every consumer push with a misleading unknown revision";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-family-release-consumable";
                  runtimeInputs = [
                    pkgs.curl
                    pkgs.gnugrep
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-family-release-consumable.sh "$@"
                  '';
                }
              );
            };

            check-selftest-env-leaks = {
              type = "app";
              meta.description = "Gotcha-27c audit mechanized: every self-tested checker that branches on CI must strip CI (env -u CI) in its fixture self-test — GitHub runners export CI=true globally, so unguarded self-tests cover the WRONG branch";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-selftest-env-leaks";
                  runtimeInputs = [
                    pkgs.gnugrep
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-selftest-env-leaks.sh
                  '';
                }
              );
            };

            ci-parity-check = {
              type = "app";
              meta.description = "Gotcha-27c as one command: CI=true fixture self-tests + per-go.mod tidy -diff + lint + test + check-modules — the local battery that surfaces ALL reds in one pass before a push";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "ci-parity-check";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.bash
                    pkgs.nix
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/ci-parity-check.sh "$@"
                  '';
                }
              );
            };

            check-status-rows = {
              type = "app";
              meta.description = "Row-integrity gate for archived status reports: PARTIAL rows (cells disagree within one row) fail; deliberately-mixed tables are counted, not failed";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-status-rows";
                  runtimeInputs = [
                    pkgs.python3
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    python3 scripts/checks/check-status-rows.py
                  '';
                }
              );
            };

            test-status-rows = {
              type = "app";
              meta.description = "Fixture self-test for check-status-rows.py (12 cases: partial/mixed/code-span/header-only/dir/missing)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-status-rows";
                  runtimeInputs = [
                    pkgs.python3
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-status-rows.sh
                  '';
                }
              );
            };

            normalize-status-rows = {
              type = "app";
              meta.description = "Fixer for PARTIAL table rows in archived status reports (whole-row strike). Companion to check-status-rows; pass --dry-run to list without writing";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "normalize-status-rows";
                  runtimeInputs = [
                    pkgs.python3
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    python3 scripts/tools/normalize-status-rows.py "$@"
                  '';
                }
              );
            };

            test-normalize-status-rows = {
              type = "app";
              meta.description = "Fixture self-test for normalize-status-rows.py (5 cases: whole-row strike, clean/STRUCK untouched, code-span literal, idempotent, dry-run)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-normalize-status-rows";
                  runtimeInputs = [
                    pkgs.python3
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-normalize-status-rows.sh
                  '';
                }
              );
            };

            check-docs-tail-budget = {
              type = "app";
              meta.description = "Live docs/status/*.md tail: advisory vs the absolute budget of 3, --strict exits 1, --ratchet is the blocking mode wired into check-modules + CI (fails on growth past docs/status/TAIL_BASELINE)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-docs-tail-budget";
                  runtimeInputs = [
                    pkgs.findutils
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-docs-tail-budget.sh "$@"
                  '';
                }
              );
            };

            test-check-docs-tail-budget = {
              type = "app";
              meta.description = "Fixture self-test for check-docs-tail-budget.sh (5 cases: within/over/advisory/strict/README-excluded/budget-override)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-docs-tail-budget";
                  runtimeInputs = [
                    pkgs.findutils
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-docs-tail-budget.sh
                  '';
                }
              );
            };

            check-docs-corpus-budget = {
              type = "app";
              meta.description = "Ratchet on the whole docs corpus (markdown lines under docs/), baseline in docs/CORPUS_BASELINE; --ratchet fails on growth, --update-baseline justifies deliberate growth, --files prints per-directory counts";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-docs-corpus-budget";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-docs-corpus-budget.sh "$@"
                  '';
                }
              );
            };

            test-check-docs-corpus-budget = {
              type = "app";
              meta.description = "Fixture self-test for check-docs-corpus-budget.sh (9 cases: at/over/below baseline, missing, malformed, update, report mode, files table, empty tree)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-docs-corpus-budget";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-docs-corpus-budget.sh
                  '';
                }
              );
            };

            check-todo-hygiene = {
              type = "app";
              meta.description = "Four TODO_LIST.md hygiene rules: no [x] rows, no struck-title rows, no section >30% dead, header <1500 chars with no paragraph >300";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-todo-hygiene";
                  runtimeInputs = [
                    pkgs.gawk
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-todo-hygiene.sh "$@"
                  '';
                }
              );
            };

            test-check-todo-hygiene = {
              type = "app";
              meta.description = "Fixture self-test for check-todo-hygiene.sh (10 cases: clean/[x]/struck-title/inline-strike/section-death/long-paragraph/header-total/missing/empty/verbose)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-todo-hygiene";
                  runtimeInputs = [
                    pkgs.gawk
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-todo-hygiene.sh
                  '';
                }
              );
            };

            check-lint-sweep = goApp {
              name = "check-lint-sweep";
              description = "Per-module HERMETIC golangci-lint parity sweep (CI's lint matrix, run locally before the push — the gotcha-50 class workspace-mode lint cannot see)";
              runtimeInputs = [ pkgs.golangci-lint ];
              text = ''
                cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                bash scripts/checks/check-lint-sweep.sh "''${@:-}"
              '';
            };

            check-conflict-markers = {
              type = "app";
              meta.description = "Refuse a committed merge-conflict marker (the auto-commit daemon twice committed a stash-pop conflict into docs/CORPUS_BASELINE, reddening the corpus ratchet for every committer)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-conflict-markers";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-conflict-markers.sh "$@"
                  '';
                }
              );
            };

            test-check-conflict-markers = {
              type = "app";
              meta.description = "Fixture self-test for check-conflict-markers.sh (14 cases: clean/marker-per-marker/mid-line quote/code-span quote/untracked file/non-repo/multi-marker file/staged index/linked worktree)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-conflict-markers";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-conflict-markers.sh
                  '';
                }
              );
            };

            check-no-self-symlinks = {
              type = "app";
              meta.description = "Refuse a self-referential symlink in the repo tree (the auto-commit daemon committed five absolute-path <module>/<module> links on 2026-12-08; jscpd died with ELOOP on the recursion)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-no-self-symlinks";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gawk
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-no-self-symlinks.sh "$@"
                  '';
                }
              );
            };

            test-check-no-self-symlinks = {
              type = "app";
              meta.description = "Fixture self-test for check-no-self-symlinks.sh (14 cases: clean tree/absolute + relative self-cycles/sibling link/outside target/dangling link/node_modules exclusions/nested cycle/staged index/non-git root/real repo)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-no-self-symlinks";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.git
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-no-self-symlinks.sh
                  '';
                }
              );
            };

            check-goos-filename = {
              type = "app";
              meta.description = "Refuse a Go file whose NAME carries a GOOS/GOARCH build constraint its //go:build line does not declare (gotcha 74: tracking_js_test.go was silently never compiled)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-goos-filename";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gawk
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-goos-filename.sh "$@"
                  '';
                }
              );
            };

            test-check-goos-filename = {
              type = "app";
              meta.description = "Fixture self-test for check-goos-filename.sh (13 cases: clean/untagged _js_test.go/tagged pass/_linux.go/non-platform token/compound line/other token/late line/testdata/untracked/non-repo/unknown argument)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-goos-filename";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-goos-filename.sh
                  '';
                }
              );
            };

            check-features-claims = {
              type = "app";
              meta.description = "Refuse a FEATURES.md table row naming a cqrshtmx.<Name> that no root-level non-test Go file at HEAD declares (the feature contract must not sell a symbol nobody can import)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-features-claims";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-features-claims.sh "$@"
                  '';
                }
              );
            };

            test-check-features-claims = {
              type = "app";
              meta.description = "Fixture self-test for check-features-claims.sh (7 cases: clean pass / unknown symbol names line / non-root htmx.Target ignored / prose ignored / no-cqrshtmx table rc 2 / missing FEATURES rc 2 / env symbol fails)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-features-claims";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-features-claims.sh
                  '';
                }
              );
            };

            dep-footprint = {
              type = "app";
              meta.description = "Render the dependency-footprint table for the workspace: --markdown prints exactly the README Dependency-footprint table (same header, alignment and row order, so a regeneration is a paste, not a reflow), --from-tsv <file> feeds a canned TSV through the same renderer; the default TSV output stays byte-identical (a missing file exits 2)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "dep-footprint";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.go
                    pkgs.jq
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/dep-footprint.sh "$@"
                  '';
                }
              );
            };

            test-dep-footprint = {
              type = "app";
              meta.description = "Fixture self-test for dep-footprint.sh (5 cases: --markdown header plus one row per TSV line in input order / n/a closure cell / --from-tsv pass-through unchanged / fixture-repo root yields header plus two rows / missing TSV rc 2)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-dep-footprint";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.diffutils
                    pkgs.gnugrep
                    pkgs.go
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-dep-footprint.sh
                  '';
                }
              );
            };

            check-browser-script-size = {
              type = "app";
              meta.description = "Size report (raw, gzip -9, min+gzip) and raw-byte budget for every first-party browser script a Go file embeds; --report prints the table without a verdict";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-browser-script-size";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.esbuild
                    pkgs.gawk
                    pkgs.git
                    pkgs.gnugrep
                    pkgs.gzip
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-browser-script-size.sh "$@"
                  '';
                }
              );
            };

            test-check-browser-script-size = {
              type = "app";
              meta.description = "Fixture self-test for check-browser-script-size.sh (20 cases: within budget/row sizes/over budget/no row/stale row/vendored min.js/not embedded/--report/arguments/non-repo/directory token/comments/_test.go embed/non-numeric ceiling/missing budget/glob token/root-level file)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-browser-script-size";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.esbuild
                    pkgs.gawk
                    pkgs.git
                    pkgs.gnugrep
                    pkgs.gzip
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-browser-script-size.sh
                  '';
                }
              );
            };

            check-debug-files = {
              type = "app";
              meta.description = "Refuse a committed zz_* debug/scratch file (the daemon sweeps the tree continuously, so a scratch that outlives its edit cycle gets committed unseen; one was observed mid-session 2026-11-24)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-debug-files";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-debug-files.sh "$@"
                  '';
                }
              );
            };

            test-check-debug-files = {
              type = "app";
              meta.description = "Fixture self-test for check-debug-files.sh (9 cases: clean/tracked scratch/nested scratch/mid-basename zz passes/untracked passes/--staged remnant/--staged clean/non-repo/unknown arg)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-debug-files";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-debug-files.sh
                  '';
                }
              );
            };

            test-e2e-kill-strays = {
              type = "app";
              meta.description = "Offline fixture self-test for the session-etiquette refusal guard in e2e-kill-strays.sh (f#41: simulated live battery refuses rc=3, --force and env-force override, quiet-box skip-aware)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-e2e-kill-strays";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                    pkgs.procps
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-e2e-kill-strays.sh
                  '';
                }
              );
            };

            check-root-size = {
              type = "app";
              meta.description = "Measure the ROOT PACKAGE (top-level production .go) and ratchet it against scripts/checks/root-size.baseline — the ONE source of the 'N production files / M LOC' number that docs quote (--print for the sentence, --update-baseline for a deliberate bump, --advisory to report only)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-root-size";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-root-size.sh "$@"
                  '';
                }
              );
            };

            test-check-root-size = {
              type = "app";
              meta.description = "Fixture self-test for check-root-size.sh (11 cases: at-baseline/LOC growth/file growth/shrink hint/advisory/missing+malformed baseline/trailing field/--update-baseline/production-only/empty root)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-root-size";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-root-size.sh
                  '';
                }
              );
            };

            check-root-clusters = {
              type = "app";
              meta.description = "Prove scripts/checks/root-clusters.tsv is a PARTITION of the root package (each production file mapped once, no stale rows) and emit the per-cluster table the re-export plan quotes (--emit for markdown)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-root-clusters";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-root-clusters.sh "$@"
                  '';
                }
              );
            };

            test-check-root-clusters = {
              type = "app";
              meta.description = "Fixture self-test for check-root-clusters.sh (11 cases: valid partition/unmapped/stale/duplicate/malformed/totals drift/missing manifest/missing baseline/empty root/--emit/unknown arg)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-root-clusters";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-root-clusters.sh
                  '';
                }
              );
            };

            check-docs-gates-battery = {
              type = "app";
              meta.description = "Run the docs-health five-gate battery (freshness/audit-all/annotate/routing/cadence) as ONE matrix — advisory by default, --strict to block; self-skips with a printed reason when the docs-gates binary is unavailable (nix run fallback included)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-docs-gates-battery";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                    pkgs.nix
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/docs-gates-battery.sh "$@"
                  '';
                }
              );
            };

            test-check-docs-gates-battery = {
              type = "app";
              meta.description = "Fixture self-test for docs-gates-battery.sh (9 stub cases: green matrix/advisory WARNING/--strict exit 1/broken battery exit 2/crash not promotable/honest SKIP/non-executable binary/unknown arg/--json passthrough)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-docs-gates-battery";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-docs-gates-battery.sh
                  '';
                }
              );
            };

            check-module-layers = {
              type = "app";
              meta.description = "Enforce the root module's package layering: internal/hx imports nothing in-module; htmx/eventcatalog import only internal/hx; httperr imports htmx+internal/hx; no subpackage imports the root";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-module-layers";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-module-layers.sh "$@"
                  '';
                }
              );
            };

            test-check-module-layers = {
              type = "app";
              meta.description = "Fixture self-test for check-module-layers.sh (9 cases: clean/root-back-edge/floor-violation/off-row-edge/test-import-edge/missing-layer/no-gomod/allowed-count/cycle)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-module-layers";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-module-layers.sh
                  '';
                }
              );
            };

            check-permission-surface = {
              type = "app";
              meta.description = "Fail on the authorization anti-patterns: ephemeral grants, untyped engine calls, raw engine calls, re-coded denial sentinels, and a raw registration beside an installed dispatch gate";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-permission-surface";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-permission-surface.sh "$@"
                  '';
                }
              );
            };

            check-adminui-surface = {
              type = "app";
              meta.description = "Surface-parity gate for the adminui panel: route table <-> mux, nav hrefs, and templ href/hx/action literals all resolve against the routes.go routeSpec table";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-adminui-surface";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-adminui-surface.sh "$@"
                  '';
                }
              );
            };

            test-check-adminui-surface = {
              type = "app";
              meta.description = "Fixture self-test for check-adminui-surface.sh (clean tree passes; planted mux/nav/templ violations fail)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-adminui-surface";
                  runtimeInputs = [
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-adminui-surface.sh
                  '';
                }
              );
            };

            test-check-permission-surface = {
              type = "app";
              meta.description = "Fixture self-test for check-permission-surface.sh (8 cases: clean/4 planted violations/suppression/test-exempt/definition site/rule-5 violation/rule-5 helper/rule-5 suppression)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-permission-surface";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-permission-surface.sh
                  '';
                }
              );
            };

            check-policy-rows = {
              type = "app";
              meta.description = "Fail on a Casbin policy row whose object matches no declared dispatch (--declarations FILE --policies FILE...)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-policy-rows";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-policy-rows.sh "$@"
                  '';
                }
              );
            };

            test-check-policy-rows = {
              type = "app";
              meta.description = "Fixture self-test for check-policy-rows.sh (8 cases: clean/orphan/star/covering prefix/uncovered prefix/grouping rows/suppression/empty declarations)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-policy-rows";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-policy-rows.sh
                  '';
                }
              );
            };

            check-permission-maturity = {
              type = "app";
              meta.description = "docs/PERMISSIONS.md ratchet: a service's declared authorization level may not drop (--ratchet enforces; default advisory)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-permission-maturity";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-permission-maturity.sh "$@"
                  '';
                }
              );
            };

            test-check-permission-maturity = {
              type = "app";
              meta.description = "Fixture self-test for check-permission-maturity.sh (8 cases: same/raised/dropped/advisory/vanished/unknown/new/update-baseline)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-permission-maturity";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-permission-maturity.sh
                  '';
                }
              );
            };

            archive-status = {
              type = "app";
              meta.description = "One atomic, gated docs/status archive pass: row-gate, git mv, dated SUPERSEDED blockquote, link re-base, manifest row, baseline ratchet-down (dry run by default)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "archive-status";
                  runtimeInputs = [
                    pkgs.bash
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.git
                    pkgs.python3
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/archive-status.sh "$@"
                  '';
                }
              );
            };

            test-archive-status = {
              type = "app";
              meta.description = "Fixture self-test for archive-status.sh + rebase_links.py (22 assertions: dry run, move+annotate+re-base+manifest, inbound-citation re-point, anchor survival, resolved verdict, baseline ratchet-down, 7 refusals)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-archive-status";
                  runtimeInputs = [
                    pkgs.bash
                    pkgs.coreutils
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.git
                    pkgs.python3
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-archive-status.sh
                  '';
                }
              );
            };

            test-status-annotations = {
              type = "app";
              meta.description = "Fixture self-test for check-status-annotations.sh (16 cases: gated/legacy/epoch-boundary/undated/missing-dir)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-status-annotations";
                  runtimeInputs = [
                    pkgs.findutils
                    pkgs.gnugrep
                    pkgs.coreutils
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-status-annotations.sh
                  '';
                }
              );
            };

            test-dep-budgets = {
              type = "app";
              meta.description = "Fixture self-test for check-dep-budgets.sh (pins the comment-line/indirect exclusion in the dep-counting awk; 2026-09-22 regression class)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-dep-budgets";
                  runtimeInputs = [
                    pkgs.gawk
                    pkgs.gnugrep
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-dep-budgets.sh
                  '';
                }
              );
            };

            check-vcs-cache = {
              type = "app";
              meta.description = "GOPRIVATE VCS-cache health: every bare repo under GOMODCACHE/cache/vcs must carry remote.origin.url (the broken-origin class masquerades as code bugs)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-vcs-cache";
                  runtimeInputs = [
                    goPkg
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-vcs-cache.sh
                  '';
                }
              );
            };

            test-vcs-cache = {
              type = "app";
              meta.description = "Fixture self-test for check-vcs-cache.sh (healthy bare repo / origin-less corruption / missing cache dir)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-vcs-cache";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-vcs-cache.sh
                  '';
                }
              );
            };

            check-workspace-build = {
              type = "app";
              meta.description = "Workspace-mode go build ./... in every go.work member — the complement to the hermetic per-module gates; catches go.work use/replace mangling (the 373209a7 ambiguous-import class) that GOWORK=off gates are blind to";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-workspace-build";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                    pkgs.gawk
                  ];
                  text = ''
                    export GOTOOLCHAIN=local
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-workspace-build.sh
                  '';
                }
              );
            };

            test-workspace-build = {
              type = "app";
              meta.description = "Fixture self-test for check-workspace-build.sh (healthy workspace / dropped-use mangling / missing go.work)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-workspace-build";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-workspace-build.sh
                  '';
                }
              );
            };

            erraudit-inventory = {
              type = "app";
              meta.description = "Per-module erraudit critical-findings inventory across the whole go.work workspace (report mode; --gate fails on TOTAL>0); prints its candidate count and fails on a zero-module decomposition";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "erraudit-inventory";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/erraudit-inventory.sh "$@"
                  '';
                }
              );
            };

            test-erraudit-inventory = {
              type = "app";
              meta.description = "Offline fixture self-test for erraudit-inventory.sh (stubbed binary: counting, gate mode, zero-candidate guard, missing-binary guard, erraudit-failure guard)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-erraudit-inventory";
                  runtimeInputs = [
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-erraudit-inventory.sh
                  '';
                }
              );
            };

            check-css-bundles = {
              type = "app";
              meta.description = "Sanity gate for the committed Tailwind bundles: minified 1-line form, banner header, byte floor, canary utilities (catches the hook-rewrite and empty-scan corruption classes)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-css-bundles";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-css-bundles.sh
                  '';
                }
              );
            };

            test-css-bundles = {
              type = "app";
              meta.description = "Fixture self-test for check-css-bundles.sh (pristine / missing / pretty rewrite / near-empty truncation / canary-stripped / empty)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-css-bundles";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.python3
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-css-bundles.sh
                  '';
                }
              );
            };

            check-css-bundle-classes = {
              type = "app";
              meta.description = "Exact-class-set drift gate: sorted class tokens of the committed Tailwind bundles must equal a fresh canonical build (mechanizes the formatting-only proof family bumps need)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-css-bundle-classes";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.git
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-css-bundle-classes.sh
                  '';
                }
              );
            };

            test-css-bundle-classes = {
              type = "app";
              meta.description = "Fixture self-test for check-css-bundle-classes.sh (identical / missing class / extra class / missing fixture / formatting-only)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-css-bundle-classes";
                  runtimeInputs = [
                    pkgs.coreutils
                    pkgs.gnugrep
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-css-bundle-classes.sh
                  '';
                }
              );
            };

            preflight-tree-check = {
              type = "app";
              meta.description = "Abort-on-surprise gate before tree-mutating batch steps in the shared tree (dirty tree / fresh non-daemon commit / commit-velocity burst)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "preflight-tree-check";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnused
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/preflight-tree-check.sh
                  '';
                }
              );
            };

            wait-tree-quiet = {
              type = "app";
              meta.description = "Block until the shared tree is quiet: clean tree + stable HEAD for a full window (quiescence gate before push retries / release trains)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "wait-tree-quiet";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/wait-tree-quiet.sh "$@"
                  '';
                }
              );
            };

            train-preflight = {
              type = "app";
              meta.description = "ONE command before a train: tree quiescence + surprise check + lint + hermetic test battery + strict release-train gate, with candidate-count guards (a zero-iteration stage is a false green)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "train-preflight";
                  # pkgs.nix: the lint/test stages invoke `nix run .#lint` /
                  # `.#test` from inside the app; without nix on PATH they fail
                  # with a confusing command-not-found after the slow stages.
                  runtimeInputs = [
                    pkgs.nix
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/train-preflight.sh "$@"
                  '';
                }
              );
            };

            test-train-preflight = {
              type = "app";
              meta.description = "Fixture self-test for train-preflight.sh (offline stubs: all-green / stage failure / guard misses / keep-going aggregate / outside-repo / e2e skip + CI self-skip)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-train-preflight";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-train-preflight.sh
                  '';
                }
              );
            };

            push-and-watch = {
              type = "app";
              meta.description = "Push, then watch THIS push's ci.yml run to terminal state (workflow-filtered — the newest unfiltered run is the Dependabot graph update); refreshes the release-train tag cache first, prints failed jobs + triage hint on red";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "push-and-watch";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.gh
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/push-and-watch.sh "$@"
                  '';
                }
              );
            };

            test-push-and-watch = {
              type = "app";
              meta.description = "Fixture self-test for push-and-watch.sh (offline stubs: green watch / red triage / run-not-found / push failure / refresh-before-push)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-push-and-watch";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-push-and-watch.sh
                  '';
                }
              );
            };

            verify-remote-tags = {
              type = "app";
              meta.description = "Paranoia tag audit: local tags must peel (^{}) on the remote to the SAME commit (tag-object vs peeled-commit false-alarm class, 2026-10-13); fails on mismatch/missing/zero candidates";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "verify-remote-tags";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/verify-remote-tags.sh "$@"
                  '';
                }
              );
            };

            test-verify-remote-tags = {
              type = "app";
              meta.description = "Fixture self-test for verify-remote-tags.sh (offline bare-clone remote: usage / annotated+lightweight OK / zero candidates / missing / moved mismatch)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-verify-remote-tags";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-verify-remote-tags.sh
                  '';
                }
              );
            };

            check-train-consumers-hermetic = {
              type = "app";
              meta.description = "Pre-publish hermetic consumer catch (gotcha-30 mechanized): GOWORK=off build+vet+test for every module with go.mod/go.sum changes vs origin/master — run BEFORE verify-tag --push";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-train-consumers-hermetic";
                  # goPkg: the hermetic pipeline shells out to `go`; without the
                  # 1.27.1 toolchain the ambient go cannot load the workspace floor.
                  runtimeInputs = [ goPkg ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-train-consumers-hermetic.sh "$@"
                  '';
                }
              );
            };

            test-check-train-consumers-hermetic = {
              type = "app";
              meta.description = "Fixture self-test for check-train-consumers-hermetic.sh (offline stubs: zero-count pass / green module / red module blocks / base SKIP / testdata exclusion)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-train-consumers-hermetic";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-train-consumers-hermetic.sh
                  '';
                }
              );
            };

            test-status-table-equivalence = {
              type = "app";
              meta.description = "Adversarial equivalence meta-test: the PARTIAL-row gate and the normalizer must agree exactly (shared scripts/lib/status_table.py; 7 fixtures incl. the 2026-10-08 malformed-separator split brain)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-status-table-equivalence";
                  runtimeInputs = [
                    pkgs.python3
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-status-table-equivalence.sh
                  '';
                }
              );
            };

            train-lag-report = {
              type = "app";
              meta.description = "Early-warning train-lag report: runs the strict release-train gate and surfaces the lag table + fix recipe advisory-style (never red on lag; broken gates stay loud). Nightly workflow + manual";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "train-lag-report";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/train-lag-report.sh "$@"
                  '';
                }
              );
            };

            test-train-lag-report = {
              type = "app";
              meta.description = "Fixture self-test for train-lag-report.sh (offline stubs: aligned / lag advisory / strict propagation / broken-gate propagation / tally guard)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-train-lag-report";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-train-lag-report.sh
                  '';
                }
              );
            };

            check-release-train = {
              type = "app";
              meta.description = "Verify every internal require resolves to a PUBLISHED tag; list train-lag for the next family train (forwards flags: --json, --strict-lag N, --no-cache, --refresh-cache)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-release-train";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gawk
                    pkgs.findutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-release-train.sh "$@"
                  '';
                }
              );
            };

            check-upstream-treadmill = {
              type = "app";
              meta.description = "How far behind is every larsartmann UPSTREAM dependency (go-cqrs-lite, httputil, templ-components, ...): per (repo, tag-prefix) lag table, advisory by default, --strict-lag N to gate; unknown prefixes and non-exempt pseudo pins are structural errors (the A5/sqliteengine silent-failure class); shares the release-train tag cache";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-upstream-treadmill";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gawk
                    pkgs.findutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-upstream-treadmill.sh "$@"
                  '';
                }
              );
            };

            test-check-upstream-treadmill = {
              type = "app";
              meta.description = "Fixture self-test for check-upstream-treadmill.sh (offline: seeded tag cache + recording fetch stub — aligned/lag/strict/unknown-prefix/sqliteengine-trap/loud-fetch-failure/pseudo-exempt/self-skip/disagree/warm-cache/nested-prefix)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-upstream-treadmill";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-upstream-treadmill.sh
                  '';
                }
              );
            };

            wave-tag = {
              type = "app";
              meta.description = "The release tag rhythm as one command: verify-tag guards → push → tag+push (poisoned-tag protocol) → release-train --refresh-cache --strict-lag 0 → bump-dep consumer sweep (--commit --lint) → carrier re-tag report/cascade. Dry-run by default; --execute runs it; any red leg refuses";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "wave-tag";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/tools/wave-tag.sh "$@"
                  '';
                }
              );
            };

            test-wave-tag = {
              type = "app";
              meta.description = "Fixture self-test for wave-tag.sh (offline recording stubs: dry-run touches nothing, guard/push/train/sweep refusals stop the rhythm, strict leg order, module-path $ anchor, carrier next-patch report, usage errors)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-wave-tag";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                    pkgs.gnugrep
                    pkgs.gawk
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-wave-tag.sh
                  '';
                }
              );
            };

            check-go-toolchain = {
              type = "app";
              meta.description = "Fail when go.work's go directive is newer than the flake's nixpkgs Go toolchain";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-go-toolchain";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-go-toolchain.sh
                  '';
                }
              );
            };

            check-codegen = {
              type = "app";
              meta.description = "Verify adminui + loginpage + dashboardui _templ.go files match .templ sources (no codegen drift; module-dir generation is canonical, pinned to CI's templ v0.3.1100 via templGen)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-codegen";
                  runtimeInputs = [
                    goPkg
                    templGen
                  ];
                  text = ''
                    for mod in adminui loginpage dashboardui; do
                      echo "==> $mod"
                      (cd "$mod" && templ generate && gofmt -w ./*_templ.go)
                      if ! git diff --exit-code -- "$mod"/*_templ.go; then
                        echo ""
                        echo "FAIL: Generated _templ.go files in $mod differ from committed versions."
                        echo "Run 'nix run .#gen' (module-dir generation with bare FileName: is canonical) and commit the result."
                        exit 1
                      fi
                    done
                    for mod in adminui loginpage dashboardui; do
                      (cd "$mod" && templ fmt ./*.templ)
                      if ! git diff --exit-code -- "$mod"/*.templ; then
                        echo ""
                        echo "FAIL: templ fmt changes $mod's committed .templ sources — the codegen chain must start from canonical .templ bytes or every regeneration disagrees."
                        echo "Run 'templ fmt' on $mod and commit the reformatted sources, then regenerate."
                        git restore "$mod"/*.templ 2>/dev/null || true
                        exit 1
                      fi
                    done
                    echo "Codegen drift check PASSED (generate + formatter chain)"
                  '';
                }
              );
            };

            check-templates = {
              type = "app";
              meta.description = "Verify //go:build ignore SQL setup template files compile (sqlite/postgres/mysql)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-templates";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    bash scripts/checks/check-templates.sh
                  '';
                }
              );
            };

            coverage-gate = goApp {
              name = "coverage-gate";
              description = "Run tests and fail if coverage drops below thresholds (single-sourced in scripts/checks/coverage-thresholds.tsv; fail-loud on failed test runs)";
              text = ''
                fail=0
                while IFS=$'\t' read -r mod _; do
                  case "$mod" in ""|'#'*) continue ;; esac
                  profile=$(mktemp /tmp/cov.XXXXXX)
                  if [ -f "$mod/go.mod" ]; then
                    # Module row: hermetic per-module test run.
                    if ! (cd "$mod" && go test ./... -count=1 -coverprofile="$profile" >/dev/null 2>&1); then
                      echo "FAIL: [$mod] test run failed — coverage not measured; reproduce: (cd $mod && go test ./... -count=1)"
                      rm -f "$profile"
                      fail=1
                      continue
                    fi
                  else
                    # Package row (no go.mod): measure the package from its parent module.
                    parent=$(dirname "$mod")
                    pkg=$(basename "$mod")
                    if ! (cd "$parent" && go test "./$pkg/..." -count=1 -coverprofile="$profile" >/dev/null 2>&1); then
                      echo "FAIL: [$mod] test run failed — coverage not measured; reproduce: (cd $parent && go test ./$pkg/... -count=1)"
                      rm -f "$profile"
                      fail=1
                      continue
                    fi
                  fi
                  if ! bash scripts/checks/check-coverage-threshold.sh "$mod" "$profile"; then
                    fail=1
                  fi
                  rm -f "$profile"
                done < scripts/checks/coverage-thresholds.tsv
                if [ "$fail" -eq 1 ]; then
                  echo "Coverage gate FAILED"
                  exit 1
                fi
                echo "Coverage gate PASSED"
              '';
            };

            release-checklist = {
              type = "app";
              meta.description = "Pre-release verification: CHANGELOG, versions, builds, git status";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "release-checklist";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    bash scripts/tools/release-checklist.sh
                  '';
                }
              );
            };

            e2e = {
              type = "app";
              meta.description = "Run Playwright E2E tests (offline sync) against the local Go test server";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "e2e";
                  runtimeInputs = [
                    goPkg
                    pkgs.nodejs
                    pkgs.curl
                  ]
                  ++ pkgs.lib.optional (pkgs ? chromium) pkgs.chromium;
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    # Playwright must download browsers to a WRITABLE path. The
                    # ambient value may point at a dead mount (e.g. the /mnt/buildcache
                    # sda1 on the 2026-08 machine) — fall back to /tmp when the
                    # configured path cannot be created.
                    if ! mkdir -p "''${PLAYWRIGHT_BROWSERS_PATH:-/tmp/pw-browsers}" 2>/dev/null; then
                      export PLAYWRIGHT_BROWSERS_PATH=/tmp/pw-browsers
                      mkdir -p "$PLAYWRIGHT_BROWSERS_PATH"
                    fi
                    # On NixOS, Playwright's downloaded Chromium cannot run (no FHS linker).
                    # Use the Nix-packaged Chromium via E2E_BROWSER_PATH.
                    if [ -z "''${E2E_BROWSER_PATH:-}" ] && command -v chromium >/dev/null 2>&1; then
                      E2E_BROWSER_PATH="$(command -v chromium)"
                      export E2E_BROWSER_PATH
                    fi
                    cd "''${BUILD_ROOT:-$(pwd)}"
                    echo "==> Building E2E test server"
                    (cd e2e/server && go build -o /tmp/cqrs-htmx-e2e-server .)

                    echo "==> Starting E2E test server"
                    /tmp/cqrs-htmx-e2e-server &
                    SERVER_PID=$!

                    cleanup() {
                      kill "$SERVER_PID" 2>/dev/null || true
                      wait "$SERVER_PID" 2>/dev/null || true
                    }
                    trap cleanup EXIT

                    sleep 1

                    if ! curl -sf http://localhost:18923/ >/dev/null 2>&1; then
                      echo "FAIL: E2E server did not start on :18923"
                      exit 1
                    fi

                    echo "==> Running Playwright tests"
                    cd e2e

                    if command -v bun >/dev/null 2>&1; then
                      bun install --frozen-lockfile 2>/dev/null || bun install
                      # Auto-provision the browser when no Nix/system Chromium
                      # was found (no-op fast path when already installed).
                      # ffmpeg ALWAYS: video contexts (retain-on-failure) need
                      # the downloaded binary even when the browser itself
                      # comes from Nix via E2E_BROWSER_PATH (2026-10-09: the
                      # Nix-Chromium machine class failed all 61 specs because
                      # ffmpeg was skipped alongside the browser).
                      # Install via the LOCAL playwright CLI (node_modules/.bin):
                      # bun x downloads a STANDALONE playwright whose browser
                      # builds can skew against the local @playwright/test.
                      if [ -z "''${E2E_BROWSER_PATH:-}" ]; then
                        ./node_modules/.bin/playwright install chromium ffmpeg
                      else
                        ./node_modules/.bin/playwright install ffmpeg
                      fi
                      bun run test
                    elif command -v pnpm >/dev/null 2>&1; then
                      # LOCAL runner only: `pnpm dlx playwright test` fails with
                      # "Playwright Test did not expect test() to be called here"
                      # (dlx'd standalone runner skews against the local
                      # @playwright/test; hit live 2026-10-13).
                      pnpm install
                      if [ -z "''${E2E_BROWSER_PATH:-}" ]; then
                        pnpm exec playwright install chromium ffmpeg
                      else
                        pnpm exec playwright install ffmpeg
                      fi
                      pnpm exec playwright test
                    else
                      echo "FAIL: Neither bun nor pnpm found. Install Node.js or Bun to run E2E tests."
                      exit 1
                    fi
                  '';
                }
              );
            };

            e2e-firefox =
              # The Playwright-managed browser builds expect FHS system
              # libraries that NixOS does not provide globally — symlink a
              # forest of nixpkgs libs into one directory the wrapper exports
              # per engine (E2E_FIREFOX_LIBS / E2E_BROWSER_LIBS). One shared
              # forest: chromium additionally needs nss/nspr (hit live
              # 2026-11-08: chromium died on libnspr4.so without them);
              # firefox tolerates the extra entries.
              {
                type = "app";
                meta.description = "Run the Playwright battery on BOTH engines: the cached Playwright chromium + firefox builds (with the nixpkgs lib forest)";
                program = pkgs.lib.getExe (
                  pkgs.writeShellApplication {
                    name = "e2e-firefox";
                    runtimeInputs = [
                      goPkg
                      pkgs.nodejs
                      pkgs.findutils
                    ]
                    ++ pkgs.lib.optional (pkgs ? chromium) pkgs.chromium;
                    text = ''
                      export GOEXPERIMENT=jsonv2

                      # Chromium side: prefer the Playwright-managed build —
                      # it is protocol-matched to the driver by construction.
                      # A system chromium can skew OLDER and fail every
                      # newContext (hit live 2026-11-18: nix chromium 157 vs
                      # the driver's expected 159 — Browser.setDownloadOptions
                      # unknown, every test died on browser launch, zero
                      # assertion failures). The managed build gets the
                      # nixpkgs lib forest via E2E_BROWSER_LIBS, scoped to
                      # chromium launches in the playwright config.
                      CH_HOME="''${PLAYWRIGHT_BROWSERS_PATH:-/mnt/buildcache/playwright}"
                      CHROME_BIN="$(find "$CH_HOME" "$HOME/.cache/ms-playwright" -maxdepth 4 -path '*/chromium-*/chrome-linux*/chrome' -type f 2>/dev/null | sort -V | tail -1 || true)"
                      if [ -n "$CHROME_BIN" ]; then
                        E2E_BROWSER_PATH="$CHROME_BIN"
                        export E2E_BROWSER_PATH
                        export E2E_BROWSER_LIBS="${playwrightBrowserLibs}/lib"
                        echo "==> chromium: $CHROME_BIN (playwright-managed + nix lib forest)"
                      elif [ -z "''${E2E_BROWSER_PATH:-}" ] && command -v chromium >/dev/null 2>&1; then
                        echo "WARN: no Playwright-managed chromium found (looked in $CH_HOME and ~/.cache/ms-playwright);" >&2
                        echo "      falling back to the system chromium — version skew vs the driver may fail every newContext" >&2
                        echo "      provision the managed build with: (cd e2e && ./node_modules/.bin/playwright install chromium)" >&2
                        E2E_BROWSER_PATH="$(command -v chromium)"
                        export E2E_BROWSER_PATH
                      fi

                      # Locate the cached Playwright firefox build (newest first).
                      FF_HOME="''${PLAYWRIGHT_BROWSERS_PATH:-/mnt/buildcache/playwright}"
                      FF_BIN="$(find "$FF_HOME" "$HOME/.cache/ms-playwright" -maxdepth 4 -path '*/firefox/firefox' -type f 2>/dev/null | sort -V | tail -1 || true)"
                      if [ -z "$FF_BIN" ]; then
                        echo "FAIL: no Playwright firefox build found (looked in $FF_HOME and ~/.cache/ms-playwright)" >&2
                        echo "      provision one with: ./node_modules/.bin/playwright install firefox" >&2
                        exit 1
                      fi
                      echo "==> firefox: $FF_BIN"

                      # Resolve the repo root BEFORE any cd: the caller's CWD
                      # is arbitrary (repo root, e2e/, elsewhere).
                      REPO_ROOT="''${BUILD_ROOT:-$(pwd)}"

                      # The prebuilt firefox resolves its FHS libs through this
                      # forest; the playwright config (E2E_FIREFOX_LIBS) prepends
                      # it to LD_LIBRARY_PATH before any browser child spawns.
                      export E2E_FIREFOX_PATH="$FF_BIN"
                      export E2E_FIREFOX_LIBS="${playwrightBrowserLibs}/lib"

                      # The stale-server ritual as one command: never test
                      # yesterday's binary through reuseExistingServer.
                      if [ -x "$REPO_ROOT/scripts/tools/e2e-kill-strays.sh" ]; then
                        "$REPO_ROOT/scripts/tools/e2e-kill-strays.sh" || exit 1
                      fi

                      cd "$REPO_ROOT/e2e"

                      # Revision-drift warning: the runner's playwright-core
                      # pins an exact firefox revision; a cached build from
                      # another revision usually still launches, but engine
                      # differences (protocol, name computation) make silent
                      # skew a trap — say it loudly instead. Advisory ONLY:
                      # a missing browsers.json (or a grep miss) must warn,
                      # never kill the run (set -e aborts on a failing
                      # command substitution otherwise — the 2026-11-08
                      # silent-death bug where repo-root invocation died
                      # before playwright started).
                      WANT_REV="$(grep -A3 '"name": "firefox"' node_modules/playwright-core/browsers.json \
                        | grep -o '"revision": "[0-9]*"' | grep -o '[0-9]*' | head -1 || true)"
                      HAVE_REV="$(echo "$FF_BIN" | sed -n 's/.*firefox-\([0-9]*\)\/.*/\1/p' || true)"
                      if [ -n "$WANT_REV" ] && [ -n "$HAVE_REV" ] && [ "$WANT_REV" != "$HAVE_REV" ]; then
                        echo "WARN: firefox revision drift: runner wants $WANT_REV, using cached $HAVE_REV" >&2
                        echo "      (re-provision: PLAYWRIGHT_BROWSERS_PATH=$FF_HOME ./node_modules/.bin/playwright install firefox)" >&2
                      fi
                      if command -v bun >/dev/null 2>&1; then
                        bun install --frozen-lockfile 2>/dev/null || bun install

                        # Chromium revision-drift check (mirrors the firefox
                        # block above): a same-number/different-build cache
                        # survives the driver's install skip and fails every
                        # newContext with a protocol scheme error — the
                        # 2026-11-18 gotcha-66 class. Advisory: warn + name
                        # the re-provision, never kill.
                        CH_WANT_REV="$(grep -A3 '"name": "chromium"' node_modules/playwright-core/browsers.json 2>/dev/null \
                          | grep -o '"revision": "[0-9]*"' | grep -o '[0-9]*' | head -1 || true)"
                        CH_HAVE_REV="$(echo "$CHROME_BIN" | sed -n 's/.*chromium-\([0-9]*\)\/.*/\1/p' || true)"
                        if [ -n "$CH_WANT_REV" ] && [ -n "$CH_HAVE_REV" ] && [ "$CH_WANT_REV" != "$CH_HAVE_REV" ]; then
                          echo "WARN: chromium revision drift: runner wants $CH_WANT_REV, using cached $CH_HAVE_REV" >&2
                          echo "      (re-provision: PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS=1 PLAYWRIGHT_BROWSERS_PATH=$CH_HOME ./node_modules/.bin/playwright install chromium)" >&2
                        fi

                        ./node_modules/.bin/playwright test "$@"
                      else
                        echo "FAIL: bun not found (the battery runner)." >&2
                        exit 1
                      fi
                    '';
                  }
                );
              };

            render-receipt =
              # §f48 codified (2026-11-21): the hand-proven render recipe as
              # one command — an HTML report renders to a fullPage receipt PNG
              # through the Playwright-managed chromium (protocol-matched,
              # nix lib forest via E2E_BROWSER_LIBS; a system chromium skews
              # OLDER than the driver and fails every launch, gotcha 66).
              # Exit 3 + the quantize recipe when the PNG exceeds the 1 MiB
              # binary-guard limit (hit live 2026-11-21: a 1.6 MB render PNG
              # reddened the checks job's binary guard).
              {
                type = "app";
                meta.description = "Render an HTML report to a fullPage receipt PNG (Playwright-managed chromium + nix lib forest; binary-guard aware)";
                program = pkgs.lib.getExe (
                  pkgs.writeShellApplication {
                    name = "render-receipt";
                    runtimeInputs = [
                      pkgs.nodejs
                      pkgs.findutils
                      pkgs.coreutils
                    ];
                    text = ''
                      INPUT="''${1:?usage: nix run .#render-receipt -- <input.html> <output.png> [width]}"
                      OUTPUT="''${2:?usage: nix run .#render-receipt -- <input.html> <output.png> [width]}"
                      WIDTH="''${3:-1440}"

                      # Absolute BEFORE the cd into e2e/ — the renderer resolves
                      # its arguments against its own CWD.
                      INPUT="$(realpath "$INPUT")"
                      OUTPUT="$(realpath "$OUTPUT")"

                      REPO_ROOT="''${BUILD_ROOT:-$(pwd)}"
                      if [ ! -f "$REPO_ROOT/e2e/render-receipt.mjs" ]; then
                        echo "FAIL: $REPO_ROOT/e2e/render-receipt.mjs not found (run from the repo root, or set BUILD_ROOT)" >&2
                        exit 1
                      fi

                      CH_HOME="''${PLAYWRIGHT_BROWSERS_PATH:-/mnt/buildcache/playwright}"
                      CHROME_BIN="$(find "$CH_HOME" "$HOME/.cache/ms-playwright" -maxdepth 4 -path '*/chromium-*/chrome-linux*/chrome' -type f 2>/dev/null | sort -V | tail -1 || true)"
                      if [ -z "$CHROME_BIN" ]; then
                        echo "FAIL: no Playwright-managed chromium found (looked in $CH_HOME and ~/.cache/ms-playwright)" >&2
                        echo "      provision it with: (cd e2e && PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS=1 PLAYWRIGHT_BROWSERS_PATH=$CH_HOME ./node_modules/.bin/playwright install chromium)" >&2
                        exit 1
                      fi
                      echo "==> chromium: $CHROME_BIN"

                      cd "$REPO_ROOT/e2e"
                      E2E_BROWSER_PATH="$CHROME_BIN" \
                        E2E_BROWSER_LIBS="${playwrightBrowserLibs}/lib" \
                        node render-receipt.mjs "$INPUT" "$OUTPUT" "$WIDTH"
                    '';
                  }
                );
              };

            check-require-tags = {
              type = "app";
              meta.description = "Detect zero pseudo-versions + verify every internal require resolves to a PUBLISHED tag (strict locally, advisory under CI)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-require-tags";
                  runtimeInputs = [
                    pkgs.ripgrep
                    pkgs.git
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-require-tags.sh
                  '';
                }
              );
            };

            e2e-fast-slice = {
              type = "app";
              meta.description = "The ~3-minute chromium e2e slice REQUIRED for render-touching family bumps: loginpage-golden + admin-behavior + setup-bundle console guards (the 2026-11-21 process fix; extra args forward to playwright)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "e2e-fast-slice";
                  runtimeInputs = [
                    goPkg
                    pkgs.nodejs
                    pkgs.bash
                  ];
                  text = ''
                    REPO_ROOT="''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    exec bash "$REPO_ROOT/scripts/tools/e2e-fast-slice.sh" "$@"
                  '';
                }
              );
            };

            check-phantom-version = {
              type = "app";
              meta.description = "DEPRECATED name for check-require-tags (the gate enforces tag existence now, not just pseudo-versions)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-phantom-version";
                  runtimeInputs = [ pkgs.git ];
                  text = ''
                    echo "check-phantom-version is deprecated; run .#check-require-tags (the gate enforces tag existence now, not just pseudo-versions)" >&2
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-require-tags.sh
                  '';
                }
              );
            };

            check-cqrs-lint = {
              type = "app";
              meta.description = "Run cqrs-lint --strict --fail-on-stale-suppressions on all workspace modules (gate logic in scripts/checks/check-cqrs-lint.sh; local-only — CI has no cqrs-lint until the Go-installable distribution)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-cqrs-lint";
                  # goPkg: cqrs-lint shells out to `go list` for package loading —
                  # without the 1.27.1 toolchain in PATH it resolves the ambient
                  # go 1.26.7 (GOTOOLCHAIN=local), which cannot load modules
                  # requiring go >= 1.27.1, and EVERY module fails with load errors.
                  runtimeInputs = [ goPkg ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/checks/check-cqrs-lint.sh
                  '';
                }
              );
            };

            test-check-cqrs-lint = {
              type = "app";
              meta.description = "Fixture self-test for check-cqrs-lint.sh (offline: clean passes / syntax-broken fails under strict / mixed sweep / candidate count / flag wiring pin)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-cqrs-lint";
                  runtimeInputs = [
                    goPkg
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-cqrs-lint.sh
                  '';
                }
              );
            };

            check-branching-flow = {
              type = "app";
              meta.description = "branching-flow (go-design-smells) ratchet gate: fail only on NEW findings vs the committed SARIF baseline (docs/analysis/). Local-only — CI runners have no branching-flow binary (self-skips there; the fixture self-test is the CI coverage)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "check-branching-flow";
                  # goPkg: the experimental panic linter shells out to `go` for
                  # package loading — the ambient go (GOTOOLCHAIN=local by
                  # default here) cannot load the 1.27.1 workspace otherwise
                  # and every run dies rc=69 (same trap class as cqrs-lint).
                  runtimeInputs = [ goPkg ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    export GOTOOLCHAIN=local
                    export GOEXPERIMENT=jsonv2
                    bash scripts/checks/check-branching-flow.sh "$@"
                  '';
                }
              );
            };

            test-check-branching-flow = {
              type = "app";
              meta.description = "Fixture self-test for check-branching-flow.sh (offline: missing-binary guard local-fail/CI-skip, missing + uncommitted + untracked baseline guards, rc pass-through 0/1/69, --baseline/--exit-code flag wiring pin)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "test-check-branching-flow";
                  runtimeInputs = [
                    pkgs.git
                    pkgs.coreutils
                  ];
                  text = ''
                    cd "''${BUILD_ROOT:-$(git rev-parse --show-toplevel)}"
                    bash scripts/selftests/test-check-branching-flow.sh
                  '';
                }
              );
            };
          };
        };
    };
}

<p align="center">
  <picture>
    <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-phone-dark.svg">
    <source media="(max-width: 600px)" srcset="docs/assets/banner-hero-phone-light.svg">
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-dark.svg">
    <img src="docs/assets/banner-hero-light.svg" alt="semgrep-rules: One Semgrep gate for every repository. Shared security rules, pinned by tag, checked so nothing gets worse." width="100%">
  </picture>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
  <a href="https://semgrep.dev"><img src="https://img.shields.io/badge/semgrep-1.183-2E3192" alt="Semgrep 1.183"></a>
</p>

<p align="center">
  <b><a href="#quick-start">Quick start</a></b> &nbsp;·&nbsp;
  <b><a href="#usage">Rules</a></b> &nbsp;·&nbsp;
  <a href="#how-it-works">How it works</a> &nbsp;·&nbsp;
  <a href="#configuration">Packs</a> &nbsp;·&nbsp;
  <a href="#development-and-tests">Development</a>
</p>

Shared Semgrep rules for Versatile repositories, published as one rules file per tag, plus the one command a repository runs to gate on "no new findings".

<a id="what-it-is"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-what-it-is-dark.svg">
  <img src="docs/assets/section-what-it-is-light.svg" alt="What it is" width="100%">
</picture>

semgrep-rules is a single file, [`rules/versatile.yml`](rules/versatile.yml), that a repository loads straight from a tag on GitHub next to the public Semgrep registry packs for its languages. Nothing is copied into the repository, so every repository runs the same rules and a new tag is one line to adopt.

| It does | It does not |
| --- | --- |
| Catch the security mistakes the registry packs miss or word too broadly for us | Replace the registry packs: they run beside it |
| Run without a Semgrep account, login or token | Upload code or send metrics: every command passes `--metrics=off` |
| Gate a branch on the findings it adds, using the merge base as the baseline | Fail a repository for debt it already had |

<a id="how-it-works"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-how-it-works-dark.svg">
  <img src="docs/assets/section-how-it-works-light.svg" alt="How it works" width="100%">
</picture>

<p align="center">
  <picture>
    <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/assets/diagram-system-phone-dark.svg">
    <source media="(max-width: 600px)" srcset="docs/assets/diagram-system-phone-light.svg">
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/diagram-system-dark.svg">
    <img src="docs/assets/diagram-system-light.svg" alt="How the gate works. Your repository&#x27;s check command, also run by its pre-push hook, calls semgrep scan. The scan loads the registry packs for your languages and rules/versatile.yml from a tag on GitHub. The merge base with origin/main is the baseline: findings that were already there are left alone, and a new WARNING or ERROR fails the check." width="100%">
  </picture>
</p>

1. Your check command, also run by the pre-push hook, calls `semgrep scan`.
2. The scan loads the registry packs for the repository's languages and `rules/versatile.yml` at a pinned tag.
3. `--baseline-commit`, set to the merge base with `origin/main`, leaves old findings alone.
4. `--error` turns any new `WARNING` or `ERROR` finding into a failed check.

The baseline is the merge base, not a recorded file. A recorded file keyed on rule and line breaks every time a registry pack adds a rule, because the packs are not versioned; the merge base only ever compares the branch with its own starting point, so a pack update never fails a branch that did not touch the code.

<a id="quick-start"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-quick-start-dark.svg">
  <img src="docs/assets/section-quick-start-light.svg" alt="Quick start" width="100%">
</picture>

Install Semgrep once, without root:

```sh
pipx install semgrep        # or: uv tool install semgrep, or: python3 -m pip install --user semgrep
semgrep --version
```

Add a task to the repository's `mise.toml` and call it from the `check` task. A Go repository:

```toml
[tasks.semgrep]
description = "Semgrep on the new findings since the merge base"
run = """
semgrep scan --metrics=off --disable-version-check --error --severity WARNING --severity ERROR \
  --config p/default --config p/secrets --config p/golang \
  --config https://raw.githubusercontent.com/versatile-sh/semgrep-rules/v0.3.0/rules/versatile.yml \
  --baseline-commit "$(git merge-base HEAD origin/main)"
"""
```

A TypeScript repository adds the same command as a `semgrep` script in `package.json` and calls it from its `check` script. The pre-push hook runs the check, and so the scan. Run it on committed work: Semgrep compares commits, so an uncommitted edit is checked once it is committed.

To see the whole debt, run the same command without `--baseline-commit`.

<a id="usage"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-usage-dark.svg">
  <img src="docs/assets/section-usage-light.svg" alt="The rules" width="100%">
</picture>

| Rule | Languages | Reports | Fix |
| --- | --- | --- | --- |
| `hardcoded-credential-go`, `-js` | Go, TypeScript, JavaScript | A string of 16 or more key-like characters, letters and digits mixed, assigned to a name that says secret, token, password, API key, private key or credential | Read the value from configuration at runtime |
| `unsanitized-dangerously-set-inner-html-js` | TypeScript, JavaScript | `dangerouslySetInnerHTML` with a value no sanitizer call wraps | Wrap it in `DOMPurify.sanitize(...)` (or `sanitize`, `sanitizeHtml`) at the call, or render text |
| `shell-string-exec-go`, `-js`, `-py`, `-rs` | Go, TypeScript, JavaScript, Python, Rust | A shell (`sh -c`, `exec`, `shell: true`, `shell=True`) running a string built at runtime | Run the program directly with an argument list |
| `logged-request-secrets-go`, `-js` | Go, TypeScript, JavaScript | A logger call that receives a request's whole headers, one header value, or the body | Log the fields you need |
| `view-transition-without-flush-sync-js` | TypeScript, JavaScript | In a module that imports `react` or `react-dom`, `startViewTransition` with an inline callback that neither calls `flushSync` nor waits on a promise, so React commits after the new snapshot and the page jumps at the end | Prefer a CSS-only swap (`data-theme` on the root, CSS variables, no React state); if React state must change, `startViewTransition(() => flushSync(() => setTheme(next)))` |
| `error-classified-by-text-go` | Go | `strings.Contains`, `HasPrefix`, `HasSuffix`, `EqualFold` or `Index` on `err.Error()`, an `err.Error() ==` comparison or a `switch err.Error()`, outside `*_test.go` | Classify with `errors.Is` or `errors.As` against a sentinel or typed error, or check a typed code |
| `error-message-from-cause-go` | Go | A new error built from `err.Error()`: `errors.New`, `fmt.Errorf` without `%w`, `status.Error`, a `New...Error` constructor, or an error struct's `Message`/`Detail` field | Give the new error a stable message and keep the cause wrapped with `%w` or an `Unwrap` method |
| `gorm-limit-without-order-go` | Go | A GORM `Take`, or a `Find`/`Scan`/`Pluck`/`Rows` chain with `Limit` or `Offset`, that has no `Order`; a SQL literal with `SELECT ... LIMIT` and no `ORDER BY`. `First` and `Last` order by primary key and are not reported | Order by a unique key in the same query: `.Order("id")`, `ORDER BY id` |
| `json-roundtrip-through-map-go` | Go | JSON decoded into a `map[string]any` (or `map[string]interface{}`) and encoded again with `json.Marshal` in the same function, which turns numbers into `float64` and reorders keys | Keep the bytes in a `json.RawMessage`, or decode into a typed struct |
| `ceil-of-scaled-float-go` | Go | `math.Ceil`, `Floor`, `Round`, `RoundToEven` or `Trunc` of a float multiplied by a power of ten, the float way to round money | Keep amounts as `int64` minor units and format them only at the edge |
| `test-skip-on-env-go` | Go | In `*_test.go`, `t.Skip`, `Skipf` or `SkipNow` under an `if` on `os.Getenv` or `os.LookupEnv`, so a misconfigured run passes without running the test | Fail the test when its dependency is missing, or select it with a build tag |
| `ddl-in-tests-go` | Go | In `*_test.go`, a string with `CREATE TABLE`, `CREATE [UNIQUE] INDEX`, `ALTER TABLE`, `DROP TABLE` or `DROP INDEX` | Build the test schema by running the project's migrations |
| `retry-sleep-without-context-go` | Go | `time.Sleep` inside a `for` loop in a function or method that takes a `context.Context` | Wait with `select` on `ctx.Done()` and a `time.Timer` |
| `gorm-save-soft-delete-go` | Go | GORM `Save` on a handle named like `db` or `tx`, or on a chain such as `.WithContext(ctx)`: it writes every column and, when the update matches no row, upserts, which can bring a soft-deleted row back | `Create` for new rows, `Model(...).Where(...).Updates(...)` for changes |

Semgrep's default ignore list skips `*_test.go`. `test-skip-on-env-go` and `ddl-in-tests-go` report only in a repository whose own `.semgrepignore` (which replaces that list) does not exclude test files.

Reading environment variables outside the composition root is not here: [go-lint](https://github.com/versatile-sh/go-lint) owns it.

<a id="configuration"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-configuration-dark.svg">
  <img src="docs/assets/section-configuration-light.svg" alt="Packs per language" width="100%">
</picture>

| Repository has | Add |
| --- | --- |
| Any code | `p/default`, `p/secrets`, `rules/versatile.yml` |
| Go | `p/golang` |
| TypeScript | `p/typescript` |
| JavaScript only | `p/javascript` |
| React | `p/react` |
| Rust | `p/rust` |
| Python | `p/python` |
| A `Dockerfile` | `p/dockerfile` |
| No code (media, docs) | `p/secrets` only |

Paths to skip go in a `.semgrepignore` at the repository root, in `.gitignore` syntax. A `.semgrepignore` replaces Semgrep's default list, so keep `node_modules/`, `vendor/` and generated folders in it.

<a id="development-and-tests"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-development-and-tests-dark.svg">
  <img src="docs/assets/section-development-and-tests-light.svg" alt="Development and tests" width="100%">
</picture>

```sh
mise run check   # validate the rules, run their test cases, scan this repository, lint the README
mise run test    # semgrep --validate and semgrep --test on every file in tests/
mise run images  # regenerate the README images in docs/assets
```

Each rule has cases in `tests/versatile.<ext>`: a `ruleid:` line before code that must be reported and an `ok:` line before code that must not. The README images are generated by `docs/assets/src/build-banners.mjs` from `docs/assets/src/readme.assets.json`; never edit an SVG by hand.

<a id="security-notes"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-security-notes-dark.svg">
  <img src="docs/assets/section-security-notes-light.svg" alt="Security notes" width="100%">
</picture>

The rules only read source files. The test cases hold synthetic values that are not credentials, and `tests/` is excluded from this repository's own scan. A repository that loads the rules by URL trusts this repository at the pinned tag, so pin a tag, never a branch. Report a vulnerability through a private GitHub security advisory on this repository, not a public issue.

<a id="contributing"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-contributing-dark.svg">
  <img src="docs/assets/section-contributing-light.svg" alt="Contributing" width="100%">
</picture>

Open an issue or a pull request. A new rule comes with its cases in `tests/`, a row in the table above, and a new tag; `mise run check` passes.

<a id="license"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-license-dark.svg">
  <img src="docs/assets/section-license-light.svg" alt="License" width="100%">
</picture>

Copyright (c) 2026 Versatile (versatile.sh)

semgrep-rules is released under the [MIT License](LICENSE). Contributions are accepted under the same licence.

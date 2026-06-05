# aipack

`aipack` is a small local CLI that packs a Git repository into a Markdown file for AI context sharing.

It is intentionally conservative: it uses Git to discover files, denies common secret and generated-data paths, skips binary and oversized files, and omits files that look like they may contain credentials.

## Usage

Build the CLI:

```sh
go build -o aipack ./cmd/aipack
```

Generate the default context file:

```sh
./aipack
```

This writes:

```text
docs/AI_CONTEXT_INPUT.md
```

Use a custom output path:

```sh
./aipack --out docs/context.md
```

Change the per-file size limit:

```sh
./aipack --max-file-bytes 245760
```

Include the current Git diff:

```sh
./aipack --diff
```

## File Selection

Files are collected with:

```sh
git ls-files -c -o --exclude-standard
```

Additional ignore patterns can be added to `.aipackignore`.

Built-in denylist patterns always apply, including `.env`, private key and certificate extensions, SQL/database dump extensions, common dependency/build directories, Repomix outputs, and `docs/AI_CONTEXT_INPUT.md`.

The default denylist also excludes noisy local context such as seed data, scratch files, scripts, generated output, old conflicting docs, and vendored docs.

## Output

The Markdown output includes:

- generated timestamp
- Git branch and commit
- summary counts
- estimated token count
- packed file tree
- packed file contents
- grouped skipped-file warnings
- optional Git diff

## Security Notes

- No network calls are made.
- Suspicious files are skipped and reported under warnings.
- Hard-coded DB URIs, passwords, emails, and project IDs are redacted before packing when they can be safely replaced.
- Binary files are skipped.
- Files larger than 120 KB are skipped by default.
- The packer fails closed when Git file discovery fails.

This is an MVP, not a full Repomix replacement.

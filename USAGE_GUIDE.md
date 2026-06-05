# aipack Usage Guide

`aipack` is a local CLI that creates one Markdown context file from a Git repository.

You only need to run one command at a time.

## Most Common Command

From inside any Git repository:

```sh
aipack
```

This creates:

```text
docs/AI_CONTEXT_INPUT.md
```

Use this by default.

## Include Current Git Diff

Use this when you want the AI context to include your uncommitted code changes:

```sh
aipack --diff
```

This still writes to:

```text
docs/AI_CONTEXT_INPUT.md
```

## Choose a Different Output File

Use this when you do not want to write to the default file:

```sh
aipack --out docs/context.md
```

## Combine Options

Use this when you want both a custom output file and the current Git diff:

```sh
aipack --diff --out docs/context.md
```

## Increase File Size Limit

By default, `aipack` skips files larger than 120 KB.

Use this when you need to include larger text files:

```sh
aipack --max-file-bytes 245760
```

You can combine it with other options:

```sh
aipack --diff --max-file-bytes 245760
```

## What aipack Skips

`aipack` skips risky or noisy files, including:

- `.env` and `.env.*`
- private keys and certificates
- SQL dumps and database files
- `vendor/`
- `node_modules/`
- build output directories
- binary files
- files larger than the configured size limit
- files that look like they may contain secrets
- seed, scratch, scripts, generated, vendored docs, and old conflicting docs

Skipped files are listed in the output under:

```text
Skipped Files / Warnings
```

The warning section is grouped by reason so large directories like `vendor/` do not print thousands of lines.

## Redaction

Before packing a text file, `aipack` redacts common hard-coded sensitive values:

- database URIs
- password assignments
- email addresses
- project ID assignments

Private keys and stronger token-like secrets are still skipped instead of redacted.

## Summary

The output includes:

- total files found by Git
- packed files
- skipped files
- redaction count
- estimated tokens

## Recommended Workflow

1. Go to the repository you want to pack:

```sh
cd /path/to/your/repo
```

2. Generate the context file:

```sh
aipack
```

3. If you are asking about uncommitted changes, run:

```sh
aipack --diff
```

4. Give the generated Markdown file to the AI:

```text
docs/AI_CONTEXT_INPUT.md
```

## Notes

- `aipack` must be run inside a Git repository.
- It does not send anything over the network.
- It fails if Git file collection fails.
- It is intentionally conservative and skips suspicious files instead of including them.

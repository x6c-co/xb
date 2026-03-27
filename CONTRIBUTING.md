# Contributing

Thanks for your interest in contributing to `xb`.

## Reporting Bugs

Open an issue using the bug report template. Include the output of `xb -debug` if relevant.

## Suggesting Features

Open an issue using the feature request template and describe the use case.

## Submitting Changes

1. Fork the repo and create a branch from `main`.
2. Make your changes in `cmd/xb/main.go`.
3. Build and verify locally:
   ```bash
   make
   ./bin/xb -debug
   ```
4. Open a pull request against `main` with a clear description of what changed and why.

## Code Style

Follow standard Go conventions. Run `gofmt` before submitting.

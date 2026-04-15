# Windows Cleaner

A Go CLI to clear Windows temporary files from WSL.

## Prerequisites

- Go 1.25+
- WSL with Windows mount access (`/mnt/c/`)

## Installation

```bash
git clone https://github.com/davicbtoliveira/windowscleaner.git
cd windowscleaner
go build -o windows-cleaner .
```

Optionally, add to your PATH:

```bash
sudo mv windows-cleaner /usr/local/bin/
```

## Usage

```bash
./windows-cleaner
```

## What it cleans

- `%LOCALAPPDATA%\Temp`
- `C:\Windows\Temp\`
- `C:\Windows\Prefetch\`

## Disclaimer

Files may be in use or locked by other processes. Skipped files will be reported. Run at your own risk.

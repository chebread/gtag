# gtag
`gtag` is a Git tagging automation tool for blog posts. Developed with [github.com/chebread/lx](https://github.com/chebread/lx).

## Features

* **Auto-incrementing Suffix**: Automatically handles `post/YYYY-MM-DD-NN` format.
* **Smart Reset**: Suffix resets to `01` every new day.
* **Remote Awareness**: Safely handles operations even if `origin` is missing.

## Installation

```bash
brew tap chebread/gtag
brew install gtag
```

## Usage

### 1. Create Tag

Generates the next sequential tag for today (e.g., `-01`, `-02`).

```bash
gtag tag

```

### 2. Push Tag

Pushes the most recent `post/*` tag to the `origin` remote.

```bash
gtag push

```

### 3. Undo Tag (Untag)

Deletes the latest `post/*` tag from both local and remote (if `origin` exists).

```bash
gtag untag

```

## License
Copyright &copy; 2025 Cha Haneum

This project is licensed under the MIT License.

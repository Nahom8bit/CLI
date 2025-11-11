## Project Overview

This project, `ai-cli`, is a sophisticated, terminal-based AI assistant built in Go. It provides a multi-pane interface featuring a chat pane for interacting with an AI model, a text editor for viewing and modifying files, and a terminal pane for executing commands.

The application is designed to be a comprehensive development assistant, integrating with various AI models (Ollama, OpenAI) and providing a rich set of features including:
- File editing with syntax highlighting.
- Command execution and process monitoring.
- Session history and state persistence.
- Fuzzy file picking.
- Theming and customizable key-bindings.
- A slash-command system for actions like `/code`, `/test`, and `/commit`.
- Security policies and audit logging.

The core of the application is built using the `bubbletea` framework for the TUI, with `lipgloss` for styling. Other key libraries include `zerolog` for logging, `bbolt` for database storage, and `chroma` for syntax highlighting.

## Building and Running

The project uses a `Makefile` for common development tasks.

### Key Commands:

*   **Build the application:**
    ```bash
    make build
    ```
    This creates a static binary in the `dist/` directory.

*   **Run tests:**
    ```bash
    make test
    ```
    This executes unit tests with the race detector enabled.

*   **Lint the code:**
    ```bash
    make lint
    ```
    This runs `golangci-lint` to check for style and code quality issues.

*   **Install the application:**
    ```bash
    make install
    ```
    This installs the `ai-cli` binary to the local system.

*   **Clean up build artifacts:**
    ```bash
    make clean
    ```

## Development Conventions

*   **Linting:** The project uses `golangci-lint` for code linting. All code should be free of linting errors before merging.
*   **Testing:** Unit tests are expected for new functionality, especially for core logic and utility functions. The goal is to maintain high test coverage.
*   **Commits:** The project uses a conventional commit message format, which can be generated using the `/commit` slash command.
*   **Contributions:** Contribution guidelines are outlined in `CONTRIBUTING.md`, covering development setup, branch naming conventions, and the release process.

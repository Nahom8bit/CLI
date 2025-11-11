# Contributing to AI-CLI

We welcome contributions to AI-CLI! To ensure a smooth and collaborative development process, please follow these guidelines.

## Development Setup

1.  **Fork the repository:** Start by forking the AI-CLI repository on GitHub.
2.  **Clone your fork:**
    ```bash
    git clone https://github.com/your-username/ai-cli.git
    cd ai-cli
    ```
3.  **Install Go:** Ensure you have Go 1.22 or later installed.
4.  **Install dependencies:**
    ```bash
    go mod tidy
    ```
5.  **Build the project:**
    ```bash
    make build
    ```
6.  **Run tests:**
    ```bash
    make test
    ```
7.  **Run linter:**
    ```bash
    make lint
    ```

## Branch Naming Convention

Please use a clear and descriptive branch naming convention:

*   **Features:** `feat/<feature-name>` (e.g., `feat/chat-pane`)
*   **Bug Fixes:** `fix/<bug-description>` (e.g., `fix/pty-resize-issue`)
*   **Refactoring:** `refactor/<refactor-description>` (e.g., `refactor/simplify-update-logic`)
*   **Documentation:** `docs/<doc-update>` (e.g., `docs/update-readme`)

## Commit Message Convention

We follow the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) specification. This helps with generating changelogs and understanding the history of changes.

Examples:

*   `feat: add chat pane functionality`
*   `fix: correct dirty flag logic in editor`
*   `docs: update contributing guidelines`
*   `refactor: simplify terminal pty handling`

## Release Process

The release process is automated using GoReleaser. When a pull request is merged into `main`, our CI/CD pipeline will:

1.  Run linting and tests.
2.  Build binaries for various platforms.
3.  Create a GitHub release.
4.  Upload artifacts (tar.gz, deb, etc.).
5.  Sign releases with Cosign.

To trigger a new release, a maintainer will create a new tag (e.g., `v1.0.0`).

## Pull Request Guidelines

*   Ensure your code adheres to the project's coding style (run `make lint`).
*   All new features and bug fixes should have corresponding tests (run `make test`).
*   Keep your pull requests focused on a single feature or bug fix.
*   Provide a clear and concise description of your changes in the pull request.
*   Ensure your branch is up-to-date with the `main` branch before submitting.

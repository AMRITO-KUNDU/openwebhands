# Contributing to agentbrowser

First off, thank you for considering contributing to **agentbrowser**! We welcome contributions from everyone.

This document provides guidelines for contributing to the project. Following these guidelines helps to communicate that you respect the time of the developers managing and developing this open source project. In return, we will reciprocate that respect in addressing your issue, assessing changes, and helping you finalize your pull requests.

---

## Table of Contents

1. [Code of Conduct](#code-of-conduct)
2. [Getting Started](#getting-started)
3. [How Can I Contribute?](#how-can-i-contribute)
   - [Reporting Bugs](#reporting-bugs)
   - [Suggesting Enhancements](#suggesting-enhancements)
   - [Pull Requests](#pull-requests)
4. [Development Setup](#development-setup)
5. [Coding Guidelines](#coding-guidelines)
6. [Commit Message Guidelines](#commit-message-guidelines)
7. [Review Process](#review-process)
8. [Community](#community)

---

## Code of Conduct

By participating in this project, you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md). We expect all contributors to follow the Code of Conduct to ensure a safe and welcoming environment for everyone.

---

## Getting Started

### Prerequisites

- **Go 1.27.2+**
- **Git**
- **Chrome/Chromium** (for browser automation)
- **Python 3.10+** (optional, for Python SDK)

### Installation

```bash
# Clone the repository
git clone https://github.com/AMRITO-KUNDU/agentbrowser.git
cd agentbrowser

# Initialize Go workspace
go work sync

# Install dependencies
go mod download

# Build the project
go build -o agentbrowser ./apps/cli
```

### Verify Your Setup

```bash
# Run tests
make test

# Build and test MCP connection
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./agentbrowser
```

---

## How Can I Contribute?

### Reporting Bugs

This section guides you through submitting a bug report for agentbrowser. Following these guidelines helps maintainers and the community understand your report, reproduce the behavior, and find related reports.

#### Before Submitting a Bug Report

- Check if the issue has already been reported in [GitHub Issues](https://github.com/AMRITO-KUNDU/agentbrowser/issues)
- Check if the issue can be reproduced with the latest version
- Check if the issue is related to a specific browser version or OS

#### How Do I Submit a Bug Report?

Bugs are tracked as [GitHub issues](https://github.com/AMRITO-KUNDU/agentbrowser/issues). When you create an issue, please provide the following information:

1. **Use a clear and descriptive title** for the issue
2. **Describe the exact steps to reproduce the problem**
3. **Provide specific examples** to demonstrate the issue
4. **Include the version numbers** of:
   - agentbrowser (`./agentbrowser --version`)
   - Go (`go version`)
   - Chrome/Chromium (`google-chrome --version` or `chromium --version`)
   - Operating System
5. **Describe the behavior you observed** and the expected behavior
6. **Include screenshots or logs** if applicable

#### Template for Bug Reports

```markdown
## Description

A clear and concise description of what the bug is.

## Steps to Reproduce

1. Step one
2. Step two
3. Step three

## Expected Behavior

What you expected to happen.

## Actual Behavior

What actually happened.

## Environment

- agentbrowser version: [e.g., 0.1.0]
- Go version: [e.g., go1.27.2]
- Chrome/Chromium version: [e.g., 120.0.0.0]
- Operating System: [e.g., Ubuntu 22.04, macOS 14.0, Windows 11]

## Additional Context

Add any other context about the problem here.
```

### Suggesting Enhancements

This section guides you through submitting an enhancement suggestion for agentbrowser, including completely new features and minor improvements to existing functionality.

#### Before Submitting an Enhancement Suggestion

- Check if the enhancement has already been suggested in [GitHub Issues](https://github.com/AMRITO-KUNDU/agentbrowser/issues)
- Check if the enhancement is aligned with the project's goals (see [README.md](README.md))

#### How Do I Submit an Enhancement Suggestion?

Enhancement suggestions are tracked as [GitHub issues](https://github.com/AMRITO-KUNDU/agentbrowser/issues). When you create an issue, please provide the following information:

1. **Use a clear and descriptive title**
2. **Provide a step-by-step description of the suggested enhancement**
3. **Provide specific examples** to demonstrate the enhancement
4. **Describe the current behavior** and the expected behavior
5. **Explain why this enhancement would be useful** to most users
6. **Include any relevant links** (e.g., similar features in other projects)

#### Template for Enhancement Suggestions

```markdown
## Is your feature request related to a problem?

Please describe. A clear and concise description of what the problem is.

## Describe the solution you'd like

A clear and concise description of what you want to happen.

## Describe alternatives you've considered

A clear and concise description of any alternative solutions or features you've considered.

## Additional context

Add any other context or screenshots about the feature request here.
```

### Pull Requests

This section guides you through submitting a pull request for agentbrowser. Following these guidelines will help maintainers review and merge your pull request efficiently.

#### Before Submitting a Pull Request

- Check if there's already a pull request for your change
- Check if your change aligns with the project's goals
- Ensure your code follows the [Coding Guidelines](#coding-guidelines)
- Ensure all tests pass
- Ensure your code is properly formatted (`make fmt`)

#### How Do I Submit a Pull Request?

1. **Fork the repository** on GitHub
2. **Clone your fork** locally
3. **Create a feature branch** (`git checkout -b feature/amazing-feature`)
4. **Make your changes**
5. **Write tests** for your changes
6. **Update documentation** if needed
7. **Commit your changes** with descriptive commit messages
8. **Push to your fork** (`git push origin feature/amazing-feature`)
9. **Submit a pull request** to the main repository

#### Template for Pull Requests

```markdown
## Description

Please include a summary of the change and which issue is fixed. Please also include relevant motivation and context. List any dependencies that are required for this change.

## Type of Change

Please delete options that are not relevant.

- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] This change requires a documentation update

## Checklist

- [ ] My code follows the style guidelines of this project
- [ ] I have performed a self-review of my own code
- [ ] I have commented my code, particularly in hard-to-understand areas
- [ ] I have made corresponding changes to the documentation
- [ ] My changes generate no new warnings
- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes
- [ ] Any dependent changes have been merged and published in downstream modules

## Additional Information

Add any other information about the pull request here.
```

---

## Development Setup

### Local Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/AMRITO-KUNDU/agentbrowser.git
   cd agentbrowser
   ```

2. **Initialize Go workspace**
   ```bash
   go work sync
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Build the project**
   ```bash
   go build -o agentbrowser ./apps/cli
   ```

5. **Run tests**
   ```bash
   make test
   ```

### Development Workflow

1. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature
   ```

2. **Make your changes**
   - Follow [Coding Guidelines](#coding-guidelines)
   - Add tests for new functionality
   - Update documentation if needed

3. **Test your changes**
   ```bash
   make test
   make test-all
   ```

4. **Format your code**
   ```bash
   make fmt
   ```

5. **Check for linting issues**
   ```bash
   make lint
   ```

6. **Commit your changes**
   ```bash
   git add .
   git commit -m "feat: add amazing feature"
   ```

7. **Push to your fork**
   ```bash
   git push origin feature/your-feature
   ```

8. **Submit a pull request**

### Testing

#### Unit Tests

```bash
# Run Go unit tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with race detector
go test -race ./...
```

#### Integration Tests

```bash
# Run integration tests
make test-all

# Test MCP handshake manually
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./agentbrowser
```

#### End-to-End Tests

```bash
# Run e2e tests
make test-e2e

# Run Python SDK examples
python examples/login.py
```

### Debugging

#### Go Debugging

```bash
# Run with debug logging
DEBUG=true LOG_LEVEL=debug ./agentbrowser

# Use delve debugger
dlv debug ./apps/cli -- headless=true

# Set breakpoints
dlv exec ./agentbrowser --break main.main
```

#### Chrome Debugging

```bash
# Enable Chrome debug logging
GOOGLE_CHROME_ARGS="--enable-logging --v=1 --log-net-log=net.log" ./agentbrowser

# View Chrome logs
tail -f /tmp/chrome-debug.log
```

#### MCP Debugging

```bash
# Enable MCP debug logging
DEBUG_MCP=true ./agentbrowser

# Test MCP requests manually
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}\n' | ./agentbrowser
```

---

## Coding Guidelines

### Go Code Style

1. **Formatting**
   - Use `gofmt` for formatting
   - Run `make fmt` before committing
   - Use 4 spaces for indentation (tabs are acceptable but spaces are preferred)

2. **Naming**
   - Use camelCase for variables and functions
   - Use PascalCase for exported types and functions
   - Use all lowercase for package names
   - Be descriptive and clear in naming

3. **Comments**
   - Use `//` for line comments
   - Use `/* */` for block comments
   - Document all exported types and functions
   - Start comments with the name of the thing being described
   - Use complete sentences for comments

4. **Error Handling**
   - Check errors explicitly
   - Wrap errors with context using `fmt.Errorf`
   - Don't ignore errors (use `_` only when intentional)
   - Use meaningful error messages

5. **Imports**
   - Group imports by package
   - Separate standard library, third-party, and local imports with blank lines
   - Use absolute import paths
   - Avoid wildcard imports (`import .`)

6. **Testing**
   - Use table-driven tests for similar test cases
   - Keep tests short and focused
   - Test both success and error cases
   - Use sub-tests (`t.Run`) for complex scenarios
   - Keep test files in the same package as the code they test

### Example Code

```go
// Good example
package mapper

import (
    "context"
    "fmt"
    
    "github.com/go-rod/rod"
    "agentbrowser/contracts"
)

// ZeroDOMMapper implements contracts.PageMapper
type ZeroDOMMapper struct {
    handleMap map[string]int64
}

// NewZeroDOMMapper creates a new ZeroDOMMapper
func NewZeroDOMMapper() *ZeroDOMMapper {
    return &ZeroDOMMapper{
        handleMap: make(map[string]int64),
    }
}

// Map implements contracts.PageMapper
func (m *ZeroDOMMapper) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
    // Implementation
}

// Bad example (what to avoid)
package mapper

import ."context"  // Don't use wildcard imports

// ZDM is unclear abbreviation
type ZDM struct { // Use descriptive names
    hm map[string]int64 // Unclear variable name
}

// New creates a new ZDM
type ZDM struct{} // Missing documentation

// Map does the mapping
func (m *ZDM) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
    // ...
}
```

### Python Code Style

1. **Follow PEP 8** for Python code
2. **Use type hints** for function signatures
3. **Use descriptive names** for variables and functions
4. **Add docstrings** for all public functions and classes
5. **Handle errors gracefully**

### Documentation

1. **Update README.md** when adding new features
2. **Update documentation** in `docs/` when relevant
3. **Add code comments** to explain complex logic
4. **Keep documentation** up-to-date with code changes

---

## Commit Message Guidelines

### Commit Message Format

We follow a consistent commit message format based on [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types:**
- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation only changes
- `style`: Changes that do not affect the meaning of the code (white-space, formatting, missing semi-colons, etc)
- `refactor`: A code change that neither fixes a bug nor adds a feature
- `perf`: A code change that improves performance
- `test`: Adding missing tests
- `chore`: Changes to the build process or auxiliary tools and libraries such as documentation generation

**Scopes:** (optional)
- The scope should be the name of the affected package or module (e.g., `browser-lightpanda`, `mapper-zerodom`, `protocol-mcp`, `sdk/python`)

**Subject:**
- Use the imperative mood ("Add feature" not "Added feature")
- Capitalize the first letter
- No period at the end
- Keep it short (50 characters or less is preferred)

**Body:**
- Explain what and why (not how, that's what the code is for)
- Use the body to explain the change and its impact
- Wrap at 72 characters

**Footer:**
- Reference issues (e.g., `Closes #123`, `Fixes #456`)
- Add notes about breaking changes

### Examples

```
feat(browser-lightpanda): add support for custom Chrome flags

This commit adds support for configuring Chrome with custom flags
through the LaunchConfig struct. This allows users to pass additional
Chrome flags for advanced use cases.

Closes #42
```

```
fix(mapper-zerodom): fix element filtering logic

The element filtering logic was incorrectly filtering out some
interactive elements. This fix ensures all buttons, links, and
inputs are properly included in the page map.

Fixes #58
```

```
docs: update README with installation instructions

Added detailed installation instructions for Linux, macOS, and
Windows to the README file.
```

```
refactor(kernel): simplify plugin lifecycle management

Simplified the plugin lifecycle by removing redundant initialization
steps and consolidating the plugin loading logic.
```

---

## Review Process

### Pull Request Review

1. **Automated Checks**
   - GitHub Actions will run automated checks on your pull request
   - These include: building, testing, linting, and security scanning
   - All checks must pass before a maintainer will review your PR

2. **Manual Review**
   - A maintainer will review your pull request
   - They may ask for changes or clarifications
   - Please address all feedback promptly

3. **Approval and Merge**
   - Once approved, a maintainer will merge your pull request
   - For significant changes, you may be asked to squash your commits

### Review Criteria

Your pull request will be evaluated based on:

1. **Code Quality**
   - Does the code follow the [Coding Guidelines](#coding-guidelines)?
   - Is the code well-structured and maintainable?
   - Are there any obvious bugs or issues?

2. **Testing**
   - Are there tests for the new functionality?
   - Do all existing tests still pass?
   - Are edge cases handled properly?

3. **Documentation**
   - Is the code well-documented?
   - Is the README or other documentation updated if needed?
   - Are there clear commit messages?

4. **Functionality**
   - Does the change align with the project's goals?
   - Is the implementation correct?
   - Are there any breaking changes?

---

## Community

### Ways to Contribute

- **Code**: Submit pull requests with new features, bug fixes, or improvements
- **Documentation**: Help improve documentation, add examples, or write tutorials
- **Issues**: Report bugs, suggest enhancements, or help triage issues
- **Discussions**: Participate in discussions, answer questions, or share ideas
- **Testing**: Test new features and provide feedback
- **Evangelism**: Spread the word about agentbrowser

### Getting Help

- **Documentation**: https://github.com/AMRITO-KUNDU/agentbrowser
- **Issues**: https://github.com/AMRITO-KUNDU/agentbrowser/issues
- **Discussions**: https://github.com/AMRITO-KUNDU/agentbrowser/discussions
- **Email**: support@agentbrowser.dev

### Maintainers

The project is maintained by:
- [AMRITO-KUNDU](https://github.com/AMRITO-KUNDU) - Project Lead

We're always looking for new maintainers! If you're interested in helping maintain agentbrowser, please reach out.

---

## License

By contributing to agentbrowser, you agree that your contributions will be licensed under the [MIT License](LICENSE).

---

## Acknowledgments

Thank you for contributing to agentbrowser! Your contributions help make this project better for everyone.

---

*Last updated: 2026-10-13*

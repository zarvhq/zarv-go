# Contributing to Zarv Go

Thank you for considering a contribution to Zarv Go!

## How to Contribute

### Reporting Bugs

If you found a bug, please open an [issue](https://github.com/zarvhq/zarv-go/issues) with:

- A clear description of the problem
- Steps to reproduce
- Expected behavior vs. actual behavior
- The Go version and the dependencies
- Example code, if possible

### Suggesting Improvements

Suggestions are welcome! Open an [issue](https://github.com/zarvhq/zarv-go/issues) describing:

- The problem the improvement solves
- How it would work
- Usage examples

### Pull Requests

1. Fork the repository
2. Create a branch from `main`:
   ```bash
   git checkout -b feature/my-feature
   ```

3. Make your changes following the conventions:
   - Clean, well-documented code
   - Code comments in American English
   - Documentation in American English (see [Documentation](#documentation))
   - Follow the [Effective Go guidelines](https://golang.org/doc/effective_go.html)

4. Make sure the code is formatted:
   ```bash
   go fmt ./...
   ```

5. Run the checks CI runs (`make ci` runs lint, tests and build; CI also runs `go vet` and tests with `-race`):
   ```bash
   make ci
   go test -race ./...
   ```

6. Commit your changes with clear messages:
   ```bash
   git commit -m "feat: add new feature X"
   ```

7. Push your branch:
   ```bash
   git push origin feature/my-feature
   ```

8. Open a Pull Request

### Commit Conventions

We use conventions similar to [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `style:` Formatting, missing semicolons, etc.
- `refactor:` Code refactoring
- `test:` Adding or changing tests
- `chore:` Maintenance tasks

### Code Standards

- Use `gofmt` to format the code
- Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Keep functions small and focused
- Write tests for new features
- Document exported identifiers with GoDoc comments

### Documentation

- All exported identifiers must have GoDoc comments
- Update the README when you add a feature
- Usage examples are encouraged
- Every package under `pkg/` with Go code has a `README.md` with the required sections (Overview,
  Usage, Configuration, API, Behavior), laid out as in
  [docs/package-readme-template.md](docs/package-readme-template.md). `scripts/check-docs.sh`
  enforces this in CI.
- Write in American English, and use neutral names in examples (`orders`, `acme`, `example.com`):
  this repository is public.

## Code of Conduct

Be respectful and constructive in every interaction. We do not tolerate:

- Offensive or discriminatory language
- Harassment of any kind
- Unprofessional behavior

## Questions?

If you have questions about how to contribute, feel free to open an issue with the `question` label.

Thank you!

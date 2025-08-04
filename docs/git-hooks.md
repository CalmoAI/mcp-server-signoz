# Git Hooks for SigNoz MCP Server

This document describes the git hooks set up for the SigNoz MCP Server project to ensure code quality and prevent broken code from being committed or pushed.

## 🎯 Overview

We have two main git hooks:

1. **Pre-commit Hook** - Fast checks before each commit
2. **Pre-push Hook** - Comprehensive validation before pushing to remote

## 🚀 Quick Setup

The hooks are already set up in this repository. They should be automatically active if you cloned the repo. If not, make them executable:

```bash
chmod +x .git/hooks/pre-commit
chmod +x .git/hooks/pre-push
```

## 🔍 Pre-commit Hook (`.git/hooks/pre-commit`)

Runs **fast checks** before allowing commits:

### What it checks:
- ✅ **Code formatting** (`gofmt`)
- ✅ **Linting** (`go vet`)
- ✅ **Build verification** (ensures code compiles)
- ✅ **Quick test suite** (unit tests only, skips slow validations)
- ✅ **Sensitive data detection** (API keys, secrets, etc.)

### Execution time:
~10-30 seconds (optimized for speed)

### How to bypass (if needed):
```bash
git commit --no-verify
```

### Example output:
```
🔍 Running pre-commit checks for SigNoz MCP Server...

📝 Step 1: Running go fmt...
✅ All files are properly formatted

🔍 Step 2: Running go vet...
✅ go vet passed

🏗️  Step 3: Building project...
✅ Build successful

🧪 Step 4: Running tests...
✅ Quick test suite passed

🔒 Step 5: Checking for sensitive data...
✅ No sensitive data patterns detected

🎉 All pre-commit checks passed!
Ready to commit! 🚀
```

## 🚢 Pre-push Hook (`.git/hooks/pre-push`)

Runs **comprehensive validation** before pushing to remote:

### What it checks:
- ✅ **Complete test suite** (unit + integration + MCP validation)
- ✅ **Release build** (optimized binary compilation)
- ✅ **Test coverage analysis** (warns if < 70%)
- ✅ **TODO/FIXME detection** (code quality reminder)

### Execution time:
~1-3 minutes (depends on network and SigNoz connection)

### How to bypass (if needed):
```bash
git push --no-verify
```

### Example output:
```
🚀 Running pre-push checks for SigNoz MCP Server...

🧪 Running comprehensive test suite...
✅ Unit tests: 15 passed
✅ Integration tests: 5 passed 
✅ MCP protocol compliance: Validated
✅ Tool validation: All 9 tools working

🏗️  Building release binary...
✅ Release build successful

📊 Checking test coverage...
📈 Test coverage: 85.2%

🔍 Checking for TODO/FIXME comments...
📝 Found 3 TODO/FIXME comments

🎉 All pre-push checks passed!
Ready to push! 🚀
```

## ⚙️ Configuration

### Environment Variables

The hooks respect these environment variables for SigNoz validation:

```bash
export SIGNOZ_MCP_SIGNOZ_URL="https://your-signoz-instance.com"
export SIGNOZ_MCP_SIGNOZ_API_KEY="your-api-key"
export SIGNOZ_MCP_LOG_LEVEL="error"  # Reduce noise during tests
```

### Test Script Flags

The hooks use the test runner script with different flags:

- **Pre-commit**: `./scripts/run-tests.sh --quick`
- **Pre-push**: `./scripts/run-tests.sh` (full suite)

## 🛠️ Customization

### Modifying Pre-commit Checks

Edit `.git/hooks/pre-commit` to:
- Add/remove check steps
- Modify sensitive data patterns
- Change timeout values

### Modifying Pre-push Checks

Edit `.git/hooks/pre-push` to:
- Adjust coverage thresholds
- Modify warning criteria
- Add custom validation steps

### Temporarily Disabling Hooks

For urgent fixes or when hooks are causing issues:

```bash
# Disable for single commit
git commit --no-verify

# Disable for single push  
git push --no-verify

# Disable temporarily (re-enable by setting +x)
chmod -x .git/hooks/pre-commit
chmod -x .git/hooks/pre-push
```

## 🚨 Troubleshooting

### Hook not running
```bash
# Check if executable
ls -la .git/hooks/pre-*

# Make executable if needed
chmod +x .git/hooks/pre-commit .git/hooks/pre-push
```

### Tests failing in hooks but passing manually
```bash
# Run the same commands the hook runs
cd "$(git rev-parse --show-toplevel)/mcp-servers/mcp-server-signoz"
./scripts/run-tests.sh --quick  # for pre-commit
./scripts/run-tests.sh           # for pre-push
```

### SigNoz connection issues
```bash
# Test connection manually
export SIGNOZ_MCP_SIGNOZ_URL="your-url"
export SIGNOZ_MCP_SIGNOZ_API_KEY="your-key"
./scripts/run-tests.sh
```

### False positive sensitive data detection
Edit the `SENSITIVE_PATTERNS` array in `.git/hooks/pre-commit`:
```bash
SENSITIVE_PATTERNS=(
    "password.*="
    "secret.*="
    # Add or remove patterns as needed
)
```

## 📈 Benefits

✅ **Catch issues early** - Before they reach the repository  
✅ **Consistent code quality** - Automatic formatting and linting  
✅ **Prevent broken builds** - Build verification on every commit  
✅ **Security awareness** - Detect potential credential leaks  
✅ **Test coverage** - Ensure functionality works before sharing  
✅ **Team productivity** - Reduce review cycle time  

## 🔄 Integration with CI/CD

These hooks complement (don't replace) CI/CD pipelines:

- **Local hooks** → Fast feedback during development
- **CI/CD** → Comprehensive validation on pull requests

Both use the same `./scripts/run-tests.sh` script for consistency.
# GitHub Actions & CI/CD Documentation

## Table of Contents
- [Overview](#overview)
- [Prerequisites](#prerequisites)
- [GitHub Secrets Configuration](#github-secrets-configuration)
- [Available Workflows](#available-workflows)
- [CI/CD Strategy](#cicd-strategy)
- [Local Development](#local-development)
- [Troubleshooting](#troubleshooting)
- [Best Practices](#best-practices)

## Overview

This project uses GitHub Actions for CI/CD with a focus on:
- Fast feedback through optimized workflows
- Secret management through GitHub Secrets
- Environment alignment between local and CI
- Simplified maintenance and debugging

## Prerequisites

### Local Development Environment
- **Node.js**: v22.13.0+ (matches CI environment)
- **Go**: v1.27.5+ (matches CI environment)
- **golangci-lint**: the exact version in `backend/.golangci-lint-version`
- **npm**: Latest version compatible with Node 22

### Environment Alignment
All CI/CD workflows are configured to match your local environment:
- All workflows use Node.js v22
- All workflows read the Go version from `backend/go.mod`
- Package.json requires Node >=22.0.0

## GitHub Secrets Configuration

### Test Environment Variables

The test step reads these GitHub Secrets:

- `DB_USER`: Database username (default: `postgres`)
- `DB_PASSWORD`: Database password (default: `postgres`)
- `DB_NAME`: Database name (default: `thothix_test`)
- `DB_HOST`: Database host (default: `localhost`)
- `DB_PORT`: Database port (default: `5432`)
- `CLERK_SECRET_KEY`: Clerk authentication secret key
- `CLERK_WEBHOOK_SECRET`: Clerk webhook secret

### How to Configure GitHub Secrets

1. Go to your GitHub repository
2. Navigate to **Settings** → **Secrets and variables** → **Actions**
3. Click **New repository secret**
4. Add each secret with its corresponding value

## Available Workflows

### 1. **`basic-checks.yml`** - Fast Feedback ⚡
**Trigger**: Push/PR to `main` or `dev`
**Duration**: 3-5 minutes
**Purpose**: Quick validation for immediate feedback

**Features**:
- Go tests with testcontainers (PostgreSQL)
- Go linting with golangci-lint
- npm scripts validation
- Default test values when a secret is not set

**Jobs**:
- `go-tests`: Tests with GitHub Secrets or default values
- `lint-and-scripts`: `npm run lint` and npm scripts verification

### 2. **`ci.yml`** - Complete Pipeline 🔄
**Trigger**: Push to `main` or `dev`, PR to `main`
**Duration**: 10-15 minutes
**Purpose**: Comprehensive testing and building

**Features**:
- Complete backend testing and building
- Docker image creation
- Security scanning
- Docker Compose integration tests

**Jobs**:
- `test-backend`: Go tests, including the Keycloak integration test (needs Docker), and build
- `build-docker`: API and database images
- `lint-and-security`: golangci-lint and gosec (the job fails if gosec writes no report; findings alone do not fail it)
- `docker-compose-test`: checks the published ports and the Keycloak configuration, starts the stack, then calls `/health` and `/realms/thothix` on Keycloak

### 3. **`auto-version-bump.yml`** - Versioning 📦
**Trigger**: PR merged to `main`
**Purpose**: Automated version management

**Features**:
- Bumps package.json version
- Creates PR with version update
- Extracts feature authors from git log

### 4. **`debug.yml`** - Troubleshooting 🔧
**Trigger**: Manual dispatch
**Purpose**: CI debugging and environment inspection

**Features**:
- Three debug levels: basic, detailed, full
- Environment variable inspection
- Dependency validation
- Workflow troubleshooting

## CI/CD Strategy

### ✅ **Optimized Approach**

```
Local Development:
npm run pre-commit → Push → basic-checks.yml (fast) → ci.yml (complete)
                                     ↓
                            If problems → debug.yml (manual)
```

### **What We Keep (Valuable)**

1. **`basic-checks.yml`** - Fast Feedback
   - Quick validation (3-5 min vs 15 min)
   - Immediate developer feedback
   - Separate Go tests, lint, npm validation

2. **`debug.yml`** - Troubleshooting Tool
   - Manual debugging for CI failures
   - Environment inspection capabilities
   - Uses same setup as other workflows

3. **npm scripts** - Local Testing
   - Part of codebase (always in sync)
   - `npm run pre-commit`, `npm run test`, etc.
   - No external maintenance required

### **What We Removed (Problematic)**

- **Duplicate local scripts**: Avoided drift and maintenance issues
- **Redundant workflows**: Consolidated where possible
- **Manual sync requirements**: Everything auto-aligned

### **Benefits**

1. **No duplication**: All logic in workflows only
2. **Always in sync**: npm scripts part of codebase
3. **Simple maintenance**: Update workflow = everything updates
4. **Clear separation**: Local (npm) vs CI (workflows) vs Debug (manual)

## Local Development

### Before Pushing
```bash
# Quick local validation
npm run pre-commit

# Individual checks
npm run test          # Run tests
npm run lint          # Check code quality
npm run format        # Format code

# Full validation
npm run pre-commit:full
```

### Secret Management Options

#### Option 1: Use .env File
Create a `.env` file from the template:
```bash
cp .env.example .env
# Edit .env with your values
```

**Note**: The `.env` file is in `.gitignore` and never committed.

#### Option 2: Export Environment Variables
```bash
export DB_HOST=localhost
export DB_USER=postgres
export DB_PASSWORD=your_password
# ... other variables
```

## Troubleshooting

### Local Testing
Use existing npm scripts to validate your environment:
```bash
# Test core functionality
npm run pre-commit

# Individual checks
npm run format
npm run lint
npm run test

# Full validation
npm run pre-commit:full
```

### CI Debugging
1. Go to Actions tab in GitHub
2. Run "Debug Workflow" manually
3. Select appropriate debug level
4. Review output for issues

### Common Issues

#### Node.js Version Mismatch
**Symptoms**: CI fails with compatibility errors
**Solution**: Update local Node.js to v22.13.0+

#### Go Version Mismatch
**Symptoms**: Go build/test failures in CI
**Solution**: Update local Go to v1.27.5+

#### Missing Secrets
**Symptoms**: Tests fail due to missing configuration
**Solutions**:
1. Verify all required GitHub Secrets are configured
2. Check secret names match exactly (case-sensitive)
3. Ensure secrets don't contain extra whitespace

#### npm Script Failures
**Symptoms**: npm commands timeout or fail
**Solution**: Run `npm run pre-commit:full` locally first

## Best Practices

### Development
1. **Test locally first**: Use `npm run pre-commit` before pushing
2. **Keep versions aligned**: Local environment should match CI
3. **Use templates**: Copy from `.env.example` for local setup
4. **Choose your secret strategy**: GitHub Secrets for CI, .env for development

### CI/CD
1. **Configure secrets properly**: Use GitHub Secrets
2. **Monitor workflows**: Check Actions tab for failures
3. **Use debug workflow**: For persistent CI issues
4. **Review logs**: Always check failure details

### Maintenance
Where each version is set:

| Tool | Where to change it |
|------|--------------------|
| Go | `go` line in `backend/go.mod` (the workflows read it) and the `golang` tag in `Dockerfile.backend`, always together |
| golangci-lint | `backend/.golangci-lint-version` (read by the workflows and by `npm run lint`) |
| swag | `backend/go.mod` |
| gosec | `.github/workflows/ci.yml` |
| PostgreSQL | `Dockerfile.postgres`, both Compose files, `ci.yml` and `backend/internal/shared/testing/testcontainers.go` |
| Keycloak | `image` in `docker-compose.dev.yml` and `docker-compose.keycloak.yml` (the Go integration test reads the development one); the pin in `scripts/keycloak.test.mjs`; the version named in `docs/KEYCLOAK.md` and in the Unreleased entry of `CHANGELOG.md` |
| Node.js | the workflow files and the `engines` field in `package.json` |

Then update this documentation and test locally with the npm scripts.

### Security
1. **Never commit secrets**: Keep them in files listed in `.gitignore`
2. **Rotate tokens regularly**: Update GitHub Secrets when needed
3. **Review secret access**: Ensure minimal required permissions

---

For questions or issues, check the GitHub Actions logs or run the debug workflow for detailed diagnostics.

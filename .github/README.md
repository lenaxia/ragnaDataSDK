# CI/CD Documentation

This directory contains GitHub Actions workflows for automated testing, building, and releasing goKoreCalcSDK.

## Workflows

### 1. CI - Build and Test (`ci.yml`)

**Triggers:**
- Push to `master`, `main`, or `develop` branches
- Pull requests to these branches

**Jobs:**
- **Test**: Run all tests with race detection and coverage
- **Build**: Build binaries for multiple platforms (Linux, macOS, Windows)
- **Lint**: Run golangci-lint for code quality

**Platforms:**
- Linux: amd64, arm64
- macOS: amd64, arm64
- Windows: amd64

---

### 2. Release (`release.yml`)

**Triggers:**
- Push tags matching `v*.*.*` (e.g., `v1.0.0`, `v1.2.3`)

**Features:**
- Automatically checks out latest rAthena database
- Bundles database with each release
- Creates release packages for all platforms
- Generates SHA256 checksums
- Creates GitHub release with artifacts

**Process:**
1. Checks out rAthena repository
2. Creates database archive
3. Builds binaries for all platforms
4. Bundles database with each binary
5. Creates release packages (`.tar.gz` for Unix, `.zip` for Windows)
6. Uploads to GitHub Releases

---

### 3. Release Multi-DB (`release-multi-db.yml`)

**Triggers:**
- Push tags matching `v*.*.*`
- Manual workflow dispatch (for custom releases)

**Features:**
- **Multiple Database Variants**: Build with different database sources
- **Configurable**: Database sources defined in `.github/database-sources.yml`
- **Matrix Builds**: Automatically generates build matrix from config
- **Metadata**: Includes database source info in each package

**Database Variants:**
- `official`: Official rAthena master branch (default)
- `hercules`: Hercules emulator database (optional)
- `custom`: Custom/modified databases (optional)
- `pre-renewal`: Pre-Renewal only database (optional)

**Usage:**

Manual trigger with specific databases:
```bash
gh workflow run release-multi-db.yml \
  --ref master \
  -f tag_name=v1.0.0 \
  -f databases=official,custom
```

---

## Configuration

### Database Sources (`.github/database-sources.yml`)

Define multiple database sources for releases:

```yaml
databases:
  - name: official
    description: "Official rAthena master branch"
    repo: https://github.com/rathena/rathena.git
    branch: master
    path: db
    enabled: true
    
  - name: custom
    description: "Custom modified database"
    repo: https://github.com/your-org/custom-rathena-db.git
    branch: main
    path: db
    enabled: false
```

**Fields:**
- `name`: Unique identifier for the database variant
- `description`: Human-readable description
- `repo`: Git repository URL
- `branch`: Branch to checkout
- `path`: Path to database files within repository
- `enabled`: Whether to include in automatic releases

**Build Matrix:**
```yaml
build_matrix:
  platforms:
    - goos: linux
      goarch: amd64
    - goos: darwin
      goarch: arm64
  
  databases: all  # or: [official, custom]
```

---

## Release Process

### Automatic Release (Recommended)

1. **Update Version**:
   ```bash
   # Update version in code if needed
   vim cmd/gokorecalc/version/version.go
   ```

2. **Create and Push Tag**:
   ```bash
   git tag -a v1.0.1 -m "Release v1.0.1: Bug fixes and improvements"
   git push origin v1.0.1
   ```

3. **Workflow Runs Automatically**:
   - Checks out latest rAthena database
   - Builds for all platforms
   - Creates release packages
   - Publishes to GitHub Releases

4. **Download Artifacts**:
   ```
   https://github.com/lenaxia/goKoreCalcSDK/releases/tag/v1.0.1
   ```

### Manual Release (Custom Databases)

1. **Configure Databases**:
   Edit `.github/database-sources.yml` and enable desired variants

2. **Trigger Workflow**:
   ```bash
   gh workflow run release-multi-db.yml \
     --ref master \
     -f tag_name=v1.0.1 \
     -f databases=official,hercules,custom
   ```

3. **Monitor Progress**:
   ```bash
   gh run list --workflow=release-multi-db.yml
   gh run watch <run-id>
   ```

---

## Release Artifacts

Each release includes:

### Binary Packages

**Format**: `gokorecalc-{version}-{os}-{arch}-{db_variant}.{ext}`

**Example**:
```
gokorecalc-v1.0.0-linux-amd64-official.tar.gz
gokorecalc-v1.0.0-darwin-arm64-official.tar.gz
gokorecalc-v1.0.0-windows-amd64-official.zip
```

**Contents**:
- Binary executable (`gokorecalc` or `gokorecalc.exe`)
- Bundled database (`db/` directory)
- `README.md` - Main documentation
- `QUICKSTART.txt` - Quick start guide
- `LICENSE` - License file
- `database-info.json` - Database metadata

### Checksums

Each package includes a SHA256 checksum:
```
gokorecalc-v1.0.0-linux-amd64-official.tar.gz.sha256
```

**Verify**:
```bash
sha256sum -c gokorecalc-v1.0.0-linux-amd64-official.tar.gz.sha256
```

---

## Adding Custom Databases

### Option 1: Add to Configuration

1. **Edit configuration**:
   ```yaml
   # .github/database-sources.yml
   databases:
     - name: mydb
       description: "My custom database"
       repo: https://github.com/myorg/mydb.git
       branch: main
       path: db
       enabled: true
   ```

2. **Push changes**:
   ```bash
   git add .github/database-sources.yml
   git commit -m "Add custom database source"
   git push
   ```

3. **Create release**:
   ```bash
   git tag -a v1.0.1 -m "Release with custom DB"
   git push origin v1.0.1
   ```

### Option 2: One-off Release

Trigger manual workflow with custom parameters:
```bash
gh workflow run release-multi-db.yml \
  -f tag_name=v1.0.1-custom \
  -f databases=official,mydb
```

---

## Environment Variables

### Required

None - workflow runs without additional configuration

### Optional

**GitHub Secrets** (for advanced features):

```bash
# Docker Hub credentials (for Docker releases)
DOCKER_USERNAME=your-username
DOCKER_PASSWORD=your-token

# Codecov token (for coverage reports)
CODECOV_TOKEN=your-token
```

**Set via**:
```bash
gh secret set DOCKER_USERNAME --body "username"
gh secret set DOCKER_PASSWORD --body "token"
```

---

## Troubleshooting

### Build Fails

**Check logs**:
```bash
gh run list --workflow=release.yml --limit 5
gh run view <run-id> --log
```

**Common issues**:
- Go version mismatch → Update `GO_VERSION` in workflow
- Test failures → Fix tests before tagging
- Database checkout fails → Verify rAthena repo is accessible

### Database Not Bundled

**Verify database archive**:
```bash
# Download and check artifact
gh run download <run-id> --name databases
tar -tzf rathena-db-official.tar.gz
```

**Check configuration**:
- Verify `path` in `database-sources.yml` is correct
- Ensure database repo is public or credentials are configured

### Release Not Created

**Common causes**:
- Tag doesn't match `v*.*.*` pattern
- `GITHUB_TOKEN` lacks permissions
- Release draft not converted to published

**Fix**:
```bash
# Re-tag correctly
git tag -d v1.0.0
git tag -a v1.0.0 -m "Release v1.0.0"
git push --force origin v1.0.0
```

---

## Performance

### Build Times

| Job | Duration | Notes |
|-----|----------|-------|
| Test | ~2-3 min | Runs 1,317+ tests |
| Build (single platform) | ~1 min | Per OS/arch combo |
| Database checkout | ~30 sec | rAthena clone |
| Package creation | ~10 sec | Per package |

**Total release time**: ~15-20 minutes for full multi-platform release

### Optimization

**Cache**:
- Go modules cached per workflow
- Build cache enabled (`cache: true`)

**Parallel execution**:
- Platforms build in parallel
- Database variants build in parallel

---

## Security

### Best Practices

1. **Verify checksums** before using releases
2. **Pin workflow versions** (`actions/checkout@v4`)
3. **Use minimal permissions** for `GITHUB_TOKEN`
4. **Scan dependencies** with `go mod verify`

### Secrets Management

Never commit:
- API tokens
- Docker credentials
- Private repository URLs

Use GitHub Secrets instead.

---

## Examples

### Create Standard Release

```bash
# Tag and push
git tag -a v1.1.0 -m "Release v1.1.0: Add Epic 8 features"
git push origin v1.1.0

# Workflow runs automatically
# Check status
gh run list --workflow=release.yml
```

### Create Multi-DB Release

```bash
# Manual trigger with specific databases
gh workflow run release-multi-db.yml \
  -f tag_name=v1.1.0 \
  -f databases=official,hercules

# Or let automatic trigger handle it (uses enabled databases from config)
git tag -a v1.1.0 -m "Release v1.1.0"
git push origin v1.1.0
```

### Test Build Locally

```bash
# Simulate CI build
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0

go build -ldflags="-s -w" -o gokorecalc ./cmd/gokorecalc

# Verify
./gokorecalc --version
```

---

## Maintenance

### Update Go Version

```yaml
# .github/workflows/*.yml
env:
  GO_VERSION: '1.22'  # Update here
```

### Update rAthena Source

```yaml
# .github/database-sources.yml
databases:
  - name: official
    branch: master  # or specific tag/commit
```

### Add New Platform

```yaml
# .github/database-sources.yml
build_matrix:
  platforms:
    - goos: freebsd  # New platform
      goarch: amd64
```

---

## References

- **GitHub Actions**: https://docs.github.com/en/actions
- **Go Build**: https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies
- **rAthena**: https://github.com/rathena/rathena
- **Release Management**: https://github.com/softprops/action-gh-release

---

**Last Updated**: 2026-01-25  
**Version**: 1.0.0

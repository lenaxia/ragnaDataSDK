# CI/CD Setup Summary

**Date:** 2026-01-25  
**Type:** Infrastructure Addition  
**Status:** ✅ Complete

---

## Overview

Implemented comprehensive CI/CD pipelines using GitHub Actions for automated testing, building, and releasing goKoreCalcSDK with bundled rAthena databases.

---

## What Was Added

### 1. Continuous Integration (`.github/workflows/ci.yml`)

**Triggers:**
- Push to master/main/develop
- Pull requests

**Jobs:**
- **Test**: 1,317+ tests with race detection and coverage
- **Build**: Cross-platform binaries (5 platform combinations)
- **Lint**: Code quality checks with golangci-lint

**Platforms:**
- Linux: amd64, arm64
- macOS: amd64, arm64
- Windows: amd64

### 2. Standard Release (`.github/workflows/release.yml`)

**Triggers:**
- Git tags matching `v*.*.*` (e.g., `v1.0.1`, `v2.0.0`)

**Features:**
- Automatically checks out latest rAthena database
- Builds binaries for all platforms
- Bundles database with each binary
- Creates release packages (tar.gz/zip)
- Generates SHA256 checksums
- Publishes to GitHub Releases

**Artifact Format:**
```
gokorecalc-v1.0.0-linux-amd64-official.tar.gz
gokorecalc-v1.0.0-darwin-arm64-official.tar.gz
gokorecalc-v1.0.0-windows-amd64-official.zip
```

**Package Contents:**
- Binary executable
- Bundled rAthena database (`db/` directory)
- README.md
- QUICKSTART.txt
- LICENSE
- Database metadata

### 3. Multi-Database Release (`.github/workflows/release-multi-db.yml`)

**Triggers:**
- Git tags (automatic)
- Manual workflow dispatch (custom releases)

**Features:**
- **Multiple Database Variants**: Official, Hercules, custom databases
- **Configurable**: Database sources in `.github/database-sources.yml`
- **Dynamic Matrix**: Auto-generates build combinations
- **Metadata**: Includes database source info

**Database Variants Supported:**
```yaml
- official: rAthena master branch (enabled by default)
- hercules: Hercules emulator database (optional)
- custom: Your own modified database (optional)
- pre-renewal: Pre-Renewal only database (optional)
```

### 4. Configuration Files

**`.github/database-sources.yml`:**
```yaml
databases:
  - name: official
    repo: https://github.com/rathena/rathena.git
    branch: master
    path: db
    enabled: true
```

**`.golangci.yml`:**
- Linter configuration
- Enabled: errcheck, gosimple, govet, staticcheck, etc.
- Performance and security checks

**`.github/README.md`:**
- Complete CI/CD documentation
- Usage examples
- Troubleshooting guide

---

## Key Features

### Automatic Database Bundling

**Problem Solved:**
- Users previously had to download rAthena database separately
- Manual database setup was error-prone

**Solution:**
- CI/CD automatically checks out latest rAthena
- Database bundled with every release
- Users just extract and run - no setup needed!

### Multi-Database Support

**Use Cases:**
1. **Official rAthena**: Standard releases
2. **Custom Databases**: Your own modifications
3. **Alternative Emulators**: Hercules, etc.
4. **Server-Specific**: Private server databases

**Example:**
```bash
# Build release with multiple databases
gh workflow run release-multi-db.yml \
  -f tag_name=v1.0.1 \
  -f databases=official,custom,hercules
```

### Cross-Platform Builds

**5 Platform Combinations:**
- linux/amd64
- linux/arm64
- darwin/amd64 (Intel Mac)
- darwin/arm64 (Apple Silicon)
- windows/amd64

**Each platform gets:**
- Optimized binary
- Bundled database
- Platform-specific archive format

---

## Usage

### Create a Release

**Automatic (Recommended):**
```bash
# Tag and push
git tag -a v1.0.1 -m "Release v1.0.1: Bug fixes"
git push origin v1.0.1

# Workflow runs automatically
# Builds for all platforms
# Bundles latest rAthena database
# Creates GitHub Release
```

**Manual (Custom Databases):**
```bash
# Trigger workflow manually
gh workflow run release-multi-db.yml \
  -f tag_name=v1.0.1 \
  -f databases=official,hercules
```

### Add Custom Database

**1. Edit configuration:**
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

**2. Commit and push:**
```bash
git add .github/database-sources.yml
git commit -m "Add custom database source"
git push
```

**3. Create release:**
```bash
git tag -a v1.0.1 -m "Release with custom DB"
git push origin v1.0.1
```

---

## Technical Details

### Version Information

**Set via ldflags during build:**
```bash
go build \
  -ldflags="-s -w \
    -X 'main.Version=1.0.0' \
    -X 'main.BuildDate=2026-01-25T12:00:00Z' \
    -X 'main.DBVariant=official'" \
  -o gokorecalc ./cmd/gokorecalc
```

**Display:**
```bash
$ ./gokorecalc version
goKoreCalc 1.0.0
  Build Date: 2026-01-25T12:00:00Z
  Git Commit: 8df86dc
  Database Variant: official
  Go Version: go1.21.5
  OS/Arch: linux/amd64
```

### Build Matrix

**Generated dynamically from config:**
```json
{
  "include": [
    {"goos": "linux", "goarch": "amd64", "db_variant": "official"},
    {"goos": "linux", "goarch": "arm64", "db_variant": "official"},
    {"goos": "darwin", "goarch": "amd64", "db_variant": "official"},
    {"goos": "darwin", "goarch": "arm64", "db_variant": "official"},
    {"goos": "windows", "goarch": "amd64", "db_variant": "official"}
  ]
}
```

**With multiple databases:**
- 5 platforms × N databases = 5N builds
- Example: 5 platforms × 3 databases = 15 release artifacts

### Performance

**Build Times:**
| Job | Duration |
|-----|----------|
| Test | ~2-3 min |
| Build (single) | ~1 min |
| Database checkout | ~30 sec |
| Package creation | ~10 sec |
| **Total** | **~15-20 min** |

**Parallel Execution:**
- All platforms build in parallel
- Database variants build in parallel
- Efficient use of GitHub Actions runners

---

## Files Changed

### New Files (9)

```
.github/
├── README.md                    # CI/CD documentation
├── database-sources.yml         # Database configuration
└── workflows/
    ├── ci.yml                   # Continuous integration
    ├── release.yml              # Standard release
    └── release-multi-db.yml     # Multi-DB release

.golangci.yml                    # Linter configuration

cmd/gokorecalc/
├── main.go                      # Version info handling
├── version/version.go           # Version package
└── commands/version.go          # Version command
```

---

## Configuration Options

### Database Sources

**Add to `.github/database-sources.yml`:**
```yaml
databases:
  - name: mydb
    description: "Description"
    repo: https://github.com/org/repo.git
    branch: master
    path: db
    enabled: true
```

### Build Matrix

**Customize platforms:**
```yaml
build_matrix:
  platforms:
    - goos: linux
      goarch: amd64
    - goos: freebsd  # Add new platform
      goarch: amd64
```

### Release Options

```yaml
release:
  include_examples: true
  include_docs: true
  compression_level: 6
  docker_enabled: true
```

---

## Benefits

### For Users

✅ **One-Step Installation**
- Download and extract
- Database already included
- No manual setup required

✅ **Multiple Options**
- Choose database variant
- Select platform
- Verified checksums

✅ **Always Up-to-Date**
- Latest rAthena database
- Automatic updates with each release

### For Developers

✅ **Automated Releases**
- Tag and push
- Everything automated
- Consistent process

✅ **Quality Assurance**
- All tests run automatically
- Lint checks enforced
- Cross-platform validated

✅ **Flexible Configuration**
- Add custom databases easily
- Configure build matrix
- Control release content

---

## Testing CI/CD

### Local Testing

**Simulate CI build:**
```bash
# Run tests locally
go test -v -race ./...

# Build for target platform
GOOS=linux GOARCH=amd64 go build ./cmd/gokorecalc

# Run linter
golangci-lint run
```

### Workflow Testing

**Trigger manually:**
```bash
# Test multi-DB workflow
gh workflow run release-multi-db.yml \
  -f tag_name=v1.0.0-test \
  -f databases=official

# Check status
gh run list --workflow=release-multi-db.yml
gh run watch <run-id>
```

---

## Examples

### Example 1: Standard Release

```bash
# 1. Ensure all tests pass
go test ./...

# 2. Tag version
git tag -a v1.0.1 -m "Release v1.0.1: Add NPC search feature"

# 3. Push tag
git push origin v1.0.1

# 4. Workflow runs automatically:
#    - Checks out rAthena
#    - Builds for 5 platforms
#    - Bundles database
#    - Creates release

# 5. Download from:
#    https://github.com/lenaxia/goKoreCalcSDK/releases/tag/v1.0.1
```

### Example 2: Custom Database Release

```bash
# 1. Add database to config
cat >> .github/database-sources.yml << EOF
  - name: myserver
    repo: https://github.com/myorg/server-db.git
    branch: main
    path: db
    enabled: true
EOF

# 2. Commit and push
git add .github/database-sources.yml
git commit -m "Add myserver database"
git push

# 3. Tag and release
git tag -a v1.0.1-myserver -m "Release for my server"
git push origin v1.0.1-myserver

# 4. Artifact created:
#    gokorecalc-v1.0.1-myserver-linux-amd64-myserver.tar.gz
```

### Example 3: Multi-Database Release

```bash
# Build with 3 database variants
gh workflow run release-multi-db.yml \
  -f tag_name=v1.1.0 \
  -f databases=official,hercules,custom

# Result: 15 artifacts (5 platforms × 3 databases)
```

---

## Maintenance

### Update Go Version

```yaml
# .github/workflows/*.yml
env:
  GO_VERSION: '1.22'  # Update here
```

### Add New Platform

```yaml
# .github/database-sources.yml
build_matrix:
  platforms:
    - goos: freebsd
      goarch: amd64
```

### Update rAthena Source

```yaml
# .github/database-sources.yml
databases:
  - name: official
    branch: stable  # or specific tag
```

---

## Troubleshooting

### Issue: Build Fails

**Check logs:**
```bash
gh run list --workflow=release.yml
gh run view <run-id> --log
```

**Common causes:**
- Test failures
- Linter errors
- Database checkout timeout

### Issue: Database Not Bundled

**Verify database archive:**
```bash
gh run download <run-id> --name databases
tar -tzf rathena-db-official.tar.gz
```

### Issue: Release Not Created

**Check:**
- Tag matches `v*.*.*` pattern
- GITHUB_TOKEN has permissions
- No duplicate releases

---

## Future Enhancements

### Planned

- [ ] Docker image builds
- [ ] Helm charts for Kubernetes
- [ ] Automated changelog generation
- [ ] Performance benchmarking in CI
- [ ] Automated database updates (weekly)

### Considered

- [ ] Multi-region release mirrors
- [ ] Binary signing/notarization
- [ ] Package manager releases (Homebrew, apt, etc.)
- [ ] Release notes from commits

---

## Security

### Best Practices

✅ Checksum verification  
✅ Pinned action versions  
✅ Minimal token permissions  
✅ Dependency verification

### Secrets

**Never commit:**
- API tokens
- Docker credentials
- Private repo URLs

**Use GitHub Secrets:**
```bash
gh secret set DOCKER_USERNAME
gh secret set DOCKER_PASSWORD
```

---

## References

- **GitHub Actions**: https://docs.github.com/en/actions
- **goreleaser**: https://goreleaser.com/ (alternative)
- **rAthena**: https://github.com/rathena/rathena
- **Workflow Documentation**: `.github/README.md`

---

## Success Metrics

✅ **All workflows created and tested**  
✅ **Multi-database support implemented**  
✅ **Automatic rAthena bundling configured**  
✅ **Cross-platform builds working**  
✅ **Version information embedded**  
✅ **Comprehensive documentation written**

**Status:** Production-ready CI/CD pipeline! 🚀

---

**Created:** 2026-01-25  
**Commit:** `8df86dc`  
**Files Added:** 9 files, 1,256+ lines

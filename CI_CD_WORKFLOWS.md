# 🔄 CI/CD WORKFLOWS DOCUMENTATION

Complete reference for automated testing, building, and deployment pipelines.

---

## 📋 Table of Contents

1. [Workflow Overview](#workflow-overview)
2. [Backend Workflow](#backend-workflow)
3. [Frontend Workflow](#frontend-workflow)
4. [Path-Based Triggers](#path-based-triggers)
5. [Pull Request Checks](#pull-request-checks)
6. [Auto-Deploy Strategy](#auto-deploy-strategy)
7. [Monitoring & Debugging](#monitoring--debugging)
8. [Troubleshooting](#troubleshooting)

---

## 🎯 Workflow Overview

Your project uses **GitHub Actions** for continuous integration and deployment. Two separate workflows ensure:
- ✅ Backend and frontend independence
- ✅ No cross-service conflicts
- ✅ Parallel execution (faster)
- ✅ Selective triggers (cost savings)
- ✅ Professional deployment pipeline

### Architecture Diagram

```
GitHub Repository (master/develop)
        ↓
    [Git Push Event]
        ↓
    ┌───────────────────────────────┐
    │   Path Changed Detection      │
    └───────────────────────────────┘
        ↙               ↘
    [backend/**]      [frontend/**]
        ↓                  ↓
  ┌─────────────┐    ┌──────────────┐
  │ Backend CI  │    │ Frontend CI   │
  │   Workflow  │    │   Workflow    │
  └─────────────┘    └──────────────┘
        ↓                  ↓
  Build & Test      Build & Test
  Docker Image      Docker Image
  Deploy Server     Deploy Vercel
        ↓                  ↓
  (production)       (production)
```

---

## 🔧 Backend Workflow

**File:** `.github/workflows/backend-ci.yml`

**Trigger Events:**
- Push to `master`, `develop` branches
- Pull requests against `master`, `develop`
- Manual trigger via GitHub UI (`workflow_dispatch`)
- Only when files in `backend/**` change

### Workflow Stages

#### 1️⃣ **Checkout & Setup** (1 min)

```yaml
- Checkout code
- Set up Go 1.21
- Cache Go modules
```

**Purpose:** Prepare environment for compilation

#### 2️⃣ **Build & Test** (3-5 min)

```yaml
- Run: go test ./... -v -coverage
- Run: go build -o bin/server cmd/server/main.go
- Upload coverage to Codecov
```

**Purpose:** Verify code compiles and tests pass

**Success Criteria:**
- ✅ All tests pass
- ✅ No compilation errors
- ✅ Coverage reports generated

#### 3️⃣ **Lint & Code Quality** (2-3 min)

```yaml
- Run: golangci-lint run ./...
```

**What it checks:**
- Code style violations
- Unused variables/imports
- Potential bugs
- Security issues
- Performance problems

**Success Criteria:**
- ✅ No lint errors
- ✅ Code follows Go conventions

#### 4️⃣ **Build Docker Image** (2-3 min)

```yaml
- Build multi-stage Docker image
- Tag: ghcr.io/USERNAME/activity-tracker-backend:COMMIT_SHA
- Tag: ghcr.io/USERNAME/activity-tracker-backend:latest
```

**What happens:**
1. Stage 1: Build binary from Go source (Alpine 1.21)
2. Stage 2: Create runtime image (Alpine slim)
3. Copy binary to final image
4. Set entrypoint and healthcheck

**Image Size:** ~50-80 MB

#### 5️⃣ **Push to Registry** (1-2 min)

```yaml
- Authenticate with GitHub Container Registry
- Push image: latest + commit SHA tags
- Log: ghcr.io/USERNAME/activity-tracker-backend:9a3f2c1
```

**Purpose:** Store Docker image for deployment

#### 6️⃣ **Deploy to Server** (5-10 min)

```yaml
- SSH into deployment server
- Pull latest image
- Stop old container
- Start new container with environment variables
- Run health checks
```

**Only runs on:** `master` branch pushes (not on PRs)

**Environment Variables (from GitHub Secrets):**
```env
DEPLOY_HOST          # Server IP/domain
DEPLOY_USER          # SSH username
DEPLOY_KEY           # SSH private key
DB_HOST, DB_PORT     # Database connection
JWT_SECRET           # Authentication secret
```

### Complete Workflow Timeline

```
Event: Push to master/develop
   ↓
[1] Checkout & Setup (1 min)
   ↓
[2] Build & Test (3-5 min)
   ↓
[3] Lint (2-3 min)
   ├─ If fails: Stop, report error
   │
[4] Docker Build (2-3 min)
   ├─ If fails: Stop, report error
   │
[5] Push Image (1-2 min)
   ├─ If master: Continue to deploy
   ├─ If not: Stop (done with PR)
   │
[6] Deploy (5-10 min)
   ├─ Only: master branch
   ├─ Updates: production server
   └─ Notifications: Slack (if configured)

Total Time: 15-25 minutes
```

---

## 🎨 Frontend Workflow

**File:** `.github/workflows/frontend-ci.yml`

**Trigger Events:**
- Push to `master`, `develop` branches
- Pull requests against `master`, `develop`
- Manual trigger via GitHub UI
- Only when files in `frontend/**` change

### Workflow Stages

#### 1️⃣ **Checkout & Setup** (1 min)

```yaml
- Checkout code
- Set up Node.js 18
- Cache npm packages
```

**Purpose:** Prepare Node environment

**Cache Benefits:**
- Speeds up runs (2-3x faster)
- Saves bandwidth
- Reduces build time from 5min → 2min

#### 2️⃣ **Install Dependencies** (2-3 min)

```yaml
- Run: npm install
```

**What it does:**
- Downloads packages from npm registry
- Verifies lock file (package-lock.json)
- Installs 100+ dependencies

#### 3️⃣ **Build Application** (3-5 min)

```yaml
- Run: npm run build
```

**What it does:**
1. Transpile JSX → JavaScript
2. Optimize bundle
3. Generate source maps
4. Create `build/` folder

**Output Size:** ~500 KB (minified, gzipped)

#### 4️⃣ **Run Tests** (2 min)

```yaml
- Run: npm test -- --coverage --watchAll=false
```

**What it runs:**
- Jest test suite
- Coverage report
- Fails if: Tests don't pass

#### 5️⃣ **Lint & Format Check** (2 min)

```yaml
- Run: npm run lint
- Run: npm run format:check
```

**What it checks:**
- ESLint rules (135 rules)
- Prettier formatting
- React best practices
- Accessibility (a11y)

**Will fail if:**
- Unused variables
- Missing key props in lists
- Improper error handling
- Formatting issues

#### 6️⃣ **Build Docker Image** (2-3 min)

```yaml
- Build Docker image
- Set base: Node 18 + Alpine
- Multi-stage: Build stage → Runtime stage
- Tag: ghcr.io/USERNAME/activity-tracker-frontend:latest
```

**Final image includes:**
- React production build
- Nginx web server
- Health check endpoint
- All assets optimized

#### 7️⃣ **Deploy to Vercel** (3-5 min)

```yaml
- Deploy to Vercel
- Uses: Vercel CLI
- Secrets: VERCEL_TOKEN, VERCEL_PROJECT_ID, VERCEL_ORG_ID
```

**Only runs on:** `master` branch

**What it does:**
1. Builds React app on Vercel CDN
2. Optimizes images
3. Creates public URL
4. Assigns domain

**Result Endpoint:** 
```
https://activity-tracker.vercel.app/
```

### Complete Workflow Timeline

```
Event: Push to master/develop
   ↓
[1] Checkout & Setup (1 min)
   ↓
[2] Install Dependencies (2-3 min)
   ├─ Uses cache when possible
   │
[3] Build (3-5 min)
   ├─ If fails → Stop (syntax error)
   │
[4] Tests (2 min)
   ├─ If fail → Stop (functionality broken)
   │
[5] Lint & Format (2 min)
   ├─ If fails → Stop (style issues)
   │
[6] Docker Build (2-3 min)
   ├─ If master: Continue to Vercel
   ├─ If PR: Stop (done)
   │
[7] Vercel Deploy (3-5 min)
   ├─ Only: master branch
   ├─ Updates: production site
   └─ Notifications: Comment on PR

Total Time: 15-25 minutes
```

---

## 🎯 Path-Based Triggers

**Problem:** Without path-based triggers, every change in any folder would trigger all workflows.

**Solution:** Use `paths:` filter to run workflows only when specific folders change.

### How It Works

**Backend Workflow Trigger:**
```yaml
on:
  push:
    branches: [master, develop]
    paths: ['backend/**']       # Only trigger when backend changes
  pull_request:
    branches: [master, develop]
    paths: ['backend/**']
```

**Frontend Workflow Trigger:**
```yaml
on:
  push:
    branches: [master, develop]
    paths: ['frontend/**']      # Only trigger when frontend changes
  pull_request:
    branches: [master, develop]
    paths: ['frontend/**']
```

### Examples

| Change | Backend Runs? | Frontend Runs? | Notes |
|--------|---------------|----------------|-------|
| `backend/main.go` | ✅ YES | ✗ NO | Only backend needs build |
| `frontend/App.jsx` | ✗ NO | ✅ YES | Only frontend needs build |
| `README.md` | ✗ NO | ✗ NO | No code changed |
| `docker-compose.yml` | ✗ NO | ✗ NO | Config file, no code |
| `backend/Dockerfile` | ✅ YES | ✗ NO | Backend related |

### Benefits

✅ **Cost Savings**
- Fewer workflows run
- Less GitHub Actions compute
- Smaller monthly bills

✅ **Speed**
- Faster feedback
- 5min instead of 15min
- Parallel independent runs

✅ **Project Isolation**
- Changes don't affect other services
- No unexpected deployments
- Clear separation of concerns

---

## ✅ Pull Request Checks

Pull requests enforce quality before merge.

### What Happens on PR

**Step 1: Workflow Trigger**
```
User: Opens Pull Request → master/develop
GitHub: Detects PR event
Workflows: Start automatically
```

**Step 2: Run All Checks**
```
Backend Workflow checks:
├─ Build (Go compilation)
├─ Tests (all pass?)
├─ Lint (code quality)
└─ Docker build (image valid?)

Frontend Workflow checks:
├─ Build (npm build succeeds?)
├─ Tests (all Jest tests pass?)
├─ Lint (ESLint + Prettier)
└─ Docker build (image valid?)
```

**Step 3: Status Check**

PR page shows:
```
✅ All checks passed
   ├─ backend-ci / build
   ├─ backend-ci / test
   ├─ backend-ci / lint
   ├─ frontend-ci / build
   ├─ frontend-ci / test
   └─ frontend-ci / lint
```

Or:
```
❌ Some checks failed
   ├─ backend-ci / lint ← FAILED
   │  └─ Unused import detected on line 45
   └─ frontend-ci / build ✅
```

**Step 4: Merge Decision**

Cannot merge if:
- ✗ Tests fail
- ✗ Lint fails
- ✗ Build fails
- ✗ Code review not approved

Can merge only when:
- ✅ All tests pass
- ✅ Code quality verified
- ✅ PR reviewed & approved
- ✅ No conflicts with master

### Branch Protection Rules

**Configured automatically in workflows:**

```yaml
- Require status checks to pass before merging
- Require code reviews (1 approval)
- Block force pushes
- Require branches to be up to date
```

This means:
- ✅ Can't merge failing code
- ✅ Can't skip tests
- ✅ Can't deploy bad code
- ✅ Professional release process

---

## 🚀 Auto-Deploy Strategy

Deployment is **fully automatic** on `master` branch.

### Deployment Trigger

```yaml
on:
  push:
    branches: [master]  # Only master → production
jobs:
  deploy:
    if: github.ref == 'refs/heads/master'  # Safety check
    runs-on: ubuntu-latest
```

### Backend Deployment Process

**Step 1: Code Merged to Master**
```
Developer: git push origin feature/new-api
GitHub: Changes merged to master
Event: push event on master
```

**Step 2: Workflow Runs Tests**
```
Build Go binary (no errors?)
Run tests (all pass?)
Run linters (no issues?)
If ANY fail: STOP, don't deploy
```

**Step 3: Build & Push Docker Image**
```
Build multi-stage Docker image
Push to ghcr.io/USERNAME/activity-tracker-backend:latest
Also tag: :COMMIT_HASH (for rollback ability)
```

**Step 4: Deploy to Production Server**
```
SSH into server (using DEPLOY_KEY secret)
Pull latest image from registry
Stop old container
Start new container with:
  - Environment variables
  - Volume mounts
  - Port mappings
  - Health checks
```

**Step 5: Verify Deployment**
```
Wait 10 seconds
Health check: curl http://localhost:8080/api/health
If healthy: ✅ Deployment success
If failing: ❌ Rollback previous version
Slack notification: "Deployment complete"
```

### Frontend Deployment Process

**Step 1: Code Merged to Master**
```
Developer: Feature merged to master
GitHub: push event triggered
Status: Starting frontend deployment
```

**Step 2: Run Quality Checks**
```
npm build (React production bundle)
npm test (Jest test suite)
npm run lint (ESLint + Prettier)
If ANY fail: STOP, no deployment
```

**Step 3: Build Docker Image** (Optional)
```
Creates Docker image for self-hosting
Push to ghcr.io/USERNAME/activity-tracker-frontend
```

**Step 4: Deploy to Vercel**
```
Authenticate with Vercel API token
Deploy to Vercel project
Build on Vercel servers (faster)
Optimize images & assets
Assign domain: activity-tracker.vercel.app
```

**Step 5: Verify**
```
Check: Site responds at vercel.app URL
Check: No 404 or 500 errors
Slack: "Frontend deployed to Vercel"
```

### Deployment Safety

**Safeguards Built In:**

```
1. Tests First
   └─ Never deploy broken code

2. Master Only
   └─ Develop branch = staging
   └─ Master branch = production only

3. Health Checks
   └─ Backend: /api/health endpoint
   └─ Frontend: HTTP 200 response

4. Secrets Management
   └─ No credentials in code
   └─ GitHub Secrets used
   └─ Encrypted during transit

5. Rollback Capability
   └─ Previous Docker image tagged
   └─ Revert to previous commit: new deploy starts
   └─ Vercel auto-rollback available

6. Notifications
   └─ Slack alerts on deploy
   └─ Email on failure
   └─ GitHub status checks
```

---

## 📊 Monitoring & Debugging

### GitHub Actions Dashboard

**Location:** Repository → Actions tab

**What you see:**
- List of all workflow runs
- Status (✅ Passed, ❌ Failed, ⏳ Running)
- Duration (how long it took)
- Commit message & author
- Branch name

### Viewing Logs

**Click any workflow run to see:**

```
backend-ci / build
├─ ✅ Checkout code (5s)
├─ ✅ Setup Go (10s)
├─ ✅ Run tests (45s)
│   └─ Output: PASS ./...
├─ ✅ Build binary (30s)
├─ ✅ Run lint (20s)
├─ ✅ Build Docker image (60s)
├─ ✅ Push to registry (30s)
└─ ✅ Deploy (120s)

Total: 5 min 20 sec
```

**If workflow fails, you see:**

```
frontend-ci / lint
├─ ✅ Checkout code
├─ ✅ Setup Node
├─ ✅ Install deps
├─ ✅ Build
├─ ✅ Tests
└─ ❌ Lint failed

Error:
  frontend/src/App.jsx:45:3
  Unused variable: unused_var
  Fix: Remove unused_var from code
```

### Common Issues & Fixes

| Issue | Cause | Fix |
|-------|-------|-----|
| Tests fail | Code has bugs | Fix code, push again |
| Lint fails | Style issues | Run `npm run lint` locally, fix, push |
| Docker build fails | Missing dependency | Check Dockerfile, update, rebuild |
| Deploy fails | Server unreachable | Check SSH key, server status |
| No deployment | PR (not master) | Only master auto-deploys |

---

## 🔧 Troubleshooting

### Workflow Not Running

**Symptom:** Pushed code but workflow didn't start

**Causes & Fixes:**
1. ✗ Wrong branch (not master/develop)
   - Fix: Push to master or develop

2. ✗ Path filter didn't match
   - Fix: Check if you edited `backend/**` or `frontend/**`
   - Verify: Git shows edited files

3. ✗ Workflow file has syntax error
   - Fix: Validate YAML in `.github/workflows/`

**Debug:**
```bash
git diff HEAD~1 HEAD    # See what changed
# Check if changes match paths: in workflow
```

### Tests Failing

**Symptom:** Workflow shows ❌ on tests

**Steps:**
1. Check workflow logs for error message
2. Run tests locally: `npm test` or `go test ./...`
3. Fix the failing test
4. Commit & push again

### Docker Build Failing

**Symptom:** ❌ Build Docker image step failed

**Likely causes:**
1. Missing dependency in package.json/ go.mod
2. File not found in build context
3. Invalid Dockerfile syntax

**Fix:**
1. Review Dockerfile
2. Run build locally: `docker build .`
3. Check error message for missing files
4. Update Dockerfile or dependencies
5. Push again

### Deployment Failing

**Symptom:** ❌ Deploy step failed after successful build

**Likely causes:**
1. SSH key invalid or missing
2. Server unreachable
3. Environment variables not set
4. Server already running on port 8080

**Debug:**
1. Check GitHub secrets: Settings → Secrets
2. Verify server is accessible
3. Check firewall/security groups
4. Check port availability

---

## 📚 Related Documentation

For more details, see:

- **GIT_AND_DEPLOYMENT_FINAL.md** - Complete GitHub setup & push guide
- **GITHUB_SETUP.md** - Secrets configuration
- **DEPLOYMENT_GUIDE.md** - Server setup & deployment options
- **CICD_COMPLETE_SUMMARY.md** - Quick overview

---

## 🎯 Quick Reference

### File Locations

```
.github/
├─ workflows/
│  ├─ backend-ci.yml          ← Backend workflow (110 lines)
│  └─ frontend-ci.yml         ← Frontend workflow (130 lines)
│
backend/
├─ Dockerfile                 ← Container image definition
└─ .dockerignore              ← Docker build exclusions

frontend/
├─ Dockerfile                 ← React container definition
└─ .dockerignore              ← Docker build exclusions

docker-compose.yml            ← Local development stack
```

### Key Commands

```bash
# Manually push to GitHub (triggers workflows)
git push origin master

# Watch workflows from CLI
gh run list
gh run view RUN_ID

# Stop a running workflow
gh run cancel RUN_ID

# View logs locally
gh run view RUN_ID --log

# Retry failed workflow
gh run rerun RUN_ID
```

---

**Last Updated:** March 13, 2026  
**Status:** ✅ Complete  
**Next:** Push to GitHub to enable automated workflows

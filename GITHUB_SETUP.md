# 🔐 GitHub & CI/CD Configuration Guide

**Setup for:** GitHub Actions, Secrets, and Deployment

---

## Step 1: Repository Setup on GitHub

### 1.1 Create Repository

```bash
# If starting fresh
gh repo create activity-tracker --public --clone

# If existing
# Go to github.com and create new repository
```

### 1.2 Add Remote (if not already done)

```bash
git remote add origin https://github.com/YOUR_USERNAME/activity-tracker.git
git branch -M master
git push -u origin master
```

### 1.3 Verify Repository

```bash
git remote -v
# Should show:
# origin  https://github.com/YOUR_USERNAME/activity-tracker.git (fetch)
# origin  https://github.com/YOUR_USERNAME/activity-tracker.git (push)
```

---

## Step 2: GitHub Secrets Configuration

These secrets are used by CI/CD pipelines.

### 2.1 Go to Repository Settings

1. On GitHub.com, go to your repository
2. Settings > Secrets and variables > Actions
3. Click "New repository secret"

### 2.2 Add Required Secrets

**For Backend Deployment:**
```
DEPLOY_KEY          → SSH private key for deployment server
DEPLOY_HOST         → Your server IP/domain
DEPLOY_USER         → SSH username (usually 'ubuntu' for AWS/DO)
SLACK_WEBHOOK       → Optional: For notifications
```

**For Frontend Deployment:**
```
VERCEL_TOKEN        → Get from vercel.com/account/tokens
VERCEL_PROJECT_ID   → Get from Vercel project settings
VERCEL_ORG_ID       → Get from Vercel organization settings
SLACK_WEBHOOK       → Optional: For notifications
```

### 2.3 Get Secrets

**Vercel Tokens:**
```bash
# 1. Go to vercel.com/account/tokens
# 2. Create token with full access
# 3. Copy token
# 4. Add to GitHub secrets as: VERCEL_TOKEN
```

**SSH Deploy Key:**
```bash
# 1. Generate key (on your machine)
ssh-keygen -t rsa -b 4096 -f deploy_key -N ""

# 2. Copy private key content
cat deploy_key

# 3. Add to GitHub Secrets as: DEPLOY_KEY

# 4. Add public key to server
# ssh-copy-id -i deploy_key.pub user@server
cat deploy_key.pub >> ~/.ssh/authorized_keys
```

---

## Step 3: GitHub Actions Workflows

Workflows are already configured in `.github/workflows/`:

### 3.1 Backend Pipeline (backend-ci.yml)

**Triggers:** Push to master/main/develop, PRs

**Steps:**
1. ✅ Build Go binary
2. ✅ Run tests
3. ✅ Lint with golangci-lint
4. ✅ Build Docker image
5. ✅ Push to registry
6. ✅ Deploy to server (master only)

**Status:** ✅ Ready to use

### 3.2 Frontend Pipeline (frontend-ci.yml)

**Triggers:** Push to master/main/develop, PRs

**Steps:**
1. ✅ Install dependencies
2. ✅ Run tests
3. ✅ Lint with ESLint
4. ✅ Build React bundle
5. ✅ Build Docker image
6. ✅ Deploy to Vercel (master only)

**Status:** ✅ Ready to use

---

## Step 4: First Time Setup

### 4.1 Enable Actions

On GitHub:
1. Go to Actions tab
2. Click "I understand my workflows, go ahead and enable them"

### 4.2 Add Secrets

Before pushing, add all required secrets:

```bash
gh secret set DEPLOY_KEY --body "$(cat deploy_key)"
gh secret set DEPLOY_HOST --body "your.server.com"
gh secret set DEPLOY_USER --body "ubuntu"
# ... etc for other secrets
```

### 4.3 Commit and Push

```bash
git add .
git commit -m "feat: Add CI/CD pipelines and deployment configuration"
git push origin master
```

### 4.4 Monitor First Action

1. Go to GitHub Actions tab
2. Watch workflow run
3. Check logs for any errors

---

## Step 5: Protect Master Branch (Optional but Recommended)

### 5.1 Branch Protection Rules

On GitHub:
1. Settings > Branches
2. Add rule for `master` branch
3. Enable:
   - ✅ Require pull request reviews (1)
   - ✅ Require status checks to pass
   - ✅ Require branches to be up to date
   - ✅ Include administrators

### 5.2 Set Status Checks

1. Select which CI checks must pass:
   - ✅ build (backend)
   - ✅ lint (backend)
   - ✅ build (frontend)
   - ✅ lint (frontend)

---

## Step 6: Branch Strategy

### 6.1 Recommended Branching Model

```
master (production)
  ↑
  ├── release branches
  │   release/v1.0.0
  │
main (stable)
  ↑
  ├── develop (staging)
  │   ↑
  │   ├── feature/new-feature
  │   ├── bugfix/bug-name
  │   └── hotfix/critical-fix
```

### 6.2 Git Commands

```bash
# Create feature branch
git checkout -b feature/new-feature

# Make changes and commit
git add .
git commit -m "feat: Add new feature"

# Push to GitHub
git push origin feature/new-feature

# Open Pull Request on GitHub
# (CI/CD runs automatically)

# After review, merge to develop
# When ready, merge develop to master
```

---

## Step 7: Environment Configuration

### 7.1 Production Secrets

Store in:
1. **GitHub Actions** - For CI/CD
2. **Deployment Server** - Environment variables
3. **Vercel/Heroku** - Platform secrets

### 7.2 Never Commit

```bash
# These files should be in .gitignore
.env
.env.production
.env.local
*.key
*.pem
```

### 7.3 Share Secrets Securely

Use encrypted storage:
- HashiCorp Vault
- AWS Secrets Manager
- 1Password
- LastPass

---

## Step 8: Monitoring CI/CD

### 8.1 GitHub Actions Dashboard

```bash
# View locally
gh run list
gh run view [RUN_ID]
gh run view [RUN_ID] --log
```

### 8.2 Common Issues

**Issue:** Tests failing
```
Solution: Run tests locally first
npm test  # frontend
go test ./...  # backend
```

**Issue:** Docker build failing
```
Solution: Check Dockerfile syntax
docker build -f backend/Dockerfile ./backend
```

**Issue:** Deployment failing
```
Solution: Check secrets are set and valid
gh secret list
```

---

## Step 9: Notifications

### 9.1 Slack Notifications (Optional)

Create Slack webhook:
1. Go to slack.com
2. Create app or use existing
3. Enable Incoming Webhooks
4. Copy webhook URL
5. Add to GitHub secrets: `SLACK_WEBHOOK`

---

## Checklist for Production

- [ ] Repository created on GitHub
- [ ] Remote added: `git remote -v`
- [ ] All files committed: `git status`
- [ ] Pushed to master: `git log --oneline -5`
- [ ] Workflows file exist: `.github/workflows/*.yml`
- [ ] Secrets configured: `gh secret list`
- [ ] Actions tab shows workflow
- [ ] Master branch protection enabled
- [ ] SSH keys configured for deployment
- [ ] Vercel tokens added (if using Vercel)
- [ ] First action runs successfully

---

## Quick Commands

```bash
# Check git status
git status

# See commits
git log --oneline -10

# Check remotes
git remote -v

# Add all changes
git add .

# Commit
git commit -m "chore: Update configuration"

# Push to master
git push origin master

# View GitHub Actions locally
gh run list
gh run view <RUN_ID>
gh run view <RUN_ID> --log

# Set secret
gh secret set SECRET_NAME --body "value"

# List secrets
gh secret list
```

---

## Troubleshooting

### SSH Keys Not Working

```bash
# Generate new key
ssh-keygen -t ed25519 -f deploy_key -N ""

# Add to server
ssh-copy-id -i deploy_key.pub user@server

# Test connection
ssh -i deploy_key user@server
```

### Docker Registry Access

```bash
# Login to GitHub Container Registry
echo $CR_PAT | docker login ghcr.io -u USERNAME --password-stdin

# Tag image
docker tag myimage ghcr.io/username/myimage:latest

# Push image
docker push ghcr.io/username/myimage:latest
```

### Workflow Not Triggering

```bash
# Check workflow file syntax
# Workflows must be in .github/workflows/ and be valid YAML

# Push triggers only on branches specified
# Check: on.push.branches in workflow file

# Make sure file is on target branch
git branch -a
git log --name-status -1  # Check committed files
```

---

**Ready for production CI/CD!** 🚀

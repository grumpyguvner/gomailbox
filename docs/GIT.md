# Git Workflow Guidelines

## Commit Process

### 1. Pre-commit Check
```bash
git status        # Check untracked files
git diff          # Review changes
git log --oneline -5  # Check commit style
```

**CHECK TO ENSURE THAT NO SECRETS ARE ABOUT TO BE COMMITTED**

### 2. Commit Message Format
```
<type>: <description>

[optional body]
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

### 3. Creating Commits
```bash
# Stage files
git add <files>

# Commit with message
git commit -m "fix: correct authentication token validation"

# Or with body
git commit -m "$(cat <<'EOF'
feat: add user authentication

- Implements JWT-based auth
- Adds login/logout endpoints
EOF
)"
```

### Important
- NEVER update git config
- NEVER use interactive flags (-i)
- DO NOT push unless explicitly requested
- If pre-commit hooks modify files, amend the commit

## Pull Request Creation

### 1. Pre-PR Analysis
```bash
git status                    # Check working directory
git log origin/main..HEAD     # Review commits
git diff origin/main...HEAD   # Review all changes
```

### 2. Create PR
```bash
# Create branch if needed
git checkout -b feature/description

# Push to remote
git push -u origin feature/description

# Create PR with gh CLI
gh pr create --title "Title" --body "$(cat <<'EOF'
## Summary
- Key change 1
- Key change 2

## Test Plan
- [ ] Test step 1
- [ ] Test step 2
EOF
)"
```

## Best Practices

- Make atomic, focused commits
- Write clear commit messages
- Test before committing
- Review changes before pushing
- Keep commits small and logical
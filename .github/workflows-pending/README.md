# Workflows that wait to be turned on

These are the workflows of this repository. They were written in a session whose
access to GitHub may not create workflows, so they sit here until someone with
that right moves them:

```bash
git rm .github/workflows-pending/README.md
git mv .github/workflows-pending .github/workflows
git commit -m "ci: turn on the workflows"
git push
```

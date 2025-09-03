#!/bin/bash
# push-to-github.sh

echo "Pushing project to GitHub..."

# Check if GitHub username is provided
if [ $# -eq 0 ]; then
    echo "Usage: $0 <github-username>"
    echo "Example: $0 yourusername"
    exit 1
fi

GITHUB_USERNAME=$1
REPO_NAME="argo-helm-microservices"

# Add remote origin
echo "Adding remote origin..."
git remote add origin https://github.com/$GITHUB_USERNAME/$REPO_NAME.git

# Rename branch to main
echo "Renaming branch to main..."
git branch -M main

# Push to GitHub
echo "Pushing to GitHub..."
git push -u origin main

echo "Project pushed to https://github.com/$GITHUB_USERNAME/$REPO_NAME"
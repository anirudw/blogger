#!/usr/bin/env bash

# Commit changes
git add .
git commit

# Create annotated tag
git tag -a v0.0.2

git push origin tag v0.0.2

---
title: Changelog
description: Changes in each release.
order: 3
category: Reference
---

## 0.2.3 · December 22, 2026

Replace Claude Sonnet 5.5 with Claude Sonnet 5.6 for Anthropic input token counting.

## 0.2.2 · December 22, 2026

Replace Claude Opus 5.5 with Claude Opus 5.6 for Anthropic input token counting.

## 0.2.1 · December 14, 2026

Replace GPT-6.2 Astra with GPT-6.3 Astra for OpenAI input token counting.

## 0.2.0 · November 30, 2026

Save each provider's API key once in the operating system's credential store with `tokencount auth set`. Counts reuse the key across shell sessions. Environment variables override saved keys for individual runs.

## 0.1.1 · November 30, 2026

Maintenance release of the command-line tool.

## 0.1.0 · November 30, 2026

Count text from files, stdin, and command arguments with 11 models across three providers. Print an integer or JSON.

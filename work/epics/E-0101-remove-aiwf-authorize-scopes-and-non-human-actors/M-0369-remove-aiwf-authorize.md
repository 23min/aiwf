---
id: M-0369
title: Remove aiwf authorize
status: draft
parent: E-0101
depends_on:
    - M-0370
tdd: required
acs:
    - id: AC-1
      title: aiwf authorize is not a command
      status: open
    - id: AC-2
      title: No verb writes the scope or branch trailers
      status: open
    - id: AC-3
      title: trailer-verb-unknown accepts an old authorize commit
      status: open
    - id: AC-4
      title: The commit-msg hook refuses a new authorize commit
      status: open
    - id: AC-5
      title: The legal-workflow spec has no authorize or global rules
      status: open
    - id: AC-6
      title: No shipped skill, help text or doctor advice names aiwf authorize
      status: open
    - id: AC-7
      title: README and the design docs name the removed surface only as history
      status: open
    - id: AC-8
      title: aiwf update removes the aiwf-authorize skill
      status: open
    - id: AC-9
      title: The stress suite passes without authorize
      status: open
    - id: AC-10
      title: The end-to-end specs pass without authorize
      status: open
    - id: AC-11
      title: spec/check_test.py passes with no spec/scope
      status: open
---

## Goal

## Acceptance criteria

### AC-1 — aiwf authorize is not a command

### AC-2 — No verb writes the scope or branch trailers

### AC-3 — trailer-verb-unknown accepts an old authorize commit

### AC-4 — The commit-msg hook refuses a new authorize commit

### AC-5 — The legal-workflow spec has no authorize or global rules

### AC-6 — No shipped skill, help text or doctor advice names aiwf authorize

### AC-7 — README and the design docs name the removed surface only as history

### AC-8 — aiwf update removes the aiwf-authorize skill

### AC-9 — The stress suite passes without authorize

### AC-10 — The end-to-end specs pass without authorize

### AC-11 — spec/check_test.py passes with no spec/scope


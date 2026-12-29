# mails/templates

## Overview

Two string constants with the HTML shell of the system emails. They are parsed and rendered by the parent package, see [mails](../EGM.md).

## Interface

- `Layout` (`layout.go`): the full HTML page with inline CSS. It renders the block named `content`.
- `HTMLBody` (`html_content.go`): defines the `content` block and prints the `HTMLContent` variable.

## Invariants

- The two constants work as a pair: `Layout` calls `{{template "content" .}}`, so a template that defines `content` must be parsed with it.
- The data passed to the template must have an `HTMLContent` field.
- The parent package renders them with `text/template`, which does not escape. The content must already be safe HTML.

## Side Effects

None.

## Verification

- This package has no tests of its own. It is rendered by the tests of the parent package.
- Build: `go build ./mails/templates/...`

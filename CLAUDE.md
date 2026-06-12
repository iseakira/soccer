# Pitch - World Cup Match Story Viewer

## Project Overview
Web app that presents past World Cup matches as illustrated stories (kamishibai) for casual fans.
No images - all visuals are SVG (pitch diagrams, formation charts, player cards with jersey color + number).

## Architecture
- **Go backend** (2 binaries):
  - `cmd/ingest`: CLI that fetches StatsBomb open-data, generates MatchStory JSON (with optional LLM narration)
  - `cmd/server`: REST API serving pre-generated MatchStory JSON
- **Next.js frontend** (`frontend/`): App Router + TypeScript, presentation only
- **LLM**: Claude API, used only at ingest time for narration rephrasing

## Key Commands
```bash
make ingest MATCH=8658       # Ingest single match
make ingest-all              # Ingest all allowlisted matches
make server                  # Run API server (default :8080)
make frontend-dev            # Run Next.js dev server
make frontend-build          # Build Next.js for production
```

## Match Allowlist (MVP)
- 8658: France 4-2 Croatia (2018 Final)
- 7580: France 4-3 Argentina (2018 R16)
- 8650: Belgium 2-1 Brazil (2018 QF)

## Data Sources
- StatsBomb open-data: https://raw.githubusercontent.com/statsbomb/open-data/master/data/
- Player facts: `data/players/*.json` (hand-curated, each fact has source URL)

## Critical Constraints
1. NO images (no photos, broadcast clips, emblems). Visuals = SVG only.
2. NO fabricated facts about real people. LLM only rephrases given facts.
3. Player facts sourced ONLY from `data/players/*.json` with citation URLs.
4. "Data: StatsBomb" attribution on every screen.
5. No live/current data. Allowlisted past matches only.
6. ANTHROPIC_API_KEY from env. Must work without it (template fallback).

## Directory Structure
```
cmd/ingest/          - Ingest CLI
cmd/server/          - API server
internal/statsbomb/  - StatsBomb HTTP client + Go types
internal/model/      - MatchStory shared types
internal/narrator/   - LLM narration (Phase 4)
data/stories/        - Generated MatchStory JSON output
data/players/        - Player fact DB with sources
frontend/            - Next.js app
```

## MatchStory JSON Schema
See internal/model/types.go for the canonical Go type definitions.
Frontend TypeScript types must mirror these exactly.

## Code Style
- Go: standard library preferred, minimal dependencies
- Error handling: return errors, don't panic
- Frontend: TypeScript strict mode, no `any`

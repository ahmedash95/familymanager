# FamilyManager

Self-hosted, desktop-first household document manager built around family members, household assets, nested categories, versioned document entities, and cross-cutting tags.

See [docs/PRD.md](docs/PRD.md) for the full product description, domain model, and phased roadmap.

## Stack

- **Backend**: Laravel for Go (`go.laravel.com`, Go 1.27+)
- **Frontend**: Inertia v3, React 19, TypeScript, Tailwind CSS v4, Vite Plus, shadcn/ui
- **Database**: SQLite (with FTS5 full-text search)
- **OCR**: Local `ocrmypdf` / Tesseract via Laravel Go background queues

## Local Development

Requirements: Go 1.27+, Node.js 22+ (or 26+).

```bash
cp .env.example .env
npm install
npm run dev
```

## Checks

```bash
go test ./...
npm run types:check
npm run build
```

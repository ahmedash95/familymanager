# FamilyManager — Product Requirements Document

FamilyManager is a self-hosted, desktop-first household document manager built around family members, household assets, nested categories, and versioned document entities. This document defines the product scope, domain model, feature requirements, and Laravel Go technical stack for implementation.

Paperless-ngx handles bulk scanning and OCR well, yet its flat document list makes it awkward to answer everyday household questions such as "where is Ahmed's latest passport, his passport photo, and his older renewals?" or "which bills belong to the car and also apply to 2026 taxes?". FamilyManager replaces the flat archive with profile hubs, a nested category tree, logical document entities with version history, and cross-cutting tags, while keeping local OCR search, expiry reminders, and invoice tracking under one Docker deployment.

## Core Domain Model

Every file in FamilyManager belongs to a logical **Document Entity** rather than floating as an isolated PDF. A document entity represents one real-world item (such as "Ahmed's Passport", "2025 Health Insurance Policy", or "Family Car Registration") and groups its active file, older renewals, and companion attachments (such as a passport photo) in one place.

```text
Profile (Member or Asset)
  └── Nested Category (Shared tree, filtered by profile type)
        └── Document Entity (e.g., "Ahmed's Passport")
              ├── Versions & Files (Current, Expired, Superseded, Archived)
              │     └── Structured Fields (Issue/Expiry dates, Invoice fields)
              └── Tags (Many-to-many links across profiles and tag pages; optional version-level tags)
```

### How FamilyManager Differs from Paperless-ngx

| Capability | Paperless-ngx | FamilyManager |
| --- | --- | --- |
| Primary organizing unit | Flat list of individual PDFs | Profiles (members and assets) containing versioned document entities |
| Category hierarchy | Flat document types and storage paths | Unlimited nested categories (e.g., `Identity / Passports`) |
| Document renewals | Separate unrelated files with manual naming | One entity holding `Current`, `Expired`, and `Superseded` versions |
| Multi-page linking | Tags filter one global list | Tags surface a single entity across multiple tag pages and profile views |
| Access model | Multi-user groups and per-object ACLs | Single household owner sees and manages everything; no ACL overhead |
| Life-admin tracking | Generic custom fields | Built-in expiry reminders and structured invoice fields with exports |

## Functional Requirements

### 1. Homepage, Profiles, and Nested Browsing

- **Homepage directory**: Displays cards for every family member (e.g., Ahmed, spouse, children) alongside household assets (e.g., House, Car, Pets), plus dashboard widgets for upcoming expirations, unpaid invoices, and recently added documents.
- **Profile pages**: Opening a profile shows that subject's nested category tree, tag filters, pinned entities (such as Passport or ID), and document list.
- **Multi-profile linking**: Each document entity has one primary profile and can link to secondary profiles so shared records (such as a joint lease across House and two adults) appear under every relevant profile without duplicating files.
- **Shared category tree with profile-type visibility**: One household category tree keeps naming consistent across profiles (e.g., `Finance / Invoices`), while each category can optionally restrict visibility to specific profile types (`Person`, `Property`, `Vehicle`, `Pet`) so vehicle categories stay hidden on a person's profile.

### 2. Document Entities, Version History, and Tags

- **Document entities**: Opening an entity surfaces the active version at the top with quick preview, download, and metadata. Older versions remain stacked chronologically with explicit lifecycle states (`Current`, `Expired`, `Superseded`, `Archived`) and optional companion attachments (such as a passport photo alongside passport scans).
- **Many-to-many tags**: Tagging Ahmed's dental bill with `tax-2026` and `reimbursement` links that single record to Ahmed's profile, the `Health / Dental` category, the `tax-2026` tag page, and the `reimbursement` tag page at once. Editing or replacing a file updates every page where it appears.
- **Entity-level and version-level tags**: Tags attach to the Document Entity by default, with optional version-level tags so year- or packet-specific tags (such as `tax-2026` or `visa-2026`) can target a single renewal or invoice version.

### 3. Single-User Access Model

- FamilyManager uses a single household account with full access to every profile, category, document entity, and setting.
- No roles, per-document visibility rules, sharing dialogs, or ACL tables in v1.
- Supports lightweight local authentication (single configured username and password) or delegating authentication to an existing reverse proxy (such as Authelia, Authentik, or Tailscale).

### 4. Upload, OCR, Full-Text Search, and Suggestions

- **Upload flows**: Desktop-first drag-and-drop (single or multi-file) onto a profile, category, or existing entity (adding a new version or companion file), plus a Quick Inbox queue for triaging uploads later. Responsive mobile web upload and camera capture remain usable for quick scans or looking up a passport photo on the go.
- **Scan from the network printer**: **Scan document** on a profile (new document) or a document (new version) scans from one eSCL (AirScan) network scanner, flatbed or feeder. The server talks to the printer; the browser never does. Pages are previewed, can be added, rescanned or removed, and become one searchable PDF. Nothing becomes a document until the user saves the form; unsaved scans are deleted on cancel or after 24 hours. Printer problems (off, busy, empty feeder, jam, lost connection) are explained in a dialog with a retry that keeps the pages already scanned. The printer's address and scan defaults are set in the app; `SCANNER_URL` only provides the first address.
- **Scan autofill**: The local Ollama model proposes title, description, category, tags, dates and invoice fields for a scan, plus another profile when the document names one. The server only accepts existing profiles, categories and tags, and only dates, amounts and numbers it can find in the scanned text. Filled-in fields are marked, stay editable, and never replace something the user entered. Scanning and saving work without Ollama.
- **Local background OCR**: Uploaded PDFs and images run through a local background OCR worker supporting multiple configurable languages (such as English, German, and Arabic). The worker generates thumbnails, extracts full text into the search index, and optionally produces a text-layered searchable PDF while preserving the original file unchanged.
- **Unified search**: One search bar queries OCR text, entity titles, notes, profile names, nested categories, tags, and invoice fields, with fast filters for profile, category subtree, tag, lifecycle status, and date range.
- **Confirmable filing suggestions**: An optional suggestion step proposes likely profile, category, tags, expiry date, and invoice totals based on OCR text and past patterns. Suggestions always require user confirmation so files are never silently misfiled.

### 5. Expiry Reminders and Invoice Fields

- **Expiry tracking**: Any document version can record an issue date and an expiry date. Expiring items appear on the homepage and profile dashboards sorted by urgency and trigger reminders at configurable lead times (defaulting to 180, 90, and 30 days for identity documents, and 30 and 7 days for contracts and insurance).
- **Notification channels**: In-app alerts plus optional self-hosted delivery via SMTP email or webhooks (such as ntfy or Gotify).
- **Invoice panel**: Any document entity or version can enable optional invoice fields: vendor/issuer, invoice number, invoice date, due date, amount, currency, and payment status (`Unpaid`, `Paid`, `Reimbursed`).
- **Filtered exports**: Filter invoices by profile, tag, date range, or payment status and export any filtered set (e.g., everything tagged `tax-2026`) as a single ZIP containing the original PDFs plus a CSV summary.

## Technical Architecture and Stack

FamilyManager is built as a single-container-friendly modern monolith using the official **Laravel for Go** (`go.laravel.com`, Go 1.27+) framework with **Inertia v3** and **React 19**:

- **Backend**: Laravel for Go on Go's standard `net/http`, using its built-in routing, request validation, ORM and schema migrations, session authentication, background queues, scheduler, and mail/notifications. Compiles into a single Go binary with embedded templates (`//go:embed`). Note: Laravel for Go is currently in pre-1.0 beta (`v0.4.x`), so framework upgrades may require occasional API adjustments.
- **Frontend**: Inertia v3, React 19, TypeScript, Tailwind CSS v4, and Vite Plus (bundled by default in `laravel new --go`). Go handlers return Inertia page props directly to React components without maintaining a separate REST or GraphQL API layer.
- **UI component library**: **shadcn/ui** (open-source, Tailwind CSS v4 native) for desktop-first navigation trees, command-palette search, invoice tables, dialogs, and upload drawers.
- **Database and search**: **SQLite with FTS5** for a zero-dependency single-container Docker deployment, supporting both relational metadata and full-text OCR search.
- **OCR and thumbnails**: Laravel Go background queue workers invoke local `ocrmypdf` and Tesseract inside the Docker image, updating thumbnails and the FTS5 index asynchronously.
- **Readable on-disk file storage**: Original uploaded files stay stored on the host filesystem in a predictable, human-readable directory layout (e.g., `<profile>/<category-path>/<entity-slug>/<version-date>_<filename>`). If the app is ever retired, every family document remains organized and readable directly on disk.

## Phased Delivery Plan

- **Phase 1 (MVP)**: Profiles for family members and assets, shared nested categories with profile-type visibility, versioned document entities, entity- and version-level tags, single-user authentication, desktop and responsive mobile upload, multi-language OCR with SQLite FTS5 search, readable on-disk storage, and Docker Compose deployment.
- **Phase 1.5 (Life-Admin)**: Expiry dates with homepage/profile urgency widgets and email/webhook reminders, optional invoice fields with status tracking, and ZIP + CSV export by tag or filter.
- **Phase 2 (Assistive Filing)**: Quick Inbox triage queue, rule-based and optional local LLM metadata suggestions (profile, category, tags, dates, invoice totals) for uploaded files (scans already have them), and saved custom tag/filter views.

### Out of Scope for v1

- Multi-user accounts and per-document ACLs or visibility rules.
- Dedicated native iOS or Android applications.
- Automated IMAP email polling or watch folders (can be added later as an optional drop-folder importer). Scanning is always started from the app.
- Printing, automatic printer discovery, more than one printer, and scans started with the printer's own buttons.
- Bank-account syncing or double-entry accounting.
- Multi-tenant SaaS hosting for unrelated households.

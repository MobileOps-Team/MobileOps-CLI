---
name: mobileops
description: Manage maritime operations — vessels, crew, jobs, maintenance, inspections, compliance, and more — via the MobileOps CLI.
---

# MobileOps CLI Skill

MobileOps is a maritime operations platform for managing vessels, crew, jobs, maintenance, inspections, and compliance. This CLI lets you interact with the MobileOps REST API from the command line.

## Install the Skill

```bash
npx skills add MobileOps-Team/mobileops-cli
```

## Setup

```bash
# Install
curl -fsSL https://www.mobileops.at/install-cli | bash

# Authenticate (get keys from MobileOps Settings > REST API Keys)
mobileops auth login
```

## Terminology Aliases

Users may use different terms for the same concepts. Always map to the correct CLI command:

| User says | CLI command | Notes |
|-----------|-------------|-------|
| asset, boat, ship, barge, tug, fleet | `vessels` | "Vessel" is the CLI term for any maritime asset |
| status history, vessel status over time, laid up, tied up, out of service, in repair, downtime | `asset-status-history` | Read-only; what status a vessel had during a period. Its current status is on `vessels` |
| user, employee, team member, worker, staff, people | `crew` | All personnel are managed under `crew` |
| task, work order, maintenance job | `jobs` | Scheduled work assignments |
| equipment, machinery, system | `components` | Equipment installed on a vessel |
| spare, supply, inventory | `parts` | Parts belong to components |
| issue, problem, ticket | `work-requests` | Reported issues needing resolution |
| finding, audit item | `deficiencies` | Issues found during inspections |
| NCR, non-conformance | `nonconformities` | Compliance violations |
| observation, audit observation, SIRE finding | `observations` | Observations recorded against an audit (e.g. SIRE Inspection) |
| certificate, cert, license, doc | `vessel-documents` or `personnel-documents` | Depends on whether it belongs to a vessel or person |
| PM, preventive maintenance, routine | `routine-templates` / `routine-calculations` | Templates define schedules; calculations show due dates |
| PO | `purchase-orders` | Purchase orders |
| vendor, service provider | `vendors` | Companies that provide services; rate them with `--rating`. Parts suppliers are `suppliers`. |
| audit, inspection, SIRE, survey | `audits` | Audits embed their observations, deficiencies and nonconformities |
| hours of rest, work/rest, fatigue log | `work-rests` | One record per user per day |
| shift, rotation, hitch, crew schedule, crew change, crew assignment | `shifts` | One crew member on one vessel for a span of time |
| time off, PTO, vacation, leave, day off, who is off, relief, alternate, who is covering | `time-off-requests` | Read-only; includes the alternates asked to cover and their answers |
| event, timeline entry, wheelhouse event, job log | `events search` | Read-only search; events are created in the app |
| code, accounting code, billing code, job code | `codes` | Company-wide or scoped to one vessel |
| fuel reading, tank level, sounding | `fuel-level-readings` | Tank levels over time |
| fuel removed, pump-off, fuel transfer out, defuel | `fuel-removals` | Fuel taken off a vessel without being burned |
| fuel lift, bunker, fuel consumption | `bunker-partitions` | One lift plus the consumption drawn from it |
| manufacturer, brand | `makes` | Equipment manufacturers |
| position, role, title | `employee-positions` | Crew job titles |
| department, fleet group | `divisions` | Organizational groupings |
| proposal, quote, bid, deal, opportunity, sales pipeline | `proposals` | Read-only; includes quoted value and invoiced/paid rollup |
| incident, accident, injury report, spill, lagging indicator, OSHA recordable, lost time | `incidents` | Read-only; injury/lost-time/notification flags, witness statements |
| near miss, hazard observation, NMHO, stop work, leading indicator | `near-misses` | Read-only Near Miss Hazard Observation reports |
| announcement, safety notice, bulletin, acknowledgement | `announcements` | Read-only; includes who acknowledged each one |
| manual, SMS, safety management system, procedures, policy, handbook, document library, Manuals & Docs | `manuals` | Read-only; `manuals attachments` gives download links that expire in 15 minutes |
| linked records, attached records, attach to a form, records on a checklist | `resource-links` | A record's project, form instance and routine, and the records attached to it |

When a user asks about "assets" or "boats", use `mobileops vessels`. When they ask about "employees", use `mobileops crew`. Always translate to the correct CLI resource name.

## Global Flags

| Flag | Description |
|------|-------------|
| `--json` | Output as structured JSON with envelope (ok, data, summary, breadcrumbs) |
| `--help --agent` | Machine-readable help for AI agents |
| `--env <name>` | Environment (default: production) |
| `--dry-run` | Print the create, update or delete request without sending it |

## Always Use --json

When using this CLI programmatically, always add `--json` for structured output:

```bash
mobileops vessels list --json
```

Response envelope:

```json
{
  "ok": true,
  "data": [ ... ],
  "summary": "5 vessels found",
  "breadcrumbs": [
    "mobileops vessels get <id>",
    "mobileops components list --vessel-id <id>"
  ]
}
```

## Deletes and Previews

- Every `delete` needs confirmation. In a terminal it asks `Delete shift 123? [y/N]`; without one (agents, scripts) it refuses unless you pass `--yes`. Before you pass `--yes`, tell the user exactly which record will be deleted and get their OK. Never add `--yes` on your own.
- Add `--dry-run` to any `create`, `update` or `delete` to print the request (method, path, body) without sending it. Lookups (GET) still run. Use it to show the user what a risky change will send before you run it for real.
- `--yes` and `--dry-run` need CLI 0.9.0 or later. If either is reported as an unknown flag, run `mobileops update`.

## Names Instead of IDs

- Wherever a command takes `--vessel-id`, it also takes `--vessel "Harbor Star"`. `--user-id` has `--user "Jane Doe"` (a crew member's full name), and `--asset-id` has `--asset`. Use the name the user gave; you don't need a `list` call first.
- The name must match exactly, ignoring case and extra spaces. An active record wins over an archived one with the same name; an archived one still matches when it is the only one.
- When no single record matches, the error lists the close matches or the duplicates with their IDs, and `breadcrumbs` holds a `get` command for each. Ask the user which one they mean, then pass its ID with `--vessel-id` or `--user-id`. Don't pick one yourself.
- A crew-member lookup reads the whole crew list, which takes a few seconds in a large company. For several commands about the same person, reuse the ID from the first response.
- Name flags need CLI 0.10.0 or later. If one is reported as an unknown flag, run `mobileops update`.

## Commands Reference

### Authentication

```bash
mobileops auth login                          # Authenticate (production)
mobileops auth status                         # Check current auth status
mobileops auth logout                         # Remove stored credentials
```

---

### Vessels (Assets)

```bash
# List all vessels
mobileops vessels list --json
mobileops vessels list --division-id <division_id> --json

# Get a specific vessel (by numeric ID, or by its code)
mobileops vessels get <id> --json
mobileops vessels get <code> --by-code --json

# Create a vessel
mobileops vessels create --name "MV Atlantic" --division-id <id> --vessel-type-id <id> --json

# Update a vessel
mobileops vessels update <id> --name "MV Atlantic II" --status "active" --json

# Filters: --division-id
```

**API: GET /api/assets, GET /api/assets/:id, POST /api/assets, PUT /api/assets/:id**

Writable fields: `--name`, `--division-id`, `--status` (In Service, Out of Service, In Repair, Tied Up, or a company status), `--category`, `--vessel-type-id`, `--vessel-type-subtype-id`, `--customer-id`, `--customer-name`, `--imo-number`, `--uscg-number`, `--mmsi-number`, `--call-sign`, `--color`, `--length`, `--height`, `--width`, `--dimension-unit`, `--activation-date`, `--specifications`, `--active` (bool), `--voyage-enabled` (bool), `--external` (bool), `--notify-sync` (bool), `--tow-diagram-enabled` (bool)

---

### Asset Status History

```bash
# Every status a vessel has had, newest first
mobileops asset-status-history list --vessel-id <vessel_id> --json

# Statuses in effect during a window, for one vessel or the whole fleet
mobileops asset-status-history list --vessel-id <vessel_id> --from 2026-01-01T00:00:00Z --to 2026-03-31T23:59:59Z --json
mobileops asset-status-history list --from 2026-01-01T00:00:00Z --to 2026-03-31T23:59:59Z --limit 100 --json

# Filters: --vessel-id, --from (ISO 8601), --to (ISO 8601)
```

**API: GET /api/asset-status-history (read-only)**

Each entry is a period: the vessel had `status` from `started_at` until `ended_at` (null for its latest status), with `previous_status` and `notes`. A window includes statuses set before `--from` that were still in effect, and entries keep their full dates, so clip them to the window before adding up days. Statuses are In Service, Out of Service, In Repair, Tied Up, or a company-defined one.

A vessel missing from the results has no recorded status changes in effect by the end of the window. Do not report that as "no status": before a vessel's first entry it had that entry's `previous_status`, and a vessel with no entries at all has only its current `status` on `vessels get`.

---

### Jobs

```bash
# List jobs
mobileops jobs list --json
mobileops jobs list --vessel-id <vessel_id> --json
mobileops jobs list --from 2026-01-01 --to 2026-03-31 --json
mobileops jobs list --status LAUNCHED,IN_PROGRESS --json

# Get a specific job
mobileops jobs get <id> --json

# Create a job
mobileops jobs create --from 2026-04-01 --to 2026-04-15 --notes "Engine overhaul" --vessels <id1>,<id2> --json

# Update a job
mobileops jobs update <id> --notes "Updated notes" --cancel --json

# Is a vessel free? Returns the jobs that overlap the window (empty = free)
mobileops jobs vessel-availability --vessel-id <vessel_id> --from 2026-04-01 --to 2026-04-15 --json

# Job report rows from the reporting engine (detailed by default)
mobileops jobs export --from 2026-04-01 --to 2026-04-30 --json
mobileops jobs export --from 2026-04-01 --to 2026-04-30 --simple --json
mobileops jobs export --from 2026-04-01 --to 2026-04-30 --actuals --json   # planned vs actual segments
mobileops jobs export --from 2026-04-01 --to 2026-04-30 --dispatch-segment-template-id <id> --json

# Filters: --vessel-id, --from, --to, --active-only, --status
```

**API: GET /api/jobs, GET /api/jobs/:id, POST /api/jobs, PUT /api/jobs/:id, POST /api/jobs/vessel-availability, POST /api/jobs/job-export**

`--status` takes one or more of `NOT_READY`, `READY`, `LAUNCHED`, `IN_PROGRESS`, `COMPLETE`, `JOB_CANCELED`, `JOB_RESCHEDULED` (comma-separated). `--active-only` is the shorthand for everything except NOT_READY, JOB_CANCELED and JOB_RESCHEDULED. Deleting a launched job is not possible; set `--cancel` instead.

Writable fields: `--from` (date_beginning), `--to` (date_ending), `--notes`, `--user-id`, `--division-id`, `--po-number`, `--ref-number`, `--tbd` (bool), `--cancel` (bool), `--vessels` (comma-separated), `--customers` (comma-separated), `--work-types` (comma-separated), `--locations` (comma-separated), `--customer-vessels` (JSON array of `{"customer_id","vessel_key"}`; keys come from the customer's `vessels` map), `--booking-requests` (JSON array of OpenTug booking requests, stored verbatim)

---

### Crew (Users)

```bash
# List crew members
mobileops crew list --json

# Get a specific crew member
mobileops crew get <id> --json

# Find by employee number
mobileops crew find-by-employee-number <number> --json

# Create a crew member
mobileops crew create --first-name "John" --last-name "Smith" --email "john@example.com" --json

# Update a crew member
mobileops crew update <id> --phone "+1234567890" --time-zone "US/Eastern" --json

# Delete a crew member
mobileops crew delete <id> --yes --json

# Filters: --include-ultra-fields
```

**API: GET /api/users, GET /api/users/:id, GET /api/users/by_employee_number, POST /api/users, PUT /api/users/:id, DELETE /api/users/:id**

Writable fields: `--first-name`, `--last-name`, `--email`, `--password`, `--password-confirmation` (required on create, 8-128 chars), `--phone`, `--time-zone`, `--address`, `--birthday`, `--passport-number`, `--mmc-number`, `--employee-number`, `--employee-code`, `--archived-date`, `--receive-notifications` (bool), `--login-disabled` (bool), `--archived` (bool), `--exclude-tr` (bool), `--division-ids` (comma-separated), `--employee-positions` (comma-separated), `--primary-assets` (comma-separated), `--roles` (comma-separated; replaces roles wholesale, admin roles are stripped), `--pay-rates` (JSON array of `{"position_id","rate"}`, rate in cents per hour)

Create only: `--send-welcome-email` (bool) emails the new crew member a welcome message telling them to sign in with the company's Microsoft or Google single sign-on. It is ignored when the company has neither SSO provider enabled or when `--login-disabled` is set. It sends an email to a real person, so confirm with the user before setting it.

---

### Components

```bash
# List components for a vessel
mobileops components list --vessel-id <vessel_id> --json

# Get a specific component
mobileops components get <id> --json

# Create a component
mobileops components create --name "Main Engine" --vessel-id <id> --has-hours --json

# Update a component
mobileops components update <id> --hours "1500" --critical --json

# Filters: --vessel-id
```

**API: GET /api/components, GET /api/components/:id, POST /api/components, PUT /api/components/:id**

Writable fields: `--name`, `--vessel-id`, `--model-id`, `--model-number`, `--ultra-field-template-id`, `--hours`, `--lifetime-hours`, `--specifications`, `--has-hours` (bool), `--critical` (bool), `--reset-hours` (bool)

---

### Parts

```bash
# List parts for a component
mobileops parts list --vessel-id <vessel_id> --component-id <component_id> --json

# Get a specific part
mobileops parts get <id> --json

# Create a part
mobileops parts create --name "Oil Filter" --vessel-id <id> --component-id <id> --json

# Update a part
mobileops parts update <id> --hours "500" --critical --json

# Filters: --vessel-id, --component-id
```

**API: GET /api/parts, GET /api/parts/:id, POST /api/parts, PUT /api/parts/:id**

Writable fields: `--name`, `--vessel-id`, `--component-id`, `--model-id`, `--model-number`, `--code-id`, `--ultra-field-template-id`, `--hours`, `--specifications`, `--has-hours` (bool), `--critical` (bool)

---

### Work Requests

```bash
# List work requests
mobileops work-requests list --json
mobileops work-requests list --vessel-id <vessel_id> --json
mobileops work-requests list --vessel "Harbor Star" --json

# Get a specific work request
mobileops work-requests get <id> --json

# Create a work request
mobileops work-requests create --vessel "Harbor Star" --description "Pump leaking" --priority "high" --json

# Update a work request
mobileops work-requests update <id> --status "resolved" --resolution-date "2026-03-25" --json

# Filters: --vessel-id, --component-id, --part-id
```

**API: GET /api/work-requests, GET /api/work-requests/:id, POST /api/work-requests, PUT /api/work-requests/:id**

Writable fields: `--user-id`, `--date`, `--created-at` (backdate), `--resolution-date`, `--vessel-id`, `--component-id`, `--part-id`, `--title` (one-line summary shown in list views), `--description`, `--status`, `--plan-of-action`, `--priority`, `--notification-group-id`, `--location`, `--manager-notes`, `--code-id`, `--reference-number`, `--self-resolve` (bool), `--modify-resolvers` (bool), `--tags` (comma-separated), `--resolvers` (comma-separated)

---

### Deficiencies

```bash
# List deficiencies
mobileops deficiencies list --vessel-id <vessel_id> --json

# Get a specific deficiency
mobileops deficiencies get <id> --json

# Create a deficiency
mobileops deficiencies create --vessel-id <id> --title "Hull corrosion near bow" --description "Hull corrosion" --priority "high" --json

# Update a deficiency
mobileops deficiencies update <id> --status "resolved" --corrective-actions "Repainted hull" --json

# Filters: --vessel-id, --component-id, --part-id
```

**API: GET /api/deficiencies, GET /api/deficiencies/:id, POST /api/deficiencies, PUT /api/deficiencies/:id**

Writable fields: `--user-id`, `--date`, `--created-at` (backdate), `--resolution-date`, `--vessel-id`, `--component-id`, `--part-id`, `--title` (one-line summary shown in list views), `--description`, `--status`, `--priority`, `--notification-group-id`, `--root-cause`, `--corrective-actions`, `--location`, `--code-id`, `--reference-number`, `--self-resolve` (bool), `--modify-resolvers` (bool), `--tags` (comma-separated), `--resolvers` (comma-separated)

---

### Nonconformities

```bash
# List nonconformities
mobileops nonconformities list --vessel-id <vessel_id> --json

# Get a specific nonconformity
mobileops nonconformities get <id> --json

# Create a nonconformity
mobileops nonconformities create --vessel-id <id> --description "Safety protocol breach" --major --json

# Update a nonconformity
mobileops nonconformities update <id> --status "resolved" --corrective-actions "Retrained crew" --json

# Include the company's Nonconformity ultra fields (select values resolved to names)
mobileops nonconformities get <id> --include-ultra-fields --json

# Filters: --vessel-id, --include-ultra-fields (list and get)
```

**API: GET /api/nonconformities, GET /api/nonconformities/:id, POST /api/nonconformities, PUT /api/nonconformities/:id**

Writable fields: `--user-id`, `--date`, `--created-at` (backdate), `--vessel-id`, `--plan-of-action`, `--title` (one-line summary shown in list views), `--description`, `--status`, `--notification-group-id`, `--corrective-actions`, `--manager-notes`, `--resolution-date`, `--major` (bool), `--external` (bool), `--shoreside` (bool), `--self-resolve` (bool), `--modify-resolvers` (bool), `--tags` (comma-separated), `--resolvers` (comma-separated)

---

### Observations

```bash
# List observations
mobileops observations list --vessel-id <vessel_id> --json

# Pull all observations connected to SIRE Inspection audits (the "SIRE report")
mobileops observations list --audit-type "SIRE Inspection" --json

# All observations linked to a specific audit
mobileops observations list --audit-id <audit_id> --json

# Get a specific observation
mobileops observations get <id> --json

# Create an observation (optionally tied to an audit)
mobileops observations create --vessel-id <id> --user-id <id> --description "Hose leak" --audit-id <audit_id> --json

# Update an observation
mobileops observations update <id> --status "Resolved" --corrective-actions "Replaced hose" --json

# Include the company's Observation ultra fields (select values resolved to names)
mobileops observations get <id> --include-ultra-fields --json

# Filters: --audit-type, --audit-id, --vessel-id, --start-date, --end-date, --status, --include-ultra-fields (list and get)
```

**API: GET /api/observations, GET /api/observations/:id, POST /api/observations, PUT /api/observations/:id**

Each observation in the response includes an embedded `audit` object (id, type, custom_type_name, name, status, date, completion_date, external_auditor_name, vessel_id, vessel_name) when `audit_id` is set, so a SIRE/audit report does not require a second call.

`--audit-type` accepts the literal Audit type — built-in values: `SIRE Inspection`, `External Audit`, `External Survey`, `External Dry Dock Survey`, `Internal Audit`, `Internal Survey`, `Internal Dry Dock Survey`, `Internal Inspection` — or any per-company custom category name. Match is exact and case-sensitive.

Writable fields: `--user-id`, `--date`, `--created-at` (backdate), `--vessel-id`, `--title` (one-line summary shown in list views), `--description`, `--corrective-actions`, `--plan-of-action`, `--status`, `--notification-group-id`, `--resolution-date`, `--manager-notes`, `--reference-number`, `--assigned-to-id`, `--assigned-to`, `--audit-id`, `--routine-id`, `--self-resolve` (bool), `--modify-resolvers` (bool), `--tags` (comma-separated), `--resolvers` (comma-separated)

---

### Maintenance Reports

```bash
# List maintenance reports
mobileops maintenance-reports list --vessel-id <vessel_id> --json

# Get a specific maintenance report
mobileops maintenance-reports get <id> --json

# Create a maintenance report
mobileops maintenance-reports create --vessel-id <id> --component-id <id> --description "Oil change" --date "2026-03-25" --json

# Update a maintenance report
mobileops maintenance-reports update <id> --description "Oil change completed" --component-hours "1500" --json

# Filters: --vessel-id, --component-id, --part-id
```

**API: GET /api/maintenance-reports, GET /api/maintenance-reports/:id, POST /api/maintenance-reports, PUT /api/maintenance-reports/:id**

Writable fields: `--title` (one-line summary shown in list views), `--description`, `--date`, `--created-at` (backdate), `--vessel-id`, `--component-id`, `--component-hours`, `--part-id`, `--user-id`, `--users` (comma-separated)

---

### Vessel Documents

```bash
# List vessel documents
mobileops vessel-documents list --vessel-id <vessel_id> --json

# Get a specific vessel document
mobileops vessel-documents get <id> --json

# Get attachments
mobileops vessel-documents attachments <id> --json

# Create a vessel document
mobileops vessel-documents create --vessel-id <id> --name "Safety Certificate" --issue-date "2026-01-01" --expire-date "2027-01-01" --json

# Update a vessel document
mobileops vessel-documents update <id> --expire-date "2027-06-01" --notes "Extended" --json

# Delete a vessel document
mobileops vessel-documents delete <id> --yes --json

# Filters: --vessel-id
```

**API: GET /api/vessel-documents, GET /api/vessel-documents/:id, POST /api/vessel-documents, PUT /api/vessel-documents/:id, DELETE /api/vessel-documents/:id, GET /api/vessel-documents/:id/attachments**

Writable fields: `--issue-date`, `--expire-date`, `--endorsement-date`, `--name`, `--notification-group-id`, `--reminder-interval`, `--user-id`, `--vessel-id`, `--notes`, `--template-id`, `--expire-notification` (bool), `--captain-edit` (bool), `--confidential` (bool), `--tags` (comma-separated)

---

### Personnel Documents

```bash
# List personnel documents
mobileops personnel-documents list --user-id <user_id> --json

# Get a specific personnel document
mobileops personnel-documents get <id> --json

# Get attachments
mobileops personnel-documents attachments <id> --json

# Create a personnel document
mobileops personnel-documents create --user-id <id> --template-id <id> --issue-date "2026-01-01" --expire-date "2027-01-01" --json

# Update a personnel document
mobileops personnel-documents update <id> --expire-date "2027-06-01" --notes "Renewed" --json

# Set the endorsements a crew member holds (replaces the list; --endorsements "" clears it)
mobileops personnel-documents update <id> --endorsements <endorsement_id>,<endorsement_id> --json

# Delete a personnel document
mobileops personnel-documents delete <id> --yes --json

# Filters: --user-id, --employee-number, --template-id, --include-ultra-fields
```

**API: GET /api/personnel-documents, GET /api/personnel-documents/:id, POST /api/personnel-documents, PUT /api/personnel-documents/:id, DELETE /api/personnel-documents/:id, GET /api/personnel-documents/:id/attachments**

Writable fields: `--user-id`, `--template-id`, `--issue-date`, `--expire-date`, `--notes`, `--expire-notification` (bool), `--endorsements` (comma-separated)

Endorsements are returned on each document as `endorsements: [{id, name}]`. `--endorsements` takes endorsement IDs, which must belong to the document's template (top-level or child endorsements); an unknown ID returns an error and nothing is saved. The API has no template endpoint, so take IDs from the `endorsements` of other documents with the same `--template-id`, or ask the user.

---

### Vessel Specs

```bash
# List vessel specs (no server-side filter; one spec per vessel, pick it by vessel_id)
mobileops vessel-specs list --limit 100 --json | jq '.data[] | select(.vessel_id == <vessel_id>)'

# Get a specific vessel spec
mobileops vessel-specs get <id> --json

# Create a vessel spec (one per vessel; spec-fields keys must exist on the template)
mobileops vessel-specs create --vessel-id <id> --template-id <id> --spec-fields '{"length":"120 ft","engine":"CAT C32"}' --json

# Update a vessel spec
mobileops vessel-specs update <id> --template-id <id> --spec-fields '{"engine":"CAT C32 ACERT"}' --json
```

**API: GET /api/vessel-specs, GET /api/vessel-specs/:id, POST /api/vessel-specs, PUT /api/vessel-specs/:id**

Writable fields: `--vessel-id`, `--template-id` (required), `--spec-fields` (JSON object keyed by template field). `spec-fields` is filtered against the stored template, so change the template in one call and send its values in a second.

---

### Vessel Spec Templates

```bash
# List vessel spec templates
mobileops vessel-spec-templates list --json

# Get a specific template
mobileops vessel-spec-templates get <id> --json
```

**API: GET /api/vessel-spec-templates, GET /api/vessel-spec-templates/:id (read-only)**

---

### Customers

```bash
# List customers
mobileops customers list --json

# Get a specific customer
mobileops customers get <id> --json

# Create a customer
mobileops customers create --name "Acme Shipping" --email-address "info@acme.com" --json

# Create a customer together with its own vessels
mobileops customers create --name "Acme Shipping" --add-vessels "Barge 1,Barge 2" --json

# Update a customer; add vessels by name, remove them by the key from the customer's vessels map
mobileops customers update <id> --phone "+1234567890" --add-vessels "Barge 3" --json
mobileops customers update <id> --remove-vessels <vessel_key> --json
```

**API: GET /api/customers, GET /api/customers/:id, POST /api/customers, PUT /api/customers/:id**

Writable fields: `--name`, `--address`, `--city`, `--postal-code`, `--state-province`, `--country`, `--email-address`, `--phone`, `--hex-color`, `--third-party` (bool), `--add-vessels` (comma-separated vessel *names*), `--remove-vessels` (update only; comma-separated vessel *keys*). Customer vessels are the customer-owned boats a job can be booked against; each is stored under a generated key that appears in the customer's `vessels` map.

---

### Suppliers

```bash
# List suppliers
mobileops suppliers list --json

# Get a specific supplier
mobileops suppliers get <id> --json

# Create a supplier
mobileops suppliers create --name "Acme Marine Supply" --city "Houston" --country "USA" --json

# Update a supplier
mobileops suppliers update <id> --phone "+1-713-555-0100" --json
```

**API: GET /api/suppliers, GET /api/suppliers/:id, POST /api/suppliers, PUT /api/suppliers/:id**

Writable fields: `--name`, `--notes`, `--address`, `--city`, `--state-province`, `--postal-code`, `--country`, `--email-address`, `--phone`

---

### Vendors

```bash
# List vendors
mobileops vendors list --json

# Get a specific vendor
mobileops vendors get <id> --json

# Create a vendor
mobileops vendors create --name "Gulf Coast Diesel" --short-name "GCD" --city "New Orleans" --json

# Update a vendor
mobileops vendors update <id> --rating "4" --rating-notes "Reliable, fast turnaround" --json
```

**API: GET /api/vendors, GET /api/vendors/:id, POST /api/vendors, PUT /api/vendors/:id**

Writable fields: `--name`, `--short-name`, `--address`, `--city`, `--postal-code`, `--state-province`, `--country`, `--email-address`, `--phone`, `--rating`, `--rating-notes`

---

### Makes

```bash
# List makes (manufacturers)
mobileops makes list --json

# Get a specific make
mobileops makes get <id> --json

# Create a make (create the make first, then the models filed under it)
mobileops makes create --name "Caterpillar" --json

# Update a make
mobileops makes update <id> --phone "+1-309-555-0199" --json
```

**API: GET /api/makes, GET /api/makes/:id, POST /api/makes, PUT /api/makes/:id**

Writable fields: `--name`, `--address`, `--city`, `--postal-code`, `--country`, `--state-province`, `--email-address`, `--phone`

---

### Models

```bash
# List models for a make
mobileops models list --make-id <make_id> --json

# Get a specific model
mobileops models get <id> --make-id <make_id> --json

# Create a model (starts with quantity 0)
mobileops models create --make-id <id> --name "C32 ACERT" --part-number "CAT-C32" --json

# Update a model (--make-id is required; it scopes the model to its parent make)
mobileops models update <id> --make-id <make_id> --unit-cost "12500" --json
```

**API: GET /api/models, GET /api/models/:id, POST /api/models, PUT /api/models/:id**

Writable fields: `--make-id` (required on update), `--serial-number`, `--name`, `--part-number`, `--notes`, `--vessel-id`, `--unit-cost`, `--expected-lifetime-hours`, `--critical-spares-threshold`, `--critical` (bool)

---

### Divisions

```bash
# List divisions
mobileops divisions list --json

# Get a specific division
mobileops divisions get <id> --json

# Create a division
mobileops divisions create --name "West Coast" --hex-color "#FF5733" --json

# Update a division
mobileops divisions update <id> --description "West Coast operations" --active --json
```

**API: GET /api/divisions, GET /api/divisions/:id, POST /api/divisions, PUT /api/divisions/:id**

Writable fields: `--name`, `--description`, `--reference-number`, `--hex-color`, `--active` (bool)

---

### Employee Positions

```bash
# List employee positions
mobileops employee-positions list --json

# Get a specific position
mobileops employee-positions get <id> --json

# Create an employee position
mobileops employee-positions create --name "Chief Engineer" --json

# Update an employee position
mobileops employee-positions update <id> --description "Senior engineering role" --json
```

**API: GET /api/employee-positions, GET /api/employee-positions/:id, POST /api/employee-positions, PUT /api/employee-positions/:id**

Writable fields: `--name`, `--description`, `--reference-number`, `--hex-color`

---

### Vessel Types

```bash
# List vessel types
mobileops vessel-types list --json

# Get a specific vessel type
mobileops vessel-types get <id> --json

# Create a vessel type
mobileops vessel-types create --name "Tugboat" --json

# Update a vessel type
mobileops vessel-types update <id> --name "Ocean Tugboat" --json
```

**API: GET /api/vessel-types, GET /api/vessel-types/:id, POST /api/vessel-types, PUT /api/vessel-types/:id**

Writable fields: `--name`

---

### Work Types

```bash
# List work types
mobileops work-types list --json

# Get a specific work type
mobileops work-types get <id> --json

# Create a work type
mobileops work-types create --name "Dry Dock" --json

# Update a work type
mobileops work-types update <id> --name "Dry Dock Maintenance" --json
```

**API: GET /api/work-types, GET /api/work-types/:id, POST /api/work-types, PUT /api/work-types/:id**

Writable fields: `--name`

---

### Locations

```bash
# List locations
mobileops locations list --json

# Get a specific location
mobileops locations get <id> --json

# Create a location
mobileops locations create --name "Port of Houston" --type "port" --latitude "29.7604" --longitude "-95.3698" --json

# Update a location
mobileops locations update <id> --name "Port of Houston (Main)" --json
```

**API: GET /api/locations, GET /api/locations/:id, POST /api/locations, PUT /api/locations/:id**

Writable fields: `--name`, `--type`, `--latitude`, `--longitude`, `--address`, `--street-address`, `--city`, `--state`, `--postal-code`, `--country`

---

### Invoice Statements

```bash
# List invoice statements
mobileops invoice-statements list --json
mobileops invoice-statements list --status <status> --from 2026-01-01 --to 2026-03-31 --json
mobileops invoice-statements list --include-jobs --json

# Mark a statement as pushed to an external accounting system
mobileops invoice-statements update <id> --integration-status "synced" --json

# Filters: --status, --integration-status, --from, --to, --include-jobs
```

**API: GET /api/invoice-statements, PUT /api/invoice-statements/:id**

`integration_status` is the only writable field: a free-form marker for where the statement stands in an external system. Poll with `--integration-status` to find statements not yet pushed.

---

### Proposals

```bash
# List proposals, most recently updated first (archived excluded)
mobileops proposals list --json
mobileops proposals list --outcome open --json
mobileops proposals list --customer-id <customer_id> --outcome won --json
mobileops proposals list --updated-since 2026-09-01T00:00:00Z --json
mobileops proposals list --from 2026-10-01 --to 2026-12-31 --include-archived --json

# Get one proposal with its deal fields and lifecycle rollup
mobileops proposals get <id> --json

# Filters: --status, --outcome (open|won|lost), --customer-id, --updated-since, --from, --to, --include-archived
```

**API: GET /api/proposals, GET /api/proposals/:id (read-only; proposals are managed in the app)**

- `outcome`: `won` = Approved, `lost` = Rejected or Expired, `open` = every other status (including custom statuses). `--status` matches an exact status name such as `"Pending Approval"`.
- `--from`/`--to` filter on the proposal's service window (`start_date`/`end_date`) overlapping the range.
- Money is integer **US cents**: `quoted_value`, and in `lifecycle_financials` the `invoiced_cents`, `paid_cents` and `outstanding_cents`. Divide by 100 before showing dollars.
- `lifecycle_financials` rolls up Invoice Statements of the proposal's linked Jobs: `realization_pct` is invoiced ÷ quoted; `coverage` is `none`, `partial` or `invoiced` (every linked job has a statement).
- `lane` is the first and last ordered location (`origin`, `destination`); `effective_win_probability` is the explicit `win_probability` or the status default.
- Follow `job_ids` with `mobileops jobs get <id>` and `customer_id` with `mobileops customers get <id>`.

---

### Incidents

```bash
# List incident reports, most recent incident date first (archived included)
mobileops incidents list --json
mobileops incidents list --from 2026-01-01 --to 2026-03-31 --json
mobileops incidents list --vessel-id <vessel_id> --archived=false --json
mobileops incidents list --updated-since 2026-10-01T00:00:00Z --json

# Get one incident with witness statements and comments
mobileops incidents get <id> --json
mobileops incidents get <id> --include-ultra-fields --json

# Filters: --vessel-id, --from, --to, --updated-since, --archived (true = only archived, =false = only unarchived), --include-ultra-fields (list and get)
```

**API: GET /api/incidents, GET /api/incidents/:id (read-only; incidents are reported in the app)**

- `--from`/`--to` filter on the incident `date` (a calendar date, `YYYY-MM-DD`), both inclusive.
- Lagging-indicator fields: `injury`, `fatality`, `lost_time`, `lost_time_days`, `modified_work`, `osha_recordable`, plus `customer_notified`, `coast_guard_notified`, `class_society_notified`. Count incidents per period or vessel from these; a missing record is not proof of zero incidents unless the window was fully paged.
- `users` are the employees involved; `authorized_users` are the employees assigned to manage the incident; `witnesses` are submitted statements (signatures are not returned).
- Archived incidents are included by default; pass `--archived=false` to match the app's default list.
- `--include-ultra-fields` adds `ultra_fields`: the company's custom Incident fields as `{id, label, value, bind_resource}`, with select values resolved to display names. It is null when the company has no Incident ultra field template and empty when the incident has no values saved.

---

### Near Misses

```bash
# List Near Miss Hazard Observation reports, most recent observation date first (archived included)
mobileops near-misses list --json
mobileops near-misses list --from 2026-01-01 --to 2026-03-31 --json
mobileops near-misses list --vessel-id <vessel_id> --archived=false --json

# Get one report
mobileops near-misses get <id> --json

# Filters: --vessel-id, --from, --to, --updated-since, --archived
```

**API: GET /api/near-misses, GET /api/near-misses/:id (read-only)**

- `--from`/`--to` filter on `form_date` (`YYYY-MM-DD`), both inclusive; `date` is the same day as entered (`MM/DD/YYYY`).
- Leading-indicator fields: `stop_work`, `injury_hazard`, `damage_hazard`, `severity` (potential severity), `type`, `behavior_category`, `work_category`, `hazard_category`, `categories`, `status`.
- `user_id`/`user_name` are `null` when `anonymous` is true. `confidential` reports are hidden from crew in the app but returned here.
- The same reports also appear in `mobileops forms list --name "Near Miss Hazard Observation"`; prefer `near-misses` for its filters and fixed fields.

---

### Announcements

```bash
# List announcements, newest first (drafts and archived included)
mobileops announcements list --json
mobileops announcements list --published --safety --json
mobileops announcements list --from 2026-10-01 --to 2026-10-31 --published --json

# Get one announcement with its acknowledgements
mobileops announcements get <id> --json

# Filters: --from, --to, --updated-since, --published, --safety, --archived (each boolean also takes =false)
```

**API: GET /api/announcements, GET /api/announcements/:id (read-only)**

- `--from`/`--to` filter on `created_at` by UTC day, both inclusive.
- `--published=false` returns drafts only. Use `--published` when counting announcements that reached crew.
- `acknowledgements` lists `user_id`, `user_name` and `acknowledged_at` for each employee who acknowledged; `require_ack` says whether acknowledgement was requested. Audience limits are in `divisions` and `employee_positions` (empty = everyone).

---

### Manuals (Manuals & Docs Library)

```bash
# List manuals by name
mobileops manuals list --json
mobileops manuals list --category Safety --json
mobileops manuals list --updated-since 2026-11-01T00:00:00Z --json

# Get one manual
mobileops manuals get <id> --json

# A manual's files, oldest first, each with a download link
mobileops manuals attachments <id> --json
mobileops manuals attachments <id> --archived=false --json

# Filters: list --category, --updated-since; attachments --archived (also takes =false)
```

**API: GET /api/manuals, GET /api/manuals/:id, GET /api/manuals/:id/attachments (read-only)**

- `--category` matches a built-in category (Engineering, Equipment, Publications, Safety, Training, TSMS) or the exact name of a company custom category.
- Each file's `url` stops working at `url_expires_at`, 15 minutes after the call. Run `manuals attachments` again whenever a file is opened; never store or share the link.
- Archived files (older revisions) are included unless `--archived=false`. Use `--archived=false` for the current revision.
- Confidential files are never returned. A manual with `external_link` lives outside MobileOps and may have no files.
- `uncontrolled_ack: true` means MobileOps makes users acknowledge an Uncontrolled Document warning before viewing or downloading; pass that warning on when handing the file to a person.

---

### Form Instances

```bash
# List form instances (submitted and drafts)
mobileops form-instances list --json
mobileops form-instances list --template-id <form_template_id> --json
mobileops form-instances list --job-id <job_id> --json

# Only submitted instances; --draft for only drafts
mobileops form-instances list --template-id <form_template_id> --draft=false --json

# Submitted since the last sync (a draft keeps its created_at when submitted, so filter on updated)
mobileops form-instances list --draft=false --updated-after 2026-08-01T00:00:00Z --sort updated_at --json

# Most recently updated instances created since a given time
mobileops form-instances list --created-after 2026-08-01T00:00:00Z --sort updated_at --json

# Filters: --template-id, --job-id, --draft, --created-after, --created-before, --updated-after, --updated-before (ISO 8601, inclusive)
# Sorting: --sort created_at|updated_at (default created_at), --order desc|asc (default desc)
```

**API: GET /api/form-instances (read-only)**

- `draft` is `true` for a saved draft and `false` once the form is submitted. Use `--draft=false` when counting or reporting completed forms.

- `scope_user_id`/`scope_user_name` and `scope_asset_id`/`scope_asset_name` are the form's User Scope and Asset Scope: who and which vessel the form is about. They are `null` when unset. `scope_user_id` matches `crew list` IDs and `scope_asset_id` matches `vessels list` IDs.

---

### Resource Links (Records Attached to a Form)

```bash
# A record's links: its project, form instance and routine (properties) and the records attached to it (associated)
mobileops resource-links list --type FormInstance --id <form_instance_id> --json
mobileops resource-links list --type WorkRequest --id <work_request_id> --json

# Attach a work request to a form instance (moves it if it is attached to another one)
mobileops resource-links create --parent-id <form_instance_id> --child-type WorkRequest --child-id <work_request_id> --json

# Detach it (neither record is deleted)
mobileops resource-links delete --parent-id <form_instance_id> --child-type WorkRequest --child-id <work_request_id> --yes --json
```

**API: GET /api/resource-links, POST /api/resource-links, DELETE /api/resource-links**

`--type` for list: FormInstance, MaintenanceReport, WorkRequest, Deficiency, ServiceOrder, Observation, Nonconformity or PartRequest. Create and delete change only `form_instance_resources` links: the parent is a FormInstance (`--parent-type` and `--relation` default to it) and the child is one of the other types. Project and routine links are read-only. A record is attached to one form instance at most, so attaching it to another one moves it; confirm with the user first.

---

### Forms (Templates)

```bash
# List form templates
mobileops forms list --json

# Filters: --name
```

**API: GET /api/forms (read-only)**

---

### Routine Templates

```bash
# List routine templates
mobileops routine-templates list --json
mobileops routine-templates list --vessel-id <vessel_id> --json

# Filters: --id (single template, other filters ignored), --vessel-id, --component-id, --part-id, --category, --type, --frequency-type, --master (true/false), --master-id, --universal (true/false)
```

**API: GET /api/routine-templates (read-only)**

---

### Routine Calculations

```bash
# List routine calculations
mobileops routine-calculations list --json
mobileops routine-calculations list --vessel-id <vessel_id> --json
mobileops routine-calculations list --due-date-lte 2026-04-01 --json

# Filters: --vessel-id, --component-id, --part-id, --division-id, --frequency-type, --value-lte, --value-gte, --due-date-lte, --due-date-gte, --routine-template-id, --master-template-id, --component-risk-score (>=, 1-10), --part-risk-score (>=, 1-10)

# `value` is the distance to due in the frequency's unit (days for time-based routines, hours for
# component-hour routines) and is negative when overdue, so `--value-lte 0` = everything due or overdue.
```

**API: GET /api/routine-calculations (read-only)**

---

### Position Reports

```bash
# List position reports
mobileops position-reports list --vessel-id <vessel_id> --json

# Create a position report
mobileops position-reports create --asset-id <vessel_id> --latitude "29.7604" --longitude "-95.3698" --heading "180" --json

# Filters: --vessel-id, --created-after, --created-before (ISO 8601 timestamps), --include-ultra-fields
```

**API: GET /api/position-reports, POST /api/position-reports**

Writable fields: `--asset-id` (required), `--latitude` (required, -90 to 90), `--longitude` (required, -180 to 180), `--heading` (optional)

---

### Component Hour Logs

```bash
# List component hour logs
mobileops component-logs list --vessel-id <vessel_id> --json
mobileops component-logs list --vessel-id <vessel_id> --sum --json

# Filters: --vessel-id, --created-after, --created-before, --updated-after, --updated-before, --sum
```

**API: GET /api/component-logs (read-only)**

When `--sum` is used, returns aggregated hours and fuel consumption by component.

---

### Part Requests

```bash
# List part requests
mobileops part-requests list --json

# Get a specific part request
mobileops part-requests get <id> --json
```

**API: GET /api/part-requests, GET /api/part-requests/:id (read-only; no list filters)**

---

### Terms

```bash
# List terms for a supplier
mobileops terms list --supplier-id <supplier_id> --json

# Get a specific term
mobileops terms get <id> --supplier-id <supplier_id> --json

# Create a term (price is stored as a whole number; decimals are truncated)
mobileops terms create --supplier-id <id> --model-id <id> --price "1500" --date-beginning "2026-01-01" --date-ending "2026-12-31" --json

# Update a term
mobileops terms update <id> --price "1650" --json
```

**API: GET /api/terms, GET /api/terms/:id, POST /api/terms, PUT /api/terms/:id**

Writable fields: `--make-id`, `--model-id`, `--model-title`, `--supplier-id`, `--price`, `--notes`, `--date-beginning`, `--date-ending`

---

### Purchase Orders

```bash
# List purchase orders
mobileops purchase-orders list --json
mobileops purchase-orders list --status <status> --from 2026-01-01 --to 2026-03-31 --json

# Filters: --status, --from, --to
```

**API: GET /api/purchase-orders (read-only)**

---

### Wheelhouse Logs

```bash
# List wheelhouse logs
mobileops wheelhouse-logs list --vessel-id <vessel_id> --json
mobileops wheelhouse-logs list --vessel-id <vessel_id> --from 2026-01-01 --to 2026-03-31 --json

# Filters: --vessel-id, --from, --to
```

**API: GET /api/wheelhouse-logs (read-only)**

---

### Cargo Types

```bash
# List cargo types
mobileops cargo-types list --json

# Get a specific cargo type
mobileops cargo-types get <id> --json
```

**API: GET /api/cargo-types, GET /api/cargo-types/:id (read-only; cargo types are managed in the app)**

---

### Audits

```bash
# List audits, newest first (SIRE inspections, internal/external audits, surveys, dry dock surveys)
mobileops audits list --json
mobileops audits list --limit 50 --json

# Then drill into the observations of one audit
mobileops observations list --audit-id <audit_id> --json
```

**API: GET /api/audits (read-only, no filters)**

Each audit embeds its `observations`, `deficiencies` and `nonconformities`, so larger pages cost more. To find every SIRE finding across audits use `observations list --audit-type "SIRE Inspection"` instead.

---

### Work Rests (Hours of Rest)

```bash
# List work/rest logs, newest first (one record per user per day)
mobileops work-rests list --json
mobileops work-rests list --user-id <user_id> --from 2026-03-01 --to 2026-03-31 --json
mobileops work-rests list --vessel-ids <id1>,<id2> --json

# Filters: --from, --to, --user-id, --vessel-ids, --employee-position-ids, --employee-rate-ids (all ID filters comma-separated)
```

**API: GET /api/work-rests (read-only)**

Each record holds that day's `periods`, `reviews`, `attestations`, `violations` and `violation_count`. The ID filters match a record when any of its periods names one of the IDs.

---

### Shifts (Crew Schedule)

```bash
# List shifts, newest start first (cancelled shifts included; check `cancel`)
mobileops shifts list --json
mobileops shifts list --vessel-id <vessel_id> --from 2026-10-01 --to 2026-10-31 --json
mobileops shifts list --user-id <user_id> --json

# Get a specific shift
mobileops shifts get <id> --json

# Schedule a crew member (user, start and end are required)
mobileops shifts create --user-id <user_id> --vessel-id <vessel_id> --from 2026-10-01T06:00:00Z --to 2026-10-15T06:00:00Z --employee-position-id <id> --json

# Move a shift, or cancel it and tell the crew member
mobileops shifts update <id> --from 2026-10-02T06:00:00Z --to 2026-10-16T06:00:00Z --json
mobileops shifts update <id> --cancel --notify --json

# Delete a shift (the crew member is NOT notified)
mobileops shifts delete <id> --yes --json

# Filters: --from, --to (a shift matches when it overlaps the window), --user-id, --vessel-id, --employee-position-id
```

**API: GET /api/shifts, GET /api/shifts/:id, POST /api/shifts, PUT /api/shifts/:id, DELETE /api/shifts/:id**

Writable fields: `--user-id`, `--vessel-id`, `--from`, `--to` (ISO 8601, UTC unless an offset is given), `--employee-position-id`, `--employee-rate-id`, `--shift-type-id`, `--notification-group-id` (gets the crew member's check-in notes instead of the person who scheduled the shift), `--wh-extra-rate-ids` (comma-separated), `--notes`, `--notify` (bool), `--cancel` (bool). Names (`user_name`, `vessel_name`, position, rate and shift type names) are filled in from the IDs.

`--notify` emails and texts the crew member. Once a shift has notify set, **every** update re-sends the notification and clears their acknowledgement, so confirm with the user before updating a notified shift. Delete never notifies; to tell the crew member, prefer `update <id> --cancel --notify` over delete. Delete needs an API key with delete permission.

---

### Time Off Requests

```bash
# List time off requests, latest start first (every status included)
mobileops time-off-requests list --json

# Who is off during a window, and who agreed to cover
mobileops time-off-requests list --status Approved --from 2026-11-01 --to 2026-11-30 --limit 100 --json

# One crew member's requests
mobileops time-off-requests list --user "Jane Doe" --json

# Get one request
mobileops time-off-requests get <id> --json

# Filters: --from, --to (a request matches when any day off falls in the window), --status (New, Pending, Approved, Denied), --user-id, --updated-since
```

**API: GET /api/time-off-requests, GET /api/time-off-requests/:id (read-only)**

- Use `start_date` and `end_date` (both inclusive) for the days off. They are calendar dates in the time zone of the person taking the time off, and `--from`/`--to` compare against them. `date_beginning` and `date_ending` are UTC timestamps that matter only when `partial_day` is true, so never read the day off from them.
- `user_id` and `user_name` are the person taking the time off. `alternates` are the people asked to cover: `confirmed` is true when they agreed, false when they declined, and null while they have not answered. An approved request can still have no confirmed alternate, so check both before saying someone is covered.
- `--user` finds the person's own requests, not the ones they cover as an alternate. For those, list the window and look for their ID in `alternates`.
- A request does not name a vessel. Find it through the person's shifts: `mobileops shifts list --user-id <user_id> --from <start_date> --to <end_date> --json`.
- `time-off-requests` needs CLI 0.13.0 or later. If it is reported as an unknown command, run `mobileops update`.

---

### Events

```bash
# Search events, newest first (all filters optional and comma-separated)
mobileops events search --json
mobileops events search --job-ids <job_id> --json
mobileops events search --job-ref-numbers "J-1001,J-1002" --json
mobileops events search --order-ids <order_id> --json
mobileops events search --vessel-ids <vessel_id> --types "Depart,Arrive" --json
mobileops events search --work-type-ids <id> --json

# Filters: --job-ref-numbers (wins over --job-ids), --job-ids, --order-ref-numbers (wins over --order-ids), --order-ids,
#          --types, --event-type-ids (wins over --work-type-ids), --work-type-ids, --vessel-ids
```

**API: POST /api/events/search (read-only; events are created and edited in the app)**

The JSON response also carries `wheelhouse_template_event_fields`, the field definitions needed to read each event's values. To fetch a single event, search with a narrow filter such as `--job-ids` and pick it from the results.

---

### Codes

```bash
# List codes (archived codes are not returned)
mobileops codes list --json

# Get a specific code
mobileops codes get <id> --json

# Create a company-wide code, or one scoped to a vessel
mobileops codes create --name "FUEL" --type "Accounting" --description "Fuel purchases" --json
mobileops codes create --name "DECK-01" --type "Job" --vessel-id <vessel_id> --json

# Update a code; --company-wide clears the vessel scope
mobileops codes update <id> --description "Bunker fuel purchases" --json
mobileops codes update <id> --company-wide --json
```

**API: GET /api/codes, GET /api/codes/:id, POST /api/codes, PUT /api/codes/:id**

Writable fields: `--name`, `--description`, `--type` (the app offers Accounting, Billing, Job, Other), `--vessel-id`, `--company-wide` (update only, bool). Code IDs are what `--code-id` expects on parts, work requests and deficiencies.

---

### Fuel Level Readings

```bash
# Tank level readings for a vessel, oldest first
mobileops fuel-level-readings list --vessel-id <vessel_id> --json
mobileops fuel-level-readings list --vessel-id <vessel_id> --from 2026-03-01T00:00:00Z --to 2026-03-31T23:59:59Z --json
mobileops fuel-level-readings list --job-id <job_id> --json

# Filters: --vessel-id, --job-id, --from (ISO 8601), --to (ISO 8601)
```

**API: GET /api/fuel-level-readings (read-only)**

Each reading carries `reading_at`, `reading_type`, `level`, the fuel type, the measurement unit and the tank `location_*` it was taken at.

---

### Fuel Removals

```bash
# Fuel pumped off a vessel (to another vessel or to shore), oldest first
mobileops fuel-removals list --vessel-id <vessel_id> --json
mobileops fuel-removals list --vessel-id <vessel_id> --from 2026-03-01T00:00:00Z --to 2026-03-31T23:59:59Z --json
mobileops fuel-removals list --job-id <job_id> --json

# Filters: --vessel-id, --job-id, --from (ISO 8601), --to (ISO 8601)
```

**API: GET /api/fuel-removals (read-only)**

Each removal carries `removed_at`, `quantity`, `reason`, the fuel type, the measurement unit and the `location_*` it happened at. Removals lower what is left in a bunker partition but are not counted as consumption.

---

### Bunker Partitions (Fuel Lifts and Consumption)

```bash
# Fuel lifts for a vessel with the consumption drawn from each, oldest lift first
mobileops bunker-partitions list --vessel-id <vessel_id> --json
mobileops bunker-partitions list --vessel-id <vessel_id> --from 2026-03-01T00:00:00 --to 2026-03-31T23:59:59 --json

# Partitions that fed a particular job
mobileops bunker-partitions list --job-id <job_id> --json

# Filters: --vessel-id, --job-id, --from, --to (ISO 8601, read in the company's time zone)
```

**API: GET /api/bunker-partitions (read-only)**

A partition is one fuel lift (`quantity`, `cost`, `vendor_*`, `timestamp`) plus its `consumed` total and a `consumption` array attributing burn to jobs (FIFO across lifts). `active` marks lifts that still hold fuel.

---

## Write Operations Summary

| Resource | Create | Update | Delete |
|----------|--------|--------|--------|
| vessels | ✅ | ✅ | — |
| jobs | ✅ | ✅ | — (launched jobs are cancelled with `--cancel`) |
| crew | ✅ | ✅ | ✅ |
| components | ✅ | ✅ | — |
| parts | ✅ | ✅ | — |
| work-requests | ✅ | ✅ | — |
| deficiencies | ✅ | ✅ | — |
| nonconformities | ✅ | ✅ | — |
| observations | ✅ | ✅ | — |
| maintenance-reports | ✅ | ✅ | — |
| vessel-documents | ✅ | ✅ | ✅ |
| personnel-documents | ✅ | ✅ | ✅ |
| shifts | ✅ | ✅ | ✅ |
| vessel-specs | ✅ | ✅ | — |
| customers | ✅ | ✅ | — |
| suppliers | ✅ | ✅ | — |
| vendors | ✅ | ✅ | — |
| makes | ✅ | ✅ | — |
| models | ✅ | ✅ | — |
| terms | ✅ | ✅ | — |
| divisions | ✅ | ✅ | — |
| employee-positions | ✅ | ✅ | — |
| vessel-types | ✅ | ✅ | — |
| work-types | ✅ | ✅ | — |
| locations | ✅ | ✅ | — |
| codes | ✅ | ✅ | — |
| invoice-statements | — | ✅ (integration-status only) | — |
| position-reports | ✅ | — | — |
| resource-links | ✅ (attach to a form instance) | — | ✅ (detach) |

Read-only resources: asset-status-history, time-off-requests, incidents, near-misses, announcements, manuals, proposals, cargo-types, part-requests, vessel-spec-templates, forms, form-instances, routine-templates, routine-calculations, component-logs, purchase-orders, wheelhouse-logs, audits, work-rests, events, fuel-level-readings, fuel-removals, bunker-partitions

Not available through the API at all (manage them in the MobileOps app): fuel types, event create/edit/delete.

## Common Workflows

### Find overdue maintenance for a vessel

```bash
# 1. Routine calculations with overdue items
mobileops routine-calculations list --vessel "Atlantic Star" --due-date-lte $(date +%Y-%m-%d) --json

# 2. Open work requests
mobileops work-requests list --vessel "Atlantic Star" --json
```

### Check crew credentials expiring soon

```bash
# 1. List crew
mobileops crew list --json

# 2. Check personnel documents for a crew member
mobileops personnel-documents list --user "Jane Doe" --json
```

### Review vessel compliance

```bash
# 1. Get vessel documents
mobileops vessel-documents list --vessel-id <vessel_id> --json

# 2. Check nonconformities
mobileops nonconformities list --vessel-id <vessel_id> --json

# 3. Check deficiencies
mobileops deficiencies list --vessel-id <vessel_id> --json
```

### Get vessel equipment hierarchy

```bash
# 1. List components for a vessel
mobileops components list --vessel-id <vessel_id> --json

# 2. List parts for a component
mobileops parts list --vessel-id <vessel_id> --component-id <component_id> --json

# 3. Get component hour logs
mobileops component-logs list --vessel-id <vessel_id> --sum --json
```

### Job management

```bash
# 1. List active jobs
mobileops jobs list --active-only --json

# 2. Get job details with forms
mobileops jobs get <job_id> --json
mobileops form-instances list --job-id <job_id> --json
```

### Pull a SIRE inspection report

```bash
# 1. Find the audits (SIRE inspections carry type "SIRE Inspection")
mobileops audits list --limit 50 --json | jq '.data[] | select(.type == "SIRE Inspection") | {id, name, date, vessel_name, status}'

# 2. All observations across every SIRE inspection, or for one audit
mobileops observations list --audit-type "SIRE Inspection" --limit 100 --json
mobileops observations list --audit-id <audit_id> --json
```

### Explain why a vessel had no activity

```bash
# 1. Was it laid up? Statuses in effect during the period
mobileops asset-status-history list --vessel-id <vessel_id> --from 2026-01-01T00:00:00Z --to 2026-03-31T23:59:59Z --json

# 2. Forms submitted in the same period (match `scope_asset_id` to the vessel)
mobileops form-instances list --draft=false --created-after 2026-01-01T00:00:00Z --created-before 2026-03-31T23:59:59Z --limit 100 --json
```

### Reconcile fuel for a vessel

```bash
# 1. Lifts and the consumption attributed to each job (FIFO)
mobileops bunker-partitions list --vessel-id <vessel_id> --from 2026-03-01T00:00:00 --to 2026-03-31T23:59:59 --json

# 2. Tank readings over the same window
mobileops fuel-level-readings list --vessel-id <vessel_id> --from 2026-03-01T00:00:00Z --to 2026-03-31T23:59:59Z --json

# 3. Fuel pumped off (not burned) over the same window
mobileops fuel-removals list --vessel-id <vessel_id> --from 2026-03-01T00:00:00Z --to 2026-03-31T23:59:59Z --json

# 4. Engine hours and fuel burn summed by component
mobileops component-logs list --vessel-id <vessel_id> --sum --json
```

### Check whether a vessel is free before booking

```bash
mobileops jobs vessel-availability --vessel-id <vessel_id> --from 2026-04-01 --to 2026-04-15 --json
# empty data = free; otherwise the overlapping jobs are listed
mobileops jobs create --from 2026-04-01 --to 2026-04-15 --vessels <vessel_id> --customers <customer_id> --json
```

### Create a work request from a deficiency

```bash
# 1. Find the deficiency
mobileops deficiencies list --vessel-id <vessel_id> --json

# 2. Create a work request to address it
mobileops work-requests create --vessel-id <vessel_id> --component-id <component_id> \
  --description "Fix hull corrosion from deficiency" --priority "high" --json
```

### Onboard a new crew member

```bash
# 1. Create the crew member
mobileops crew create --first-name "Jane" --last-name "Doe" --email "jane@example.com" \
  --employee-number "EMP-100" --division-ids <div_id> --primary-assets <vessel_id> --json

# 2. Create their personnel documents
mobileops personnel-documents create --user-id <new_user_id> --template-id <template_id> \
  --issue-date "2026-03-25" --expire-date "2027-03-25" --json
```

### Set up a new vessel

```bash
# 1. Create the vessel
mobileops vessels create --name "MV Pacific" --division-id <id> --vessel-type-id <id> --json

# 2. Add components
mobileops components create --name "Main Engine" --vessel-id <new_vessel_id> --has-hours --json

# 3. Add parts to component
mobileops parts create --name "Oil Filter" --vessel-id <new_vessel_id> --component-id <new_component_id> --json

# 4. Create vessel documents
mobileops vessel-documents create --vessel-id <new_vessel_id> --name "Safety Certificate" \
  --issue-date "2026-01-01" --expire-date "2027-01-01" --expire-notification --json
```

## Utility Commands

```bash
mobileops version                             # Check CLI version
mobileops update                              # Update now (binary + this skill); the CLI also self-updates daily on its own
                                              # set MOBILEOPS_AUTO_UPDATE=0 to pin a version
mobileops tree                                # Print full command tree
mobileops --help --agent                      # Machine-readable manifest (commands, flags, API operation per command)
```

## Pagination

All list commands return paginated results. Use `--page` and `--limit`:

```bash
mobileops vessels list --page 1 --limit 50 --json
mobileops vessels list --page 2 --limit 50 --json
```

Default: page 1, limit 10. Maximum limit: 100.

## Error Handling

Errors return structured JSON with `--json`:

```json
{
  "ok": false,
  "error": "auth_error",
  "error_message": "Invalid or Disabled API Key"
}
```

Common errors:
- `auth_error` - Invalid API keys. Run `mobileops auth login`.
- `permission_error` - API key lacks write/delete permission.
- `not_found` - Resource ID does not exist.
- `api_error` - Server error. Retry or check MobileOps status.
- `... was sent but not confirmed (...), so it may have gone through` - a create, update or delete timed out or got a server error after the server received it. Run the command in `breadcrumbs` to see whether the change was saved before running it again; running it again blindly can create a duplicate.

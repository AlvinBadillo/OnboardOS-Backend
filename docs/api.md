# API Reference

This document describes the backend HTTP APIs currently implemented in this repository.

## Base URL

- `http://localhost:8080`

## Authentication (Current Dev Mode)

- Header: `X-User-Id: <uuid>`
- Middleware sets `user_id` from this header.
- Missing header returns `401` on protected routes.

## Roles

- Client creation: `admin`, `account_manager`, `onboarding_manager`
- Onboarding/Phase/Step template read-write routes: `admin`, `onboarding_manager`

## Content Type

- Send JSON requests with `Content-Type: application/json`.

## Error Conventions

- `400` invalid payload / validation failure
- `401` unauthorized (missing `X-User-Id`)
- `403` insufficient permissions
- `404` referenced resource not found
- `409` conflict (duplicate/order placement)
- `500` internal failure

---

## Health & DB

### `GET /health`

Returns API liveness.

Example response:

```json
{
  "status": "ok"
}
```

### `GET /db-check`

Pings DB and returns connection status.

Possible responses:

```json
{
  "db": "up"
}
```

```json
{
  "db": "down",
  "error": "..."
}
```

---

## Clients

### `POST /clients`

Creates a client.

Required JSON fields:

- `name`
- `business_email`
- `primary_contact_name`
- `primary_contact_email`
- `phone_number`
- `country_region`

Optional JSON fields:

- `secondary_contact_name`
- `secondary_contact_email`
- `time_zone`
- `billing_address`
- `notes`
- `status` (`draft` or `active`, defaults to `draft`)
- `confirm_duplicate` (`false` by default)

Example request:

```json
{
  "name": "Acme",
  "business_email": "biz@acme.com",
  "primary_contact_name": "Jane Doe",
  "primary_contact_email": "jane@acme.com",
  "phone_number": "+1 787 555 1234",
  "country_region": "PR",
  "confirm_duplicate": true
}
```

Success response (`201`):

```json
{
  "client_id": "uuid",
  "name": "Acme",
  "status": "draft",
  "created_at": "2026-03-04T12:34:56Z"
}
```

Duplicate confirmation response (`409`):

```json
{
  "error": "potential duplicate detected",
  "requires_confirmation": true,
  "matches": []
}
```

---

## Onboarding Templates

### `POST /onboarding-templates`

Creates a new onboarding template with initial phases and steps.

Required JSON fields:

- `name`
- `phases` (at least one phase)

Optional JSON fields:

- `status` (`draft` or `published`, defaults to `draft`)

`phases[].tasks[]` must include at least one task per phase.

Task defaults:

- `is_mandatory` defaults to `true` if omitted
- `requires_approval` defaults to `false` if omitted
- `requires_attachment` defaults to `false` if omitted

Example request:

```json
{
  "name": "Enterprise Onboarding",
  "status": "draft",
  "phases": [
    {
      "name": "Kickoff",
      "tasks": [
        {
          "name": "Schedule kickoff",
          "is_mandatory": true,
          "requires_approval": false,
          "requires_attachment": false
        }
      ]
    }
  ]
}
```

Success response (`201`) returns template with nested phases and steps.

---

## Phase Templates

### `GET /phase-templates`

Returns reusable phase template catalog.

Success response (`200`) example:

```json
[
  {
    "phase_template_id": "uuid",
    "template_id": "uuid",
    "template_name": "Enterprise Onboarding",
    "phase_order": 1,
    "name": "Kickoff",
    "step_count": 3
  }
]
```

### `POST /onboarding-templates/:template_id/phases`

Creates a new phase under an onboarding template.

Required JSON fields:

- `name`
- `tasks` (at least one task)

Optional JSON fields:

- `phase_order` (1-based insertion position; append when omitted)

Example request:

```json
{
  "name": "Security Review",
  "phase_order": 2,
  "tasks": [
    {
      "name": "Collect security artifacts",
      "is_mandatory": true
    }
  ]
}
```

Success response (`201`) example:

```json
{
  "phase_template_id": "uuid",
  "phase_order": 2,
  "name": "Security Review",
  "tasks": [
    {
      "step_template_id": "uuid",
      "step_order": 1,
      "name": "Collect security artifacts",
      "is_mandatory": true,
      "requires_approval": false,
      "requires_attachment": false
    }
  ]
}
```

### `POST /onboarding-templates/:template_id/phases/reuse`

Copies an existing phase template into a target onboarding template.

Required JSON fields:

- `source_phase_template_id`

Optional JSON fields:

- `phase_order` (1-based insertion position; append when omitted)

Example request:

```json
{
  "source_phase_template_id": "uuid",
  "phase_order": 3
}
```

Behavior:

- Copies source phase name.
- Copies all source step templates in original order.
- Inserts copied phase at requested order in target template.

Success response (`201`) returns new copied phase with copied steps.

---

## Step Templates

### `GET /step-templates`

Returns reusable step template catalog.

Success response (`200`) example:

```json
[
  {
    "step_template_id": "uuid",
    "phase_template_id": "uuid",
    "template_id": "uuid",
    "template_name": "Enterprise Onboarding",
    "phase_name": "Kickoff",
    "step_order": 1,
    "name": "Schedule kickoff",
    "is_mandatory": true,
    "requires_approval": false,
    "requires_attachment": false
  }
]
```

### `POST /phase-templates/:phase_template_id/steps`

Creates a new step under a phase template.

Required JSON fields:

- `name`

Optional JSON fields:

- `step_order` (1-based insertion position; append when omitted)
- `is_mandatory` (defaults to `true` if omitted)
- `requires_approval` (defaults to `false` if omitted)
- `requires_attachment` (defaults to `false` if omitted)

Example request:

```json
{
  "name": "Validate legal docs",
  "step_order": 2,
  "is_mandatory": true,
  "requires_approval": true,
  "requires_attachment": true
}
```

Success response (`201`) example:

```json
{
  "step_template_id": "uuid",
  "step_order": 2,
  "name": "Validate legal docs",
  "is_mandatory": true,
  "requires_approval": true,
  "requires_attachment": true
}
```

### `POST /phase-templates/:phase_template_id/steps/reuse`

Copies an existing step template into a target phase template.

Required JSON fields:

- `source_step_template_id`

Optional JSON fields:

- `step_order` (1-based insertion position; append when omitted)

Example request:

```json
{
  "source_step_template_id": "uuid",
  "step_order": 3
}
```

Behavior:

- Copies step name and all default flags from source step.
- Inserts copied step at requested order in target phase.

Success response (`201`) returns new copied step.

---

## Ordering Rules (Phase/Step)

For phase and step insertion:

- If no order is provided, item is appended at end.
- If order is provided, existing records at that position and after are shifted.
- Implementation uses a two-step shift strategy to avoid uniqueness collisions:
  - temporary offset
  - normalize shift

---

## Example cURL Calls

Create onboarding template:

```bash
curl -X POST http://localhost:8080/onboarding-templates \
  -H "Content-Type: application/json" \
  -H "X-User-Id: <uuid>" \
  -d '{
    "name":"Enterprise Onboarding",
    "status":"draft",
    "phases":[
      {"name":"Kickoff","tasks":[{"name":"Schedule kickoff"}]}
    ]
  }'
```

List phase templates:

```bash
curl -X GET http://localhost:8080/phase-templates \
  -H "X-User-Id: <uuid>"
```

Reuse phase:

```bash
curl -X POST http://localhost:8080/onboarding-templates/<template_id>/phases/reuse \
  -H "Content-Type: application/json" \
  -H "X-User-Id: <uuid>" \
  -d '{"source_phase_template_id":"<phase_id>","phase_order":2}'
```

Create step:

```bash
curl -X POST http://localhost:8080/phase-templates/<phase_template_id>/steps \
  -H "Content-Type: application/json" \
  -H "X-User-Id: <uuid>" \
  -d '{"name":"Validate docs","requires_approval":true}'
```

List step templates:

```bash
curl -X GET http://localhost:8080/step-templates \
  -H "X-User-Id: <uuid>"
```

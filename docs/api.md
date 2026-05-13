# API Reference

This document describes the backend HTTP APIs currently implemented in this repository.

## Interactive Swagger UI

- Generate the OpenAPI files with `make swagger`
- Start the API locally
- Open `http://localhost:8080/swagger/index.html`
- Protected routes require a JWT session cookie from `POST /auth/login` or an `Authorization: Bearer <token>` header.

## Base URL

- `http://localhost:8080`

## Authentication

- `POST /auth/login` authenticates local email/password credentials and sets an HttpOnly session cookie.
- API clients can also send `Authorization: Bearer <token>` using the JWT returned by login.
- `GET /auth/me` returns the authenticated user.
- `POST /auth/logout` clears the session cookie.
- Local-only dev auth can be enabled with `DEV_AUTH_ENABLED=true`, which allows `X-User-Id` only after the backend verifies the user exists and is active.

## Roles

- Client record management: `medido_admin`, `client_admin`, `medido_onboarding_manager`
- Onboarding instance operations: `medido_admin`, `client_admin`, `medido_onboarding_manager`
- Onboarding/Phase/Step template read-write routes: `medido_admin`, `medido_onboarding_manager`
- Runtime onboarding management routes (instances/phases/steps/blockers): `medido_admin`, `client_admin`, `medido_onboarding_manager`
- Medido onboarding manager scoped reads: users whose only management role is `medido_onboarding_manager` can list/open clients and onboarding instances for unassigned clients or clients where `client.onboarding_manager_user_id` matches the actor.
- Client-linked read access: users with `app_user.client_id` can read onboarding dashboards for their own client (`GET /onboarding-instances`, `GET /onboarding-instances/:instance_id`)
- Client Member role: not allowed to run management mutations, but can read own client onboarding dashboard when client-linked

### Client Member Permission Clarification

- `client_member` users can authenticate and read onboarding dashboards only for their own linked client (when `app_user.client_id` is set).
- `client_member` users receive `403` for management mutations.
- `client_member` users can now be selected as step owners via `PATCH /step-instances/:step_instance_id/owner` if active.
- `client_member` users can update status only for step instances assigned to them inside their linked client.

## Content Type

- Send JSON requests with `Content-Type: application/json`.

## Error Conventions

- `400` invalid payload / validation failure
- `401` unauthorized (missing, invalid, or expired session token)
- `403` insufficient permissions
- `404` referenced resource not found
- `409` conflict (duplicate/order placement)
- `500` internal failure

## Endpoint Index (Complete)

- `GET /health`
- `GET /db-check`
- `POST /auth/login`
- `POST /auth/logout`
- `GET /auth/me`
- `POST /clients`
- `GET /clients`
- `GET /clients/:client_id`
- `PATCH /clients/:client_id`
- `GET /users`
- `POST /users`
- `POST /onboarding-templates`
- `GET /onboarding-templates`
- `GET /onboarding-templates/:template_id`
- `PATCH /onboarding-templates/:template_id`
- `PATCH /onboarding-templates/:template_id/publish`
- `GET /phase-templates`
- `GET /phase-templates/:phase_template_id`
- `PATCH /phase-templates/:phase_template_id`
- `DELETE /phase-templates/:phase_template_id`
- `POST /onboarding-templates/:template_id/phases`
- `POST /onboarding-templates/:template_id/phases/reuse`
- `POST /onboarding-templates/:template_id/phases/reorder`
- `GET /step-templates`
- `GET /step-templates/:step_template_id`
- `PATCH /step-templates/:step_template_id`
- `DELETE /step-templates/:step_template_id`
- `POST /phase-templates/:phase_template_id/steps`
- `POST /phase-templates/:phase_template_id/steps/reuse`
- `POST /phase-templates/:phase_template_id/steps/reorder`
- `POST /onboarding-instances`
- `GET /onboarding-instances`
- `GET /onboarding-instances/:instance_id`
- `DELETE /onboarding-instances/:instance_id`
- `POST /phase-instances`
- `POST /onboarding-instances/:instance_id/phases`
- `PATCH /phase-instances/:phase_instance_id/client`
- `DELETE /phase-instances/:phase_instance_id/client`
- `PATCH /phase-instances/:phase_instance_id/complete`
- `POST /step-instances`
- `POST /phase-instances/:phase_instance_id/steps`
- `PATCH /step-instances/:step_instance_id/owner`
- `PATCH /step-instances/:step_instance_id/notes`
- `PATCH /step-instances/:step_instance_id/status`
- `POST /step-instances/:step_instance_id/blockers`
- `PATCH /step-blockers/:blocker_id/status`
- `POST /step-blockers/:blocker_id/close`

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

## Users

### `POST /users`

Creates an application user independently of client creation.

Allowed actors:

- `medido_admin`, `client_admin`, `medido_onboarding_manager`
- Only `medido_admin` may assign privileged roles (`medido_admin`, `client_admin`, `medido_onboarding_manager`)
- Non-admin actors may create users only with no roles or `client_member`

Required JSON fields:

- `name`
- `email`

Optional JSON fields:

- `is_active` (default `true`)
- `client_id` (nullable UUID, links the user to a specific client/company)
- `roles` (example: `["client_member"]`)

Success response (`201`) example:

```json
{
  "user_id": "uuid",
  "name": "Jane Doe",
  "email": "jane@example.com",
  "is_active": true,
  "client_id": "uuid",
  "roles": ["client_member"]
}
```

### `GET /users`

Lists application users for owner-assignment pickers.
This includes users across roles, including `client_member`.

Allowed actors:

- `medido_admin`, `client_admin`, `medido_onboarding_manager`

Optional query params:

- `search`
- `limit` (default `50`, max `200`)
- `offset` (default `0`)

Success response (`200`) example:

```json
[
  {
    "user_id": "uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "is_active": true,
    "client_id": "uuid",
    "roles": ["medido_admin"]
  }
]
```

---

## Clients

### `GET /clients`

Lists clients with optional search and pagination.

Access:

- `medido_admin`, `client_admin`: can list all clients.
- `medido_onboarding_manager`: can list unassigned clients and clients where `client.onboarding_manager_user_id` matches the actor.

Query params:

- `search` (optional): filters by client `name` (case-insensitive contains)
- `limit` (optional): default `50`, max `200`
- `offset` (optional): default `0`

Example:

`GET /clients?search=acme&limit=20&offset=0`

Success response (`200`) example:

```json
[
  {
    "client_id": "uuid",
    "name": "Acme",
    "status": "draft",
    "onboarding_manager_user_id": "uuid",
    "created_at": "2026-03-04T12:34:56Z"
  }
]
```

### `GET /clients/:client_id`

Returns full client details.

Access:

- `medido_admin`, `client_admin`: can open any client.
- `medido_onboarding_manager`: can open unassigned clients and clients where `client.onboarding_manager_user_id` matches the actor.

Success response (`200`) example:

```json
{
  "client_id": "uuid",
  "name": "Acme",
  "business_email": "biz@acme.com",
  "primary_contact_name": "Jane Doe",
  "primary_contact_email": "jane@acme.com",
  "phone_number": "+1 787 555 1234",
  "country_region": "PR",
  "secondary_contact_name": null,
  "secondary_contact_email": null,
  "time_zone": null,
  "billing_address": null,
  "notes": null,
  "status": "draft",
  "onboarding_manager_user_id": "uuid",
  "created_by_user_id": "uuid",
  "onboarding_instance_id": "uuid",
  "onboarding_template_id": "uuid",
  "onboarding_status": "active",
  "created_at": "2026-03-04T12:34:56Z",
  "updated_at": "2026-03-04T12:34:56Z"
}
```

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

### `PATCH /clients/:client_id`

Updates editable client fields.

Behavior:

- Applies the same actor scoping as `GET /clients/:client_id`.
- Supports updating core contact fields and `status`.
- `status` must remain either `draft` or `active`.
- This endpoint updates the client record only; it does not create, replace, or delete onboarding instances.

Success response (`200`) returns the updated client record.

---

## Onboarding Templates

### `GET /onboarding-templates`

Lists onboarding templates with optional search and pagination.

Query params:

- `search` (optional): filters by template `name` (case-insensitive contains)
- `limit` (optional): default `50`, max `200`
- `offset` (optional): default `0`

Example:

`GET /onboarding-templates?search=enterprise&limit=20&offset=0`

Success response (`200`) example:

```json
[
  {
    "template_id": "uuid",
    "name": "Enterprise Onboarding",
    "version": 1,
    "status": "draft",
    "category": "general",
    "created_at": "2026-03-04T12:34:56Z",
    "phases": []
  }
]
```

### `GET /onboarding-templates/:template_id`

Returns full onboarding template details with nested phases and steps.

Success response (`200`) example:

```json
{
  "template_id": "uuid",
  "name": "Enterprise Onboarding",
  "version": 1,
  "status": "draft",
  "category": "general",
  "created_at": "2026-03-04T12:34:56Z",
  "phases": [
    {
      "phase_template_id": "uuid",
      "phase_order": 1,
      "name": "Kickoff",
      "tasks": [
        {
          "step_template_id": "uuid",
          "step_order": 1,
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

### `PATCH /onboarding-templates/:template_id`

Updates editable top-level template metadata.

Editable JSON fields:

- `name`
- `category`

Rules:

- Draft templates are updated in place.
- Published templates are not mutated directly.
- When a published template is edited, the backend clones it into a new draft version and applies the metadata update there.
- Template names must remain non-empty and case-insensitively unique across templates.
- `category` defaults back to `general` if an empty string is submitted.

Example request:

```json
{
  "name": "Enterprise Onboarding v2",
  "category": "enterprise"
}
```

Success response (`200`) example:

```json
{
  "template_id": "uuid",
  "name": "Enterprise Onboarding v2",
  "version": 2,
  "status": "draft",
  "category": "enterprise",
  "created_at": "2026-03-04T12:34:56Z",
  "phases": [
    {
      "phase_template_id": "uuid",
      "phase_order": 1,
      "name": "Kickoff",
      "tasks": [
        {
          "step_template_id": "uuid",
          "step_order": 1,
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

### `POST /onboarding-templates`

Creates a new onboarding template with initial phases and steps.

Required JSON fields:

- `name`
- `phases` (at least one phase)

Optional JSON fields:

- `status` (`draft` or `published`, defaults to `draft`)
- `category` (defaults to `general`)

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
  "category": "general",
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

### `PATCH /onboarding-templates/:template_id/publish`

Publishes an existing template by setting its status to `published`.

Request body: none.

Success response (`200`) example:

```json
{
  "template_id": "uuid",
  "name": "Enterprise Onboarding",
  "version": 1,
  "status": "published",
  "category": "general",
  "created_at": "2026-03-04T12:34:56Z",
  "phases": []
}
```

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
    "template_version": 1,
    "phase_order": 1,
    "name": "Kickoff",
    "step_count": 3
  }
]
```

### `GET /phase-templates/:phase_template_id`

Returns a single phase template with full context including the parent template version.

Success response (`200`) example:

```json
{
  "phase_template_id": "uuid",
  "template_id": "uuid",
  "template_name": "Enterprise Onboarding",
  "template_version": 1,
  "phase_order": 1,
  "name": "Kickoff",
  "step_count": 3
}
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

### `PATCH /phase-templates/:phase_template_id`

Updates an existing phase template.

Updatable JSON fields:

- `name` (optional)
- `phase_order` (optional, 1-based position inside the same onboarding template)

At least one field must be provided.

Example request:

```json
{
  "name": "Security & Compliance",
  "phase_order": 2
}
```

Success response (`200`) example:

```json
{
  "phase_template_id": "uuid",
  "phase_order": 2,
  "name": "Security & Compliance",
  "tasks": []
}
```

### `DELETE /phase-templates/:phase_template_id`

Deletes a phase template and its child step templates.

Success response (`200`):

```json
{
  "status": "ok"
}
```

### `POST /onboarding-templates/:template_id/phases/reorder`

Reorders all phases for an onboarding template.

Required JSON fields:

- `phase_template_ids` (array of UUIDs in desired final order)

Validation:

- The list must include every phase in the template exactly once.
- Missing, duplicate, or foreign phase IDs return `400`.

Example request:

```json
{
  "phase_template_ids": [
    "uuid-phase-2",
    "uuid-phase-1",
    "uuid-phase-3"
  ]
}
```

Success response (`200`):

```json
{
  "status": "ok"
}
```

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
    "template_version": 1,
    "phase_name": "Kickoff",
    "step_order": 1,
    "name": "Schedule kickoff",
    "description": "Schedule the customer kickoff and confirm attendance.",
    "is_mandatory": true,
    "requires_approval": false,
    "requires_attachment": false
  }
]
```

### `GET /step-templates/:step_template_id`

Returns a single step template with full context including the parent template version.

Success response (`200`) example:

```json
{
  "step_template_id": "uuid",
  "phase_template_id": "uuid",
  "template_id": "uuid",
  "template_name": "Enterprise Onboarding",
  "template_version": 1,
  "phase_name": "Kickoff",
  "step_order": 1,
  "name": "Schedule kickoff",
  "description": "Schedule the customer kickoff and confirm attendance.",
  "is_mandatory": true,
  "requires_approval": false,
  "requires_attachment": false
}
```

### `POST /phase-templates/:phase_template_id/steps`

Creates a new step under a phase template.

Required JSON fields:

- `name`

Optional JSON fields:

- `description` (reusable task instructions; copied into future step instances)
- `step_order` (1-based insertion position; append when omitted)
- `is_mandatory` (defaults to `true` if omitted)
- `requires_approval` (defaults to `false` if omitted)
- `requires_attachment` (defaults to `false` if omitted)

Example request:

```json
{
  "name": "Validate legal docs",
  "description": "Review signed legal documents and upload approval evidence.",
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
  "description": "Review signed legal documents and upload approval evidence.",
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

- Copies step name, description, and all default flags from source step.
- Inserts copied step at requested order in target phase.

Success response (`201`) returns new copied step.

### `PATCH /step-templates/:step_template_id`

Updates an existing step template.

Updatable JSON fields:

- `name` (optional)
- `description` (optional; send an empty string to clear)
- `is_mandatory` (optional)
- `requires_approval` (optional)
- `requires_attachment` (optional)

At least one field must be provided.

Example request:

```json
{
  "name": "Validate legal docs",
  "description": "Review signed legal documents and upload approval evidence.",
  "requires_approval": true
}
```

Success response (`200`) example:

```json
{
  "step_template_id": "uuid",
  "step_order": 2,
  "name": "Validate legal docs",
  "description": "Review signed legal documents and upload approval evidence.",
  "is_mandatory": true,
  "requires_approval": true,
  "requires_attachment": false
}
```

### `DELETE /step-templates/:step_template_id`

Deletes a step template.

Success response: `204 No Content`

### `POST /phase-templates/:phase_template_id/steps/reorder`

Reorders all steps within a phase template.

Required JSON fields:

- `step_template_ids` (array of UUIDs in desired final order)

Validation:

- The list must include every step in the phase exactly once.
- Missing, duplicate, or foreign step IDs return `400`.

Example request:

```json
{
  "step_template_ids": [
    "uuid-step-3",
    "uuid-step-1",
    "uuid-step-2"
  ]
}
```

Success response: `204 No Content`

---

## Onboarding Instances

### `GET /onboarding-instances`

Lists onboarding instances with onboarding template name and computed progress.
Access:
- `medido_admin`, `client_admin`: can list all onboarding instances.
- `medido_onboarding_manager`: can list instances for unassigned clients and clients where `client.onboarding_manager_user_id` matches the actor.
- Client-linked users (including `client_member`): can list only onboarding instances where `onboarding_instance.client_id = app_user.client_id`.

Optional query params:

- `limit` (default `50`, max `200`)
- `offset` (default `0`)

Success response (`200`) example:

```json
[
  {
    "instance_id": "uuid",
    "client_id": "uuid",
    "template_id": "uuid",
    "onboarding_name": "Enterprise Onboarding",
    "status": "active",
    "start_date": "2026-03-10T00:00:00Z",
    "progress": {
      "total_tasks": 12,
      "completed_tasks": 5,
      "total_phases": 4,
      "completed_phases": 1,
      "task_completion_percent": 41.6667,
      "is_complete": false
    }
  }
]
```

### `POST /onboarding-instances`

Creates a client onboarding instance from a published onboarding template.

Behavior:

- The template must already be `published`.
- The client only needs to exist; it does not need to be in `draft` status.
- A client cannot receive a new onboarding instance while it already has a current live instance in `active` or `not_started` status.
- If `admin_override` is `true`, the actor must be a `medido_admin` and must provide a non-empty `override_reason`.
- When override is used, the current live onboarding instance is cancelled and the override cancellation plus new onboarding creation are both written to assignment audit rows.

Required JSON fields:

- `client_id`
- `template_id`

Optional JSON fields:

- `status` (defaults to `active`)
- `responsibility` (defaults to `client`)
- `admin_override` (default `false`)
- `override_reason` (required when `admin_override=true`)

Success response (`201`) returns the created onboarding instance with generated phases and steps.

### `GET /onboarding-instances/:instance_id`

Returns onboarding instance details plus calculated progress.
Access:
- `medido_admin`, `client_admin`: can read any instance.
- `medido_onboarding_manager`: can read instances for unassigned clients and clients where `client.onboarding_manager_user_id` matches the actor.
- Client-linked users (including `client_member`): can read only instances for their own `app_user.client_id`.

Success response (`200`) shape:

```json
{
  "onboarding_instance": {
    "instance_id": "uuid",
    "client_id": "uuid",
    "template_id": "uuid",
    "status": "active",
    "start_date": "2026-03-04T12:34:56Z",
    "phases": []
  },
  "progress": {
    "total_tasks": 10,
    "completed_tasks": 3,
    "total_phases": 4,
    "completed_phases": 1,
    "task_completion_percent": 30.0,
    "is_complete": false
  }
}
```

### `DELETE /onboarding-instances/:instance_id`

Permanently deletes an onboarding instance.

Allowed actors:

- `medido_admin`, `client_admin`, `medido_onboarding_manager`

Behavior:

- Deleting the onboarding instance also deletes its nested phase instances, step instances, blockers, and related audit rows through cascading database constraints.
- This is the supported replacement flow when a client already has a current onboarding instance and needs a new template assigned.

Optional JSON field:

- `reason`

Success response (`200`) example:

```json
{
  "status": "deleted"
}
```

---

## Phase Instances

### `POST /phase-instances`

Creates a phase instance from a phase template under an onboarding instance.

Required JSON fields:

- `instance_id`
- `phase_template_id`

Optional JSON fields:

- `status`

Success response: `201` with created `phase_instance`.

### `POST /onboarding-instances/:instance_id/phases`

Creates a client-specific phase in an onboarding instance.

Required JSON fields:

- `name`

Optional JSON fields:

- `description`
- `sequence_position`
- `target_duration_days`
- `internal_notes`

Success response: `201` with created client-specific `phase_instance`.

### `PATCH /phase-instances/:phase_instance_id/client`

Updates a client-specific phase.

Required JSON fields:

- `name`

Optional JSON fields:

- `description`
- `target_duration_days`
- `internal_notes`

Success response: `200` with updated `phase_instance`.

### `DELETE /phase-instances/:phase_instance_id/client`

Deletes (soft-delete flow) a client-specific phase.

Optional JSON field:

- `reason`

Success response (`200`) example:

```json
{
  "status": "deleted"
}
```

### `PATCH /phase-instances/:phase_instance_id/complete`

Completes a phase instance.

Optional JSON fields:

- `reason`
- `override` (`false` by default)

Behavior:

- Without override, all non-skipped steps in the phase must already be completed.
- With override, actor must be an `medido_admin` and `reason` is required.
- Completing a phase may auto-activate the next phase.
- Completing the last remaining phase may auto-complete the onboarding instance.

Success response (`200`) example:

```json
{
  "phase_instance": {
    "phase_instance_id": "uuid",
    "phase_template_id": "uuid",
    "name": "Discovery",
    "phase_order": 1,
    "is_client_specific": false,
    "status": "completed",
    "completed_at": "2026-03-31T14:00:00Z",
    "completed_by_user_id": "uuid",
    "steps": []
  },
  "next_phase_activated": true,
  "onboarding_completed": false,
  "incomplete_tasks": []
}
```

---

## Step Instances

### `POST /step-instances`

Creates a step instance under a phase instance.

Required JSON fields:

- `phase_instance_id`
- `step_template_id`

Optional JSON fields:

- `status`
- `responsibility`
- `owner_user_id`
- `notes`

Behavior:

- `description` is copied from the referenced step template at creation time.
- Later edits to the step template description do not mutate existing step instance descriptions.
- `notes` are runtime comments for that one step instance and do not overwrite `description`.

Success response: `201` with created `step_instance`.

### `POST /phase-instances/:phase_instance_id/steps`

Creates an ad-hoc step under a client-specific phase.

Path params:

- `phase_instance_id`

Required JSON fields:

- `name`

Optional JSON fields:

- `description`
- `step_order`
- `status`
- `responsibility`
- `owner_user_id`
- `notes`

Success response: `201` with created `step_instance`.

### `PATCH /step-instances/:step_instance_id/owner`

Assigns or reassigns a step owner.
Actor must be one of: `medido_admin`, `client_admin`, `medido_onboarding_manager`.
Target owner must be an active user with at least one assigned role (including `client_member`).

Required JSON fields:

- `owner_user_id`

Optional JSON fields:

- `reason`

Success response: `200` with updated `step_instance`.

### `PATCH /step-instances/:step_instance_id/notes`

Updates runtime notes for a step instance without changing its description snapshot.

Path params:

- `step_instance_id`

Optional JSON fields:

- `notes` (send an empty string to clear)

Success response: `200` with updated `step_instance`.

### `PATCH /step-instances/:step_instance_id/status`

Updates a step status.

Path params:

- `step_instance_id`

Required JSON fields:

- `status` (`not_started`, `in_progress`, `submitted`, `completed`, `skipped`, `blocked`)

Optional JSON fields:

- `completion_method` (`manual` or `system`, defaults to `manual`)

Validation/behavior notes:

- Blocked steps cannot be manually progressed to other statuses.
- Transition to `in_progress` or `completed` is rejected when the step has active blockers.
- Transition to `submitted` uses the approval submission workflow and creates a pending approval request.
- Prior or subsequent steps in the same phase are not treated as task dependencies.
- Transitioning to `completed` sets `closed_at`.
- Reverting from `completed` clears `closed_at`.
- Completing all non-skipped steps auto-completes the phase.
- Reverting a completed phase's step can reopen the phase and onboarding instance.

Success response (`200`) example:

```json
{
  "step_instance": {
    "step_instance_id": "uuid",
    "step_template_id": "uuid",
    "name": "Kickoff scheduled",
    "description": "Schedule the customer kickoff and confirm attendance.",
    "notes": "Customer confirmed attendance by email.",
    "step_order": 1,
    "status": "completed",
    "responsibility": "internal_team",
    "owner_user_id": "uuid",
    "opened_at": "2026-03-31T12:00:00Z",
    "closed_at": "2026-03-31T14:05:00Z"
  },
  "phase_auto_completed": true,
  "phase_reopened": false,
  "next_phase_activated": true
}
```

### `POST /step-instances/:step_instance_id/blockers`

Creates a blocker attached to a step instance.

Path params:

- `step_instance_id`

Required JSON fields:

- `title`

Optional JSON fields:

- `description`

Behavior notes:

- Newly created blockers default to `open`.
- The affected step can be auto-transitioned to `blocked` by domain logic.
- Subsequent steps are not blocked by this blocker.

Success response (`201`) example:

```json
{
  "blocker_id": "uuid",
  "step_instance_id": "uuid",
  "title": "Missing client input",
  "description": "Awaiting legal document",
  "status": "open",
  "resolution_notes": null,
  "created_by_user_id": "uuid",
  "created_at": "2026-03-24T12:00:00Z",
  "resolved_at": null,
  "age_seconds": 0
}
```

### `PATCH /step-blockers/:blocker_id/status`

Updates blocker status.

Path params:

- `blocker_id`

Required JSON fields:

- `status` (`open`, `in_progress`, `resolved`)

Optional JSON fields:

- `resolution_notes` (required when status is `resolved`)
- `reason`

Behavior notes:

- Resolving or reopening blockers triggers automatic blocking/unblocking reevaluation for the affected step only.

Success response: `200` with updated blocker object.

### `POST /step-blockers/:blocker_id/close`

Closes a blocker (sets status to `resolved`).

Path params:

- `blocker_id`

Required JSON fields:

- `resolution_notes`

Optional JSON fields:

- `reason`

Success response: `200` with updated blocker object.

### Blocker Object

Blocker responses use this shape:

```json
{
  "blocker_id": "uuid",
  "step_instance_id": "uuid",
  "title": "Missing client input",
  "description": "Awaiting legal document",
  "status": "in_progress",
  "resolution_notes": null,
  "created_by_user_id": "uuid",
  "created_at": "2026-03-24T12:00:00Z",
  "resolved_at": null,
  "age_seconds": 3420
}
```

---

## Ordering Rules (Phase/Step)

For phase and step insertion:

- If no order is provided, item is appended at end.
- If order is provided, existing records at that position and after are shifted.
- Implementation uses a two-step shift strategy to avoid uniqueness collisions:
  - temporary offset
  - normalize shift

For reorder endpoints:

- `POST /onboarding-templates/:template_id/phases/reorder` expects full phase ID order.
- `POST /phase-templates/:phase_template_id/steps/reorder` expects full step ID order.
- Both endpoints return `200` (`{"status":"ok"}`) on success.
- Both fail with `400` if the provided list is incomplete/duplicate/mismatched.

---

## Example cURL Calls

Create onboarding template:

```bash
curl -X POST http://localhost:8080/onboarding-templates \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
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
  -H "Authorization: Bearer <token>"
```

Reuse phase:

```bash
curl -X POST http://localhost:8080/onboarding-templates/<template_id>/phases/reuse \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"source_phase_template_id":"<phase_id>","phase_order":2}'
```

Create step:

```bash
curl -X POST http://localhost:8080/phase-templates/<phase_template_id>/steps \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"Validate docs","requires_approval":true}'
```

List step templates:

```bash
curl -X GET http://localhost:8080/step-templates \
  -H "Authorization: Bearer <token>"
```

Update phase template:

```bash
curl -X PATCH http://localhost:8080/phase-templates/<phase_template_id> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"Security & Compliance","phase_order":2}'
```

Reorder phases:

```bash
curl -X POST http://localhost:8080/onboarding-templates/<template_id>/phases/reorder \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"phase_template_ids":["<phase_id_2>","<phase_id_1>"]}'
```

Update step template:

```bash
curl -X PATCH http://localhost:8080/step-templates/<step_template_id> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"Validate docs","requires_approval":true}'
```

Reorder steps:

```bash
curl -X POST http://localhost:8080/phase-templates/<phase_template_id>/steps/reorder \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"step_template_ids":["<step_id_2>","<step_id_1>"]}'
```

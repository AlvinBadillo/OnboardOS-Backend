# Repo Evaluation

This repository currently implements a Gin + PostgreSQL backend for managing onboarding templates, client onboarding assignment, and runtime execution of onboarding work.

## Integrated Functionality

- Platform endpoints: `GET /health`, `GET /db-check`
- Local email/password auth with bcrypt password hashes and JWT session cookies
- Role model with `medido_admin`, `client_admin`, `medido_onboarding_manager`, `client_member`
- User directory and user creation with role assignment
- Client creation, duplicate detection, list/search, update, and detailed lookup
- Onboarding template creation, listing, detail lookup, and publish action
- Phase-template catalog, add/reuse/update/delete/reorder operations
- Step-template catalog, add/reuse/update/delete/reorder operations
- Automatic draft version creation when a published template is mutated
- Onboarding-instance assignment from a published template to an existing client
- Onboarding-instance list and nested detail views with computed progress and scoped reads
- Onboarding-instance deletion with cascading cleanup of nested runtime rows
- Phase-instance creation from template phases
- Client-specific phase creation, update, soft-delete, and manual completion
- Step-instance creation from template steps
- Client-specific custom step creation inside client-specific phases
- Step owner assignment and reassignment
- Step status transitions with audit logging
- Automatic phase completion, next-phase activation, onboarding completion, and reopening on status reverts
- DB audit tables for template assignment, phase edits/completions, step-owner changes, and step-status changes

## Important Business Rules

- Protected routes require a verified JWT session cookie or `Authorization: Bearer <token>`. Local-only `X-User-Id` auth is available only when `DEV_AUTH_ENABLED=true`.
- `medido_admin`, `client_admin`, and `medido_onboarding_manager` can manage clients and onboarding runtime data.
- Users whose only management role is `medido_onboarding_manager` are scoped to unassigned clients or clients where `client.onboarding_manager_user_id` matches the actor for client and onboarding-instance list/detail reads.
- `medido_admin`, `client_admin`, and `medido_onboarding_manager` can list users; only `medido_admin` can assign management roles when creating users.
- Users linked to a client via `app_user.client_id` can read onboarding dashboards for that same client.
- Only `medido_admin` and `medido_onboarding_manager` can manage template catalogs.
- Client creation checks exact case-insensitive name and business email duplicates.
- A client can have only one active onboarding instance unless an admin uses override; the preferred replacement flow is explicit deletion followed by reassignment.
- Onboarding instances can only be created from published templates and existing clients.
- Published templates are immutable in place. Editing or reordering a published template clones it into a new draft version.
- Client-specific phases are soft-deleted and cannot be edited or deleted once completed.
- A phase can complete only when all non-skipped steps are completed, unless an admin overrides with a reason.
- Completing all non-skipped steps in a phase auto-completes the phase.
- Reverting a completed step can reopen its phase and reopen a completed onboarding instance.

## Supported User Flows

### Platform and Access

1. Check API liveness.
2. Check database connectivity from the API.
3. Authenticate with `POST /auth/login`, restore identity with `GET /auth/me`, and clear the browser session with `POST /auth/logout`.

### Users

4. Create a new app user with zero or more roles.
5. List/search users for assignment pickers.

### Clients

6. Create a client with required business/contact fields.
7. Attempt client creation, receive duplicate warnings, and retry with confirmation.
8. List clients with search, pagination, and onboarding-manager scoping.
9. Open a client detail view that includes the latest onboarding instance metadata when present.
10. Update editable client profile and contact fields.

### Onboarding Templates

11. Create a full onboarding template with phases and steps in one request.
12. List onboarding templates.
13. Load a full onboarding template with nested phases and steps.
14. Publish a template.

### Phase Templates

15. Add a brand-new phase with tasks to a template.
16. Reuse an existing phase definition inside another template.
17. Update a phase template name and/or order.
18. Delete a phase template from a template.
19. Reorder every phase in a template by submitting the full phase list.
20. Mutate a published template's phase set and receive a new draft version instead of editing the published version in place.

### Step Templates

21. Add a brand-new step to a phase template.
22. Reuse an existing step definition inside another phase template.
23. Update a step template's name and requirement flags.
24. Delete a step template from a phase template.
25. Reorder every step in a phase by submitting the full step list.
26. Mutate a step inside a published template and receive a cloned draft version.

### Onboarding Assignment and Runtime

27. Assign a published template to an existing client and materialize onboarding, phase, and step instances.
28. Prevent assignment when the client already has an active onboarding.
29. Override an active onboarding as an admin, cancel the old active onboarding, and create a new one.
30. Delete an onboarding instance and rely on cascading constraints to remove nested phase, step, blocker, and audit rows.
31. List onboarding instances with aggregate progress counts and onboarding-manager scoping.
32. Load a full onboarding instance with nested phases, nested steps, and computed progress.
33. Allow client-linked users to list/view onboarding instances only for their own client.

### Phase Instances

34. Create a phase instance from an existing phase template under a specific onboarding instance.
35. Insert a client-specific phase at a requested sequence position.
36. Update a client-specific phase's name, description, duration, and notes.
37. Soft-delete a client-specific phase and normalize later phase ordering.
38. Complete a phase when all countable steps are done.
39. Complete a blocked or incomplete phase with admin override and capture incomplete tasks.
40. Auto-activate the next phase when the current phase completes.
41. Auto-complete the onboarding instance when the last remaining phase completes.

### Step Instances

42. Create a step instance from a step template under a compatible phase instance.
43. Create a custom step inside a client-specific phase.
44. Assign or reassign step owners to active users with at least one role (including `client_member`).
45. Move a step through `not_started`, `in_progress`, `completed`, `skipped`, and `blocked`.
46. Set or clear `closed_at` automatically as completion state changes.
47. Auto-complete a phase when the last non-skipped step becomes completed.
48. Reopen a completed phase if a completed step is reverted to a non-complete state.
49. Reopen a completed onboarding instance if a completed phase is reopened through a step-status revert.

## Current Gaps

- Real authentication/authorization integration is not implemented; access control is DB-role based plus dev header injection.
- There is no client delete endpoint.
- There are no runtime endpoints for listing phase-only or step-only instance catalogs.
- There is no HTTP API for reading audit history yet; audit data is only stored in the database.
- There is no soft-cancel endpoint for an onboarding instance after creation; hard delete is supported.

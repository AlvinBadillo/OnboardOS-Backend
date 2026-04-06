# Repo Evaluation

This repository currently implements a Gin + PostgreSQL backend for managing onboarding templates, client onboarding assignment, and runtime execution of onboarding work.

## Integrated Functionality

- Platform endpoints: `GET /health`, `GET /db-check`
- Dev-only request auth via `X-User-Id`
- Role model with `admin`, `account_manager`, `onboarding_manager`, `viewer`
- User directory and user creation with role assignment
- Client creation, duplicate detection, list/search, and detailed lookup
- Onboarding template creation, listing, detail lookup, and publish action
- Phase-template catalog, add/reuse/update/delete/reorder operations
- Step-template catalog, add/reuse/update/delete/reorder operations
- Automatic draft version creation when a published template is mutated
- Onboarding-instance assignment from a published template to a draft client
- Onboarding-instance list and nested detail views with computed progress
- Phase-instance creation from template phases
- Client-specific phase creation, update, soft-delete, and manual completion
- Step-instance creation from template steps
- Client-specific custom step creation inside client-specific phases
- Step owner assignment and reassignment
- Step status transitions with audit logging
- Automatic phase completion, next-phase activation, onboarding completion, and reopening on status reverts
- DB audit tables for template assignment, phase edits/completions, step-owner changes, and step-status changes

## Important Business Rules

- Protected routes require `X-User-Id`; there is no real auth provider yet.
- `admin`, `account_manager`, and `onboarding_manager` can manage clients and onboarding runtime data.
- `admin`, `account_manager`, and `onboarding_manager` can list users; only `admin` can assign management roles when creating users.
- Users linked to a client via `app_user.client_id` can read onboarding dashboards for that same client.
- Only `admin` and `onboarding_manager` can manage template catalogs.
- Client creation checks exact case-insensitive name and business email duplicates.
- A client can have only one active onboarding instance unless an admin uses override.
- Onboarding instances can only be created from published templates and only for clients still in `draft`.
- Published templates are immutable in place. Editing or reordering a published template clones it into a new draft version.
- Client-specific phases are soft-deleted and cannot be edited or deleted once completed.
- A phase can complete only when all non-skipped steps are completed, unless an admin overrides with a reason.
- Completing all non-skipped steps in a phase auto-completes the phase.
- Reverting a completed step can reopen its phase and reopen a completed onboarding instance.

## Supported User Flows

### Platform and Access

1. Check API liveness.
2. Check database connectivity from the API.
3. Authenticate requests in dev mode by sending `X-User-Id`.

### Users

4. Create a new app user with zero or more roles.
5. List/search users for assignment pickers.

### Clients

6. Create a client with required business/contact fields.
7. Attempt client creation, receive duplicate warnings, and retry with confirmation.
8. List clients with search and pagination.
9. Open a client detail view that includes the latest onboarding instance metadata when present.

### Onboarding Templates

10. Create a full onboarding template with phases and steps in one request.
11. List onboarding templates.
12. Load a full onboarding template with nested phases and steps.
13. Publish a template.

### Phase Templates

14. Add a brand-new phase with tasks to a template.
15. Reuse an existing phase definition inside another template.
16. Update a phase template name and/or order.
17. Delete a phase template from a template.
18. Reorder every phase in a template by submitting the full phase list.
19. Mutate a published template's phase set and receive a new draft version instead of editing the published version in place.

### Step Templates

20. Add a brand-new step to a phase template.
21. Reuse an existing step definition inside another phase template.
22. Update a step template's name and requirement flags.
23. Delete a step template from a phase template.
24. Reorder every step in a phase by submitting the full step list.
25. Mutate a step inside a published template and receive a cloned draft version.

### Onboarding Assignment and Runtime

26. Assign a published template to a draft client and materialize onboarding, phase, and step instances.
27. Prevent assignment when the client already has an active onboarding.
28. Override an active onboarding as an admin, cancel the old active onboarding, and create a new one.
29. List onboarding instances with aggregate progress counts.
30. Load a full onboarding instance with nested phases, nested steps, and computed progress.
31. Allow client-linked users to list/view onboarding instances only for their own client.

### Phase Instances

32. Create a phase instance from an existing phase template under a specific onboarding instance.
33. Insert a client-specific phase at a requested sequence position.
34. Update a client-specific phase's name, description, duration, and notes.
35. Soft-delete a client-specific phase and normalize later phase ordering.
36. Complete a phase when all countable steps are done.
37. Complete a blocked or incomplete phase with admin override and capture incomplete tasks.
38. Auto-activate the next phase when the current phase completes.
39. Auto-complete the onboarding instance when the last remaining phase completes.

### Step Instances

40. Create a step instance from a step template under a compatible phase instance.
41. Create a custom step inside a client-specific phase.
42. Assign or reassign step owners to active users with at least one role (including `viewer`).
43. Move a step through `not_started`, `in_progress`, `completed`, `skipped`, and `blocked`.
44. Set or clear `closed_at` automatically as completion state changes.
45. Auto-complete a phase when the last non-skipped step becomes completed.
46. Reopen a completed phase if a completed step is reverted to a non-complete state.
47. Reopen a completed onboarding instance if a completed phase is reopened through a step-status revert.

## Current Gaps

- Real authentication/authorization integration is not implemented; access control is DB-role based plus dev header injection.
- There are no client update/delete endpoints.
- There are no runtime endpoints for listing phase-only or step-only instance catalogs.
- There is no HTTP API for reading audit history yet; audit data is only stored in the database.
- There is no endpoint to cancel an onboarding instance directly after creation.

# Frontend customization guide

This fork uses the Vue app from `web/app` and ships built assets from `web/static`.

## Main customization points

- `web/app/src/index.css`
  - Global design tokens (`--background`, `--foreground`, etc.)
  - Global typography and base styles
  - Best entry point for palette-level changes

- `web/app/tailwind.config.js`
  - Maps Tailwind semantic colors to CSS tokens
  - Configures shared font stacks (`fontFamily.sans`)

- `web/app/public/index.html`
  - HTML shell and startup script
  - Theme bootstrap behavior before Vue mounts
  - Global browser metadata (`theme-color`, icons, title placeholders)

## Component-level customization

- `web/app/src/components/Settings.vue`
  - Auto-refresh controls and settings UI
  - Theme toggle logic (if enabled in your fork)

- `web/app/src/components/EndpointCard.vue`
  - Main endpoint card layout and metadata shown on dashboard

- `web/app/src/views/EndpointDetails.vue`
  - Endpoint details page structure and fields

- `web/app/src/components/StepDetailsModal.vue`
  - Modal for suite step execution details

- `web/app/src/utils/markdown.js`
  - Markdown rendering classes and link styling

## Build and asset flow

1. Frontend sources are under `web/app`.
2. Build frontend assets:
   - `cd web/app`
   - `npm run build`
3. Built files are emitted to `web/static`.
4. Backend serves `web/static` assets.

## Validation tips

- After style/UI changes, rebuild `web/static` and verify pages in browser.
- If API payload shape changes are made in backend, also verify frontend pages that consume those fields.

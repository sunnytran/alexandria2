# Frontend contribution guide

## Stack

- React with TypeScript, built and served by Vite.
- Keep browser-only behavior in components or dedicated hooks; keep reusable domain types in `src/types`.

## Code conventions

- Use functional components and hooks. Do not introduce class components.
- Prefer small, single-purpose components. Put route/page composition in `src/pages`, reusable UI in `src/components`, and shared styling in `src/styles`.
- Use explicit TypeScript types for component props, API payloads, and shared data. Avoid `any`; use `unknown` and narrow it at boundaries.
- Keep components presentational when possible. Move data loading, mutations, and non-trivial state transitions into hooks or services.
- Use existing design tokens and shared UI components before adding one-off values or duplicate controls.
- Keep JSX accessible: semantic elements, labels for controls, keyboard support, visible focus states, and meaningful alt text.
- Prefer stable keys from domain identifiers. Never use array indexes when the list can be reordered or changed.
- Keep imports ordered and remove unused imports. Match the existing formatting and naming style.

## Vite conventions

- Read public configuration from `import.meta.env` and expose only variables prefixed with `VITE_`.
- Never put secrets in frontend code or Vite-exposed environment variables.
- Keep Vite configuration changes minimal and document non-obvious plugins or aliases.
- Do not commit generated output such as `dist/` or Playwright reports.

## Verification

- Run `npm run build` for TypeScript and production-build validation.
- Run `npm run test:visual` when changing layout, styling, or user-visible rendering.
- Update visual references only when the visual change is intentional and reviewed.
